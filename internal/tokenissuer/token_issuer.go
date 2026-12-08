package tokenissuer

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/revocation"
)

// TokenIssuer は、KMS Signer と GitHub Client を使って Installation Access Token を発行する Token Issuer である。
// 入口を struct のメソッドにするのは、KMS Signer、GitHub Client、認可の固定設定を要求をまたいで保持するためである。
type TokenIssuer struct {
	signer              kmsSigner
	client              *github.Client
	authorizationConfig authz.Config
	now                 func() time.Time
}

// kmsSigner は、KMS Signer のうち Token Issuer が使う操作である。
// テストが AWS SDK に依存せずに署名を差し替えるため、interface で受ける。
type kmsSigner interface {
	Sign(ctx context.Context) (issuance.AppJWT, error)
}

// Authorization は、Authorization コンポーネントのうち Token Issuer が使う、取得した Installation からの許可の確定である。
// Token Issuer が Caller と発行要求を知らずに済むよう、Lambda Handler が要求ごとに渡す。
// 署名から照合までを一つの操作にまとめる理由は、Lambda Design の「GitHub App JWT」に記述する。
type Authorization interface {
	// GrantPolicyRead は、リポジトリポリシーを適用するデプロイで、ポリシー読み取り許可を確定する。
	GrantPolicyRead(installation authz.Installation) (authz.PolicyReadGrant, error)
	// GrantWithRepositoryPolicies は、リポジトリポリシーを適用するデプロイで、要求の対象の順に並べたリポジトリポリシーの読み取り結果から発行許可を確定する。
	GrantWithRepositoryPolicies(installation authz.Installation, readings []authz.RepositoryPolicyReading) (authz.TokenGrant, error)
	// Grant は、リポジトリポリシーを適用しないデプロイで、発行許可を確定する。
	Grant(installation authz.Installation) (authz.TokenGrant, error)
}

// NewTokenIssuer は Token Issuer を作る。
func NewTokenIssuer(signer kmsSigner, client *github.Client, authorizationConfig authz.Config, now func() time.Time) *TokenIssuer {
	// ゼロ値の認可の固定設定は、Installation の取得先と照合先にならない
	nonzero.Require(authorizationConfig)
	return &TokenIssuer{signer: signer, client: client, authorizationConfig: authorizationConfig, now: now}
}

// IssueInstallationAccessToken は、App セッションを作り、Installation の解決、許可の確定、発行、発行結果の照合を一つの操作として行い、返却可能な発行結果だけを返す。
// リポジトリポリシーを適用するデプロイでは、発行許可の確定の前に、ポリシー読み取りトークンでリポジトリポリシーを読む。
// 失敗はどの段階でも失敗の値で返し、KMS Signer と Authorization の失敗の値は包まない。照合失敗は *VerificationFailure で、利用者に返すトークンの失効の結果を持つ。
// 2 つ目の戻り値はポリシー読み取りトークンの失効の結果で、error を返すときも返す。ポリシー読み取りトークンの発行 API を呼ばなかった場合はゼロ値である。
func (i *TokenIssuer) IssueInstallationAccessToken(ctx context.Context, authorization Authorization) (issuance.ReturnableResult, revocation.Outcome, error) {
	session, err := i.startAppSession(ctx)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	installation, err := session.resolveInstallation(ctx)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	if i.authorizationConfig.RepositoryPolicyEnforcement() == authz.RepositoryPolicyEnforced {
		return issueWithRepositoryPolicies(ctx, session, installation, authorization)
	}
	returnable, err := issueWithoutRepositoryPolicies(ctx, session, installation, authorization)
	return returnable, revocation.Outcome{}, err
}

// issueWithRepositoryPolicies は、ポリシー読み取り許可を確定し、リポジトリポリシーを読み、その読み取り結果で発行許可を確定して発行し、
// 発行結果を発行許可に照合する（Lambda Design の「Processing Flow」の手順 5 から 8）。
func issueWithRepositoryPolicies(ctx context.Context, session *appSession, installation authz.Installation, authorization Authorization) (issuance.ReturnableResult, revocation.Outcome, error) {
	policyReadGrant, err := authorization.GrantPolicyRead(installation)
	if err != nil {
		return issuance.ReturnableResult{}, revocation.Outcome{}, err
	}
	readings, outcome, err := session.readRepositoryPolicies(ctx, policyReadGrant)
	if err != nil {
		return issuance.ReturnableResult{}, outcome, err
	}
	tokenGrant, err := authorization.GrantWithRepositoryPolicies(installation, readings)
	if err != nil {
		return issuance.ReturnableResult{}, outcome, err
	}
	returnable, err := session.issueAndVerify(ctx, tokenGrant)
	return returnable, outcome, err
}

// issueWithoutRepositoryPolicies は、発行許可を確定して発行し、発行結果を発行許可に照合する（Lambda Design の「Processing Flow」の手順 7 と 8）。
func issueWithoutRepositoryPolicies(ctx context.Context, session *appSession, installation authz.Installation, authorization Authorization) (issuance.ReturnableResult, error) {
	tokenGrant, err := authorization.Grant(installation)
	if err != nil {
		return issuance.ReturnableResult{}, err
	}
	return session.issueAndVerify(ctx, tokenGrant)
}
