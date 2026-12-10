package appsession

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// Session は、一回の発行処理の GitHub への操作をまとめる App セッションである。
// GitHub App JWT を返す口を持たない。各操作が照合と失効の試行までを終える理由は、Lambda Design の「GitHub App JWT」に記述する。
type Session struct {
	appJWT                issuance.AppJWT
	client                gitHubClient
	readFetchResult       func(repositorypolicy.FetchResult) repositorypolicy.State
	allowedOwner          authz.AllowedOwner
	protectedRepositories protected.Repositories
	now                   func() time.Time
}

// GitHub API の呼び出しの段階の名前である。段階の名前を前置する理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionResolveInstallation = failure.NewCondition("resolve installation")
	conditionIssue               = failure.NewCondition("issue")
)

// IsZero は、Starter.Start を経ていないセッションかを返す。そのセッションは GitHub API に送る GitHub App JWT と GitHub Client を持たないため、各操作はこれで止まる。
func (s *Session) IsZero() bool {
	return s.client == nil
}

// ResolveInstallation は、許可オーナーの Installation を取得する。
func (s *Session) ResolveInstallation(ctx context.Context) (authz.Installation, error) {
	nonzero.Require(s)
	installation, err := s.client.ResolveInstallation(ctx, s.appJWT, s.allowedOwner)
	if err != nil {
		return authz.Installation{}, stageFailure(err).Prefixed(conditionResolveInstallation)
	}
	return installation, nil
}

// IssueAndVerify は、発行許可で利用者に返すトークンを発行させ、発行結果を発行許可に照合し、照合を通らなければ失効を試みる。
// 照合失敗は *VerificationFailure で、利用者に返すトークンの失効の結果を持つ。
// 発行 API の失敗は発行結果を持たず、トークン文字列がないため失効を試みない。
func (s *Session) IssueAndVerify(ctx context.Context, tokenGrant authz.TokenGrant) (issuance.ReturnableResult, error) {
	nonzero.Require(s)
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
