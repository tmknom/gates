package appsession

import (
	"context"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// gitHubClient は、GitHub Client のうち App セッションが使う操作である。
// GitHub Client を口で受ける理由は、Lambda Design の「Dependency Direction」に記述する。
type gitHubClient interface {
	ResolveInstallation(ctx context.Context, appJWT issuance.AppJWT, allowedOwner authz.AllowedOwner) (authz.Installation, error)
	Issue(ctx context.Context, appJWT issuance.AppJWT, grant authz.TokenGrant) (issuance.Result, error)
	IssuePolicyReadToken(ctx context.Context, appJWT issuance.AppJWT, grant authz.PolicyReadGrant) (issuance.Result, error)
	FetchRepositoryPolicy(ctx context.Context, token issuance.PolicyReadToken, fullName repository.FullName) (repositorypolicy.FetchResult, error)
	Revoke(ctx context.Context, token issuance.InstallationAccessToken) (reason failure.Reason, failed bool)
	RevokePolicyReadToken(ctx context.Context, token issuance.PolicyReadToken) (reason failure.Reason, failed bool)
}
