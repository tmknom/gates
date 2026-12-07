package handler

import (
	"errors"

	"github.com/tmknom/gates/internal/audit"
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// failedResult は、部品が返した失敗とその分類から、エラーコードと拒否の理由を持つ監査記録の結果を作る。
// 拒否の理由をどちらの文言にするかの理由は、Lambda Design の「Failure Handling」に記述する。
// 失効の結果は、Domain Model の「Audit Record」の記録する条件に従い、照合失敗のエラーコードで終わる場合だけ持つ。
func failedResult(c classification, err error) audit.Result {
	reason := err.Error()
	if c.hasFailure {
		reason = c.failure.Error()
	}
	if c.code != errorcode.IssuanceVerificationFailed {
		return audit.Failed(c.code, reason)
	}
	// 失効の結果を持たない照合失敗はゼロ値のまま渡し、audit.VerificationFailed の panic で止める
	var outcome revocation.Outcome
	if verification, ok := errors.AsType[*tokenissuer.VerificationFailure](err); ok {
		outcome = verification.RevocationOutcome()
	}
	return audit.VerificationFailed(c.code, reason, outcome)
}
