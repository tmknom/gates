package handler

import (
	"context"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/request"
)

// verifierStub は OIDC Verifier のテストダブルである。
type verifierStub struct {
	caller    caller.Caller
	claimsSet claimsset.SignatureVerified
	err       error
	panics    bool
	calls     int
}

// Authenticate は、OIDC Verifier と同じく、認証に失敗したときはゼロ値の認証済みの Caller を返し、成功したときは caller と claimsSet の文字列の Claim の集合を組にする。
func (v *verifierStub) Authenticate(context.Context, request.UnverifiedOIDCJWT) (caller.Authenticated, claimsset.SignatureVerified, error) {
	v.calls++
	if v.panics {
		panicWithSecret()
	}
	if v.err != nil {
		return caller.Authenticated{}, v.claimsSet, v.err
	}
	return caller.NewAuthenticated(v.caller, v.claimsSet.StringClaims()), v.claimsSet, nil
}
