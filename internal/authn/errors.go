package authn

import "github.com/tmknom/gates/internal/failure"

func authenticationFailure(c failure.Condition) failure.Failure {
	return failure.AuthenticationFailure(failure.NewReason(c))
}
