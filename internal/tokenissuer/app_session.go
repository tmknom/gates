package tokenissuer

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/protected"
)

// appSession は、一回の発行処理の GitHub への操作をまとめる App セッションである。
// 各操作が照合と失効の試行までを終える理由は、Lambda Design の「GitHub App JWT」に記述する。
// Token Issuer の外へ出さないため、非公開にする。
type appSession struct {
	appJWT                issuance.AppJWT
	client                *github.Client
	allowedOwner          authz.AllowedOwner
	protectedRepositories protected.Repositories
	now                   func() time.Time
}

// GitHub API の呼び出しの段階の名前である。段階の名前を前置する理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionResolveInstallation = failure.NewCondition("resolve installation")
	conditionIssue               = failure.NewCondition("issue")
)

// startAppSession は、KMS Signer で GitHub App JWT を作り、それを持つ App セッションを作る。署名に失敗すればセッションを作らず、KMS Signer の失敗の値を包まずに返す。
// 一回の発行処理で一つだけ作る。GitHub App JWT を要求ごとに 1 回だけ作るためで、理由は Lambda Design の「GitHub App JWT」に記述する。
func (i *TokenIssuer) startAppSession(ctx context.Context) (*appSession, error) {
	appJWT, err := i.signer.Sign(ctx)
	if err != nil {
		return nil, err
	}
	return &appSession{
		appJWT:                appJWT,
		client:                i.client,
		allowedOwner:          i.authorizationConfig.AllowedOwner(),
		protectedRepositories: i.authorizationConfig.ProtectedRepositories(),
		now:                   i.now,
	}, nil
}

// resolveInstallation は、認可の固定設定の許可オーナーの Installation を取得する。
func (s *appSession) resolveInstallation(ctx context.Context) (authz.Installation, error) {
	installation, err := s.client.ResolveInstallation(ctx, s.appJWT, s.allowedOwner)
	if err != nil {
		return authz.Installation{}, stageFailure(err).Prefixed(conditionResolveInstallation)
	}
	return installation, nil
}

// issueAndVerify は、発行許可で利用者に返すトークンを発行させ、発行結果を発行許可に照合し、照合を通らなければ失効を試みる。
// 照合失敗は *VerificationFailure で、利用者に返すトークンの失効の結果を持つ。
// 発行 API の失敗は発行結果を持たず、トークン文字列がないため失効を試みない。
func (s *appSession) issueAndVerify(ctx context.Context, tokenGrant authz.TokenGrant) (issuance.ReturnableResult, error) {
	result, err := s.client.Issue(ctx, s.appJWT, tokenGrant)
	if err != nil {
		return issuance.ReturnableResult{}, stageFailure(err).Prefixed(conditionIssue)
	}
	returnable, reason, denied := issuance.Verify(result, tokenGrant, s.allowedOwner, s.protectedRepositories, s.now())
	if denied {
		return issuance.ReturnableResult{}, s.revokeAfterVerificationFailure(ctx, result, reason)
	}
	return returnable, nil
}
