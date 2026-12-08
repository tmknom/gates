package handler

import (
	"context"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/revocation"
)

// App セッションの操作の名前で、appSessionStub が呼ばれた操作を記録し、panic する操作を指すのに使う。
const (
	operationStart                  = "Start"
	operationResolveInstallation    = "ResolveInstallation"
	operationReadRepositoryPolicies = "ReadRepositoryPolicies"
	operationIssueAndVerify         = "IssueAndVerify"
)

// appSessionStub は、App セッションと、それを作る Starter のテストダブルである。Start は自身をセッションとして返す。
// 各操作は、受け取った値と ctx を記録し、フィールドの値を返す。
// 返却可能な発行結果は照合を経てしか作れないため、IssueAndVerify の成功は、returnable に issueAndVerify で得た値を入れて作る。
type appSessionStub struct {
	startErr     error
	installation authz.Installation
	resolveErr   error
	readings     []authz.RepositoryPolicyReading
	readOutcome  revocation.Outcome
	readErr      error
	returnable   issuance.ReturnableResult
	issueErr     error
	// panicsIn は、panic する操作の名前である
	panicsIn string

	// calls と contexts は、呼ばれた操作の名前と、受け取った ctx を呼ばれた順に持つ
	calls    []string
	contexts []context.Context
	// 以下は、各操作が最後に受け取った値である
	allowedOwner          authz.AllowedOwner
	protectedRepositories protected.Repositories
	policyReadGrant       authz.PolicyReadGrant
	tokenGrant            authz.TokenGrant
}

func (s *appSessionStub) Start(ctx context.Context, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories) (*appSessionStub, error) {
	s.called(ctx, operationStart)
	s.allowedOwner, s.protectedRepositories = allowedOwner, protectedRepositories
	if s.startErr != nil {
		return nil, s.startErr
	}
	return s, nil
}

func (s *appSessionStub) ResolveInstallation(ctx context.Context) (authz.Installation, error) {
	s.called(ctx, operationResolveInstallation)
	if s.resolveErr != nil {
		return authz.Installation{}, s.resolveErr
	}
	return s.installation, nil
}

func (s *appSessionStub) ReadRepositoryPolicies(ctx context.Context, grant authz.PolicyReadGrant) ([]authz.RepositoryPolicyReading, revocation.Outcome, error) {
	s.called(ctx, operationReadRepositoryPolicies)
	s.policyReadGrant = grant
	if s.readErr != nil {
		return nil, s.readOutcome, s.readErr
	}
	return s.readings, s.readOutcome, nil
}

func (s *appSessionStub) IssueAndVerify(ctx context.Context, grant authz.TokenGrant) (issuance.ReturnableResult, error) {
	s.called(ctx, operationIssueAndVerify)
	s.tokenGrant = grant
	if s.issueErr != nil {
		return issuance.ReturnableResult{}, s.issueErr
	}
	return s.returnable, nil
}

// called は、操作の呼び出しを記録し、panicsIn の操作なら資格情報を含む値で panic する。
func (s *appSessionStub) called(ctx context.Context, operation string) {
	s.calls = append(s.calls, operation)
	s.contexts = append(s.contexts, ctx)
	if s.panicsIn == operation {
		panicWithSecret()
	}
}
