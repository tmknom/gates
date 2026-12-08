package repositorypolicy

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// Authorize は、対象 1 件について、リポジトリポリシーの状態が要求を許すか（RULE-016）を判定し、許さなければ理由を、denied を true にして返す。
func (s State) Authorize(claims stringclaims.StringClaims, permissions permission.Permissions) (reason failure.Reason, denied bool) {
	switch s.kind {
	case stateValid:
		return authorize(s.policy.allowedCallers, claims, permissions)
	case stateNotFound:
		return failure.NewReason(conditionNotFound), true
	case stateNotFile:
		return failure.NewReason(conditionNotFile), true
	case stateTooLarge:
		return failure.NewReason(conditionTooLarge), true
	case stateInvalid:
		return failure.NewReason(conditionInvalid), true
	case stateUninitialized:
	}
	return failure.NewReason(conditionUninitialized), true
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
