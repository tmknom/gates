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

func (v *verifierStub) Authenticate(context.Context, request.UnverifiedOIDCJWT) (caller.Caller, claimsset.SignatureVerified, error) {
	v.calls++
	if v.panics {
		panicWithSecret()
	}
	return v.caller, v.claimsSet, v.err
}
