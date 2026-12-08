package tokenissuer

import (
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/revocation"
)

// VerificationFailure は、照合失敗の失敗の値と、利用者に返すトークンの失効の結果の組である。
// ポリシー読み取りトークンの照合失敗も Token Issuer の公開操作がこの型で返し、利用者に返すトークンを発行していないため、失効を試みなかったことを持たせる。
// ポリシー読み取りトークンの失効の結果は、この型に持たせず、公開操作が別に返す。
type VerificationFailure struct {
	// verification は、照合失敗の種別の失敗の値である。失効を試みて失敗した場合は、その理由を添えている
	verification failure.Failure
	outcome      revocation.Outcome
}

// Error は、照合失敗の失敗の値の表記を返す。
func (e *VerificationFailure) Error() string {
	return e.verification.Error()
}

// Unwrap は、照合失敗の失敗の値を返す。Lambda Handler が、種別と拒否の理由を失敗の値から読むため。
func (e *VerificationFailure) Unwrap() error {
	return e.verification
}

// RevocationOutcome は、失効の結果を返す。
func (e *VerificationFailure) RevocationOutcome() revocation.Outcome {
	return e.outcome
}
