package repositorypolicy

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// Authorize は、対象 1 件について、取得の結果が要求を許すか（RULE-016）を判定し、許さなければ理由を、denied を true にして返す。
// 文書はここで読み取る。取得した文書を読むのは、取得する GitHub Client ではなく Authorization の側であるため（Lambda Design の「Logical Components」）。
func (r FetchResult) Authorize(claims stringclaims.StringClaims, permissions permission.Permissions) (reason failure.Reason, denied bool) {
	switch r.kind {
	case fetchedDocument:
		set, reason, rejected := parse(r.document)
		if rejected {
			return reason, true
		}
		return authorize(set, claims, permissions)
	case notFound:
		return failure.NewReason(conditionNotFound), true
	case notFile:
		return failure.NewReason(conditionNotFile), true
	case tooLarge:
		return failure.NewReason(conditionTooLarge), true
	default:
		return failure.NewReason(conditionUninitialized), true
	}
}

// authorize は、許可 Caller の判定結果を拒否の理由に写す。許可 Caller の位置は、リポジトリポリシーの拒否では示さないため捨てる。
func authorize(set allowedcaller.Set, claims stringclaims.StringClaims, permissions permission.Permissions) (reason failure.Reason, denied bool) {
	verdict, _ := set.Authorize(claims, permissions)
	switch verdict {
	case allowedcaller.VerdictAllowed:
		return failure.Reason{}, false
	case allowedcaller.VerdictNoAllowedCallers:
		return failure.NewReason(conditionNoAllowedCallers), true
	case allowedcaller.VerdictExceedsPermissionLimit:
		return failure.NewReason(conditionExceedsPermissionLimit), true
	case allowedcaller.VerdictOtherConditionsUnmet:
		return failure.NewReason(conditionOtherConditionsUnmet), true
	case allowedcaller.VerdictRepositoryIDOnly:
		return failure.NewReason(conditionRepositoryIDOnly), true
	case allowedcaller.VerdictRepositoryOnly:
		return failure.NewReason(conditionRepositoryOnly), true
	case allowedcaller.VerdictNeitherMatches:
	}
	return failure.NewReason(conditionNeitherMatches), true
}
