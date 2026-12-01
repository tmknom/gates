// Package handler は Lambda Handler で、一回の発行処理を Processing Flow の順に進め、監査記録を出力して応答を返す。
// 手順は Lambda Design の「Processing Flow」に、応答の形は Request and Response の「Responses」に、監査記録は Lambda Design の「Audit Record」に従う。
package handler

import (
	"context"
	"log/slog"
	"runtime/debug"

	"github.com/tmknom/gates/internal/audit"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// Handler は Lambda Handler である。
type Handler struct {
	verifier              oidcVerifier
	tokenIssuer           installationAccessTokenIssuer
	allowedOwner          authz.AllowedOwner
	issuablePermissions   permission.IssuablePermissions
	protectedRepositories protected.Repositories
	enforcement           authz.RepositoryPolicyEnforcement
	log                   *slog.Logger
}

// oidcVerifier は、OIDC Verifier のうち Lambda Handler が使う操作である。
type oidcVerifier interface {
	Authenticate(ctx context.Context, unverifiedOIDCJWT request.UnverifiedOIDCJWT) (caller.Caller, claimsset.SignatureVerified, error)
}

// installationAccessTokenIssuer は、Token Issuer のうち Lambda Handler が使う操作である。
type installationAccessTokenIssuer interface {
	IssueInstallationAccessToken(ctx context.Context, authorization tokenissuer.Authorization) (tokenissuer.ReturnableIssuanceResult, revocation.Outcome, error)
}

// reasonPanicRecovered は、panic を回復した発行処理の拒否の理由である。panic の値を含めないため、固定の文言にする。
const reasonPanicRecovered = "panic recovered"

// NewHandler は、Lambda Handler を作る。
// log には、監査記録と回復した panic のログを書く。
func NewHandler(verifier oidcVerifier, tokenIssuer installationAccessTokenIssuer, allowedOwner authz.AllowedOwner, issuablePermissions permission.IssuablePermissions, protectedRepositories protected.Repositories, enforcement authz.RepositoryPolicyEnforcement, log *slog.Logger) *Handler {
	// ゼロ値の許可オーナー、発行上限、保護対象の一覧は、事前認可と Grant の照合先にならない
	nonzero.Require(allowedOwner)
	nonzero.Require(issuablePermissions)
	nonzero.Require(protectedRepositories)
	// ゼロ値は、リポジトリポリシーを適用するかを運用者が決めていない値で、どちらの動作にも当てない（INV-018）
	nonzero.Require(enforcement)
	return &Handler{verifier: verifier, tokenIssuer: tokenIssuer, allowedOwner: allowedOwner, issuablePermissions: issuablePermissions, protectedRepositories: protectedRepositories, enforcement: enforcement, log: log}
}

// Handle は、一回の発行処理を行い、応答の JSON を返す。
// error を返さず、処理中の panic も internal_error の応答にする。応答を書けた Invoke を FunctionError にしないためである。
func (h *Handler) Handle(ctx context.Context, requestID RequestID, payload []byte) []byte {
	record := audit.NewRecord(requestID.String())
	result, resp := h.process(ctx, requestID, payload, &record)
	// 監査記録は発行処理 1 回につき 1 行で、応答を返す直前のここだけで書く
	record.Write(h.log, result)
	return resp
}

// process は、発行処理の結果と応答を作り、処理中の panic を回復する。
// 監査記録の出力を回復の外に置き、panic で終わった発行処理も、ほかの結果と同じ 1 か所で監査記録を書く。
func (h *Handler) process(ctx context.Context, requestID RequestID, payload []byte, record *audit.Record) (result audit.Result, resp response) {
	defer func() {
		// panic の値は捨てる。資格情報が入っていない保証がないため、応答、監査記録、ログのどれにも書かない
		if recover() == nil {
			return
		}
		h.log.Error("panic recovered", slog.String("request_id", requestID.String()), slog.String("stack", string(debug.Stack())))
		result = audit.Failed(errorcode.InternalError, reasonPanicRecovered)
		resp = encodeFailure(requestID.String(), errorcode.InternalError)
		// 回復の外のため、符号化できない応答は FunctionError になる。Handler が応答を書けない場合の扱いと同じである
		nonzero.Require(resp)
	}()
	returnable, policyReadRevocation, err := h.runProcessingFlow(ctx, payload, record)
	if err != nil {
		code := errorCodeOf(err)
		result, resp = failedResult(code, err), encodeFailure(requestID.String(), code)
	} else {
		result, resp = audit.Succeeded(), encodeSuccess(requestID.String(), returnable)
	}
	// 相関 ID は RequestID の値で、成功応答のほかの値は GitHub Client が JSON として復号した値のため、符号化できない応答はプログラムの誤りである。
	// 回復の範囲で止め、internal_error の応答と監査記録を返す
	nonzero.Require(resp)
	// 結果と応答が確定した後にだけ詰め、panic を回復した記録に残さない（Lambda Design の「Audit Record」）
	if !policyReadRevocation.IsZero() {
		record.SetPolicyReadRevocation(policyReadRevocation)
	}
	return result, resp
}

// runProcessingFlow は、Processing Flow の手順を監査記録の出力の前まで順に行い、各手順で確定した値を監査記録に詰める。
// ポリシー読み取りトークンの失効の結果は、監査記録に詰めずに返す。Token Issuer が返した後の panic を回復した記録に残さないためである。
func (h *Handler) runProcessingFlow(ctx context.Context, payload []byte, record *audit.Record) (tokenissuer.ReturnableIssuanceResult, revocation.Outcome, error) {
	unverifiedOIDCJWT, tokenRequest, err := request.Validate(payload)
	if err != nil {
		return tokenissuer.ReturnableIssuanceResult{}, revocation.Outcome{}, err
	}
	record.SetTokenRequest(tokenRequest)
	verified, claimsSet, err := h.verifier.Authenticate(ctx, unverifiedOIDCJWT)
	// 署名検証の後の判定で認証に失敗しても、署名検証済みの Claims Set は監査記録に残す（Domain Model の「Audit Record」）
	if !claimsSet.IsZero() {
		record.SetClaimsSet(claimsSet)
	}
	if err != nil {
		return tokenissuer.ReturnableIssuanceResult{}, revocation.Outcome{}, err
	}
	record.SetCaller(verified)
	claims := claimsSet.StringClaims()
	if err := authz.Authorize(verified, claims, tokenRequest, h.allowedOwner, h.issuablePermissions, h.protectedRepositories, h.enforcement); err != nil {
		return tokenissuer.ReturnableIssuanceResult{}, revocation.Outcome{}, err
	}
	// 要求の ctx を別の期限で包まない。失効のタイムアウトは要求の ctx の期限から決まる（Lambda Design の「Call Time Budget」）
	return h.tokenIssuer.IssueInstallationAccessToken(ctx, issuanceAuthorization{handler: h, caller: verified, claims: claims, tokenRequest: tokenRequest, record: record})
}
