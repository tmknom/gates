package handler

import (
	"errors"
	"strings"

	"github.com/tmknom/gates/internal/audit"
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// reasonWithoutFailure は、失敗の値を持たない失敗の監査記録の拒否の理由である。
const reasonWithoutFailure = "error without a failure value"

// failedResult は、部品が返した失敗とその分類から、エラーコードと拒否の理由を持つ監査記録の結果を作る。
// 失効の結果は、Domain Model の「Audit Record」の記録する条件に従い、照合失敗のエラーコードで終わる場合だけ持つ。
func failedResult(c classification, err error) audit.Result {
	reason := reasonOf(c.failures)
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

// reasonOf は、失敗の値の表記だけから拒否の理由を作る。理由は Lambda Design の「Failure Handling」に記述する。
// 複数の失敗の値は、errors.Join の文言と同じく改行で区切る。
func reasonOf(failures []failure.Failure) string {
	if len(failures) == 0 {
		return reasonWithoutFailure
	}
	notations := make([]string, len(failures))
	for i, f := range failures {
		notations[i] = f.Error()
	}
	return strings.Join(notations, "\n")
}
