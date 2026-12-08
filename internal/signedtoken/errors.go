package signedtoken

import (
	"errors"

	"github.com/tmknom/gates/internal/failure"
)

// 固定設定の不変条件の違反で、Verify の失敗の種別ではない。
var (
	ErrInvalidIssuer   = errors.New("invalid issuer")
	ErrInvalidAudience = errors.New("invalid audience")
)

func authenticationFailure(c failure.Condition) failure.Failure {
	return failure.AuthenticationFailure(failure.NewReason(c))
}

func issuerTransientFailure(c failure.Condition, values ...failure.Value) failure.Failure {
	return failure.TransientFailure(failure.Issuer, failure.NewReason(c, values...))
}

func internalFailure(c failure.Condition, values ...failure.Value) failure.Failure {
	return failure.InternalFailure(failure.NewReason(c, values...))
}
