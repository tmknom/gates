package handler

import (
	"context"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// tokenIssuerStub は Token Issuer のテストダブルである。
// installation があれば、受け取った Authorization にそれを渡し、拒否すればその error を返す。
// enforced なら GrantPolicyRead に、そうでなければ Grant に渡す。
// 成功は照合を経た Token Issuer からしか起きないため、err も panics も持たない stub は、呼ばれないことを確かめる場合にだけ使う。成功は newTokenIssuer の Token Issuer で作る。
type tokenIssuerStub struct {
	installation         *authz.Installation
	enforced             bool
	policyReadRevocation revocation.Outcome
	err                  error
	panics               bool
	calls                int
	ctx                  context.Context
}

func (i *tokenIssuerStub) IssueInstallationAccessToken(ctx context.Context, authorization tokenissuer.Authorization) (issuance.ReturnableResult, revocation.Outcome, error) {
	i.calls++
	i.ctx = ctx
	if i.installation != nil {
		if err := i.grant(authorization); err != nil {
			return issuance.ReturnableResult{}, revocation.Outcome{}, err
		}
	}
	if i.panics {
		panicWithSecret()
	}
	return issuance.ReturnableResult{}, i.policyReadRevocation, i.err
}

func (i *tokenIssuerStub) grant(authorization tokenissuer.Authorization) error {
	if i.enforced {
		_, err := authorization.GrantPolicyRead(*i.installation)
		return err
	}
	_, err := authorization.Grant(*i.installation)
	return err
}
