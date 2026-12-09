// Package handler は Lambda Handler で、発行処理の進行と記録を持つ。
// 一回の発行処理を Processing Flow の段階の順に進め、各段階で確定した値を監査記録に詰め、監査記録を出力して応答を返す。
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
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/oidcjwt"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/revocation"
)

// Handler は Lambda Handler である。
// App セッションの型を型引数で受けるのは、Starter が返す具体的なセッションの型のまま、テストがセッションの操作を差し替えるためである。
type Handler[S appSession] struct {
	verifier            oidcVerifier
	sessionStarter      appSessionStarter[S]
	authorizationConfig authz.Config
	log                 *slog.Logger
}

// oidcVerifier は、OIDC Verifier のうち Lambda Handler が使う操作である。
type oidcVerifier interface {
	Authenticate(ctx context.Context, unverifiedOIDCJWT oidcjwt.Unverified) (caller.Authenticated, claimsset.SignatureVerified, error)
}

// appSessionStarter は、App セッションの作成である。
type appSessionStarter[S appSession] interface {
	Start(ctx context.Context, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories) (S, error)
}

// appSession は、App セッションのうち Lambda Handler が段階の順に呼ぶ操作である。
type appSession interface {
	ResolveInstallation(ctx context.Context) (authz.Installation, error)
	ReadRepositoryPolicies(ctx context.Context, grant authz.PolicyReadGrant) ([]authz.RepositoryPolicyReading, revocation.Outcome, error)
	IssueAndVerify(ctx context.Context, grant authz.TokenGrant) (issuance.ReturnableResult, error)
}

// reasonPanicRecovered は、panic を回復した発行処理の拒否の理由である。panic の値を含めないため、固定の文言にする。
const reasonPanicRecovered = "panic recovered"

// NewHandler は、Lambda Handler を作る。
// log には、監査記録と回復した panic のログを書く。
func NewHandler[S appSession](verifier oidcVerifier, sessionStarter appSessionStarter[S], authorizationConfig authz.Config, log *slog.Logger) *Handler[S] {
	// ゼロ値の認可の固定設定は、事前認可と Grant の照合先にならない
	nonzero.Require(authorizationConfig)
	return &Handler[S]{verifier: verifier, sessionStarter: sessionStarter, authorizationConfig: authorizationConfig, log: log}
}

// Handle は、一回の発行処理を行い、応答の JSON を返す。
// error を返さず、処理中の panic も internal_error の応答にする。応答を書けた Invoke を FunctionError にしないためである。
func (h *Handler[S]) Handle(ctx context.Context, requestID RequestID, payload []byte) []byte {
	record := audit.NewRecord(requestID.String())
	result, resp := h.process(ctx, requestID, payload, &record)
	// 監査記録は発行処理 1 回につき 1 行で、応答を返す直前のここだけで書く
	record.Write(h.log, result)
	return resp
}

// process は、発行処理の結果と応答を作り、処理中の panic を回復する。
// 監査記録の出力を回復の外に置き、panic で終わった発行処理も、ほかの結果と同じ 1 か所で監査記録を書く。
func (h *Handler[S]) process(ctx context.Context, requestID RequestID, payload []byte, record *audit.Record) (result audit.Result, resp response) {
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
		c := classify(err)
		result, resp = failedResult(c, err), encodeFailure(requestID.String(), c.code)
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
// ポリシー読み取りトークンの失効の結果は、監査記録に詰めずに返す。
func (h *Handler[S]) runProcessingFlow(ctx context.Context, payload []byte, record *audit.Record) (issuance.ReturnableResult, revocation.Outcome, error) {
	unverifiedOIDCJWT, tokenRequest, err := request.Validate(payload)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	record.SetTokenRequest(tokenRequest)
	authenticated, claimsSet, err := h.verifier.Authenticate(ctx, unverifiedOIDCJWT)
	// 署名検証の後の判定で認証に失敗しても、署名検証済みの Claims Set は監査記録に残す（Domain Model の「Audit Record」）
	if !claimsSet.IsZero() {
		record.SetClaimsSet(claimsSet)
	}
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	record.SetCaller(authenticated.Caller())
	authenticatedRequest := authz.NewAuthenticatedTokenRequest(authenticated, tokenRequest)
	if err := authz.Authorize(authenticatedRequest, h.authorizationConfig); err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	// 要求の ctx を別の期限で包まない（Lambda Design の「Call Time Budget」）。
	// セッションはこの発行処理の中だけで使い、要求をまたいで保持しない（Lambda Design の「GitHub App JWT」）
	session, err := h.sessionStarter.Start(ctx, h.authorizationConfig.AllowedOwner(), h.authorizationConfig.ProtectedRepositories())
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	installation, err := session.ResolveInstallation(ctx)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	// 許可の確定で拒否しても、Installation の解決には成功しているため、確定の前に詰める
	record.SetInstallation(installation)
	if h.authorizationConfig.RepositoryPolicyEnforcement() == authz.RepositoryPolicyEnforced {
		return issueWithRepositoryPolicies(ctx, session, authenticatedRequest, h.authorizationConfig, installation)
	}
	returnable, err := issueWithoutRepositoryPolicies(ctx, session, authenticatedRequest, h.authorizationConfig, installation)
	return returnable, revocation.Outcome{}, err
}

// issueWithRepositoryPolicies は、リポジトリポリシーを適用するデプロイの、Installation の解決より後の段階を進める。
// 2 つ目の戻り値はポリシー読み取りトークンの失効の結果で、error を返すときも返す。ポリシー読み取り許可を確定できなければゼロ値である。
func issueWithRepositoryPolicies(ctx context.Context, session appSession, req authz.AuthenticatedTokenRequest, cfg authz.Config, installation authz.Installation) (issuance.ReturnableResult, revocation.Outcome, error) {
	policyReadGrant, err := authz.GrantPolicyRead(req, cfg, installation)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	readings, outcome, err := session.ReadRepositoryPolicies(ctx, policyReadGrant)
	if err != nil {
		return issuance.ReturnableResult{}, outcome, err
	}
	tokenGrant, err := authz.GrantWithRepositoryPolicies(req, cfg, installation, readings)
	if err != nil {
		return issuance.ReturnableResult{}, outcome, err
	}
	returnable, err := session.IssueAndVerify(ctx, tokenGrant)
	return returnable, outcome, err
}

// issueWithoutRepositoryPolicies は、リポジトリポリシーを適用しないデプロイの、Installation の解決より後の段階を進める。
func issueWithoutRepositoryPolicies(ctx context.Context, session appSession, req authz.AuthenticatedTokenRequest, cfg authz.Config, installation authz.Installation) (issuance.ReturnableResult, error) {
	tokenGrant, err := authz.Grant(req, cfg, installation)
	if err != nil {
		return issuance.ReturnableResult{}, err
	}
	return session.IssueAndVerify(ctx, tokenGrant)
}
