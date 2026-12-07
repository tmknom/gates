package protected

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/stringclaims"
)

// 発行前の判定の拒否の理由の条件である。どれを返すかの区別は Lambda Design の「Audit Record」に記述する。
// 文言は Claim の条件の名前と値を示さない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionMatchesProtected       = failure.NewCondition("repositories[%d] matches protected repositories[%d]")
	conditionNoAllowedCallers       = failure.NewCondition("no allowed callers are listed")
	conditionExceedsPermissionLimit = failure.NewCondition("allowed callers match all claim conditions, but permissions are not within the union of their permission limits")
	conditionOtherConditionsUnmet   = failure.NewCondition("an allowed caller matches the repository id and full name, but none matches all claim conditions")
	conditionRepositoryIDOnly       = failure.NewCondition("policy[%d] matches the repository id but not the repository full name")
	conditionRepositoryOnly         = failure.NewCondition("policy[%d] matches the repository full name but not the repository id")
	conditionNeitherMatches         = failure.NewCondition("no allowed caller matches the repository id or the repository full name")
)

// Authorize は、要求が RULE-015 を満たすかを、署名検証済みの Claims Set の文字列の Claim で判定し、満たさなければ要求の並びで最初に満たさなかった対象の理由を、denied を true にして返す。
func (r Repositories) Authorize(claims stringclaims.StringClaims, requested []repository.FullName, permissions permission.Permissions) (reason failure.Reason, denied bool) {
	if !r.parsed {
		return failure.NewReason(conditionUninitialized), true
	}
	for i, target := range requested {
		for j, p := range r.repositories {
			if !repository.EqualFoldASCII(target.RepositoryName(), p.name) {
				continue
			}
			if reason, denied := p.authorize(claims, permissions); denied {
				return reason.Prefixed(conditionMatchesProtected, failure.Position(i), failure.Position(j)), true
			}
		}
	}
	return failure.Reason{}, false
}

// authorize は、許可 Caller の判定結果を拒否の理由に写す。許可 Caller の位置を示す判定結果を限る理由は Lambda Design の「Audit Record」に記述する。
func (p protectedRepository) authorize(claims stringclaims.StringClaims, permissions permission.Permissions) (reason failure.Reason, denied bool) {
	verdict, k := p.allowedCallers.Authorize(claims, permissions)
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
		return failure.NewReason(conditionRepositoryIDOnly, failure.Position(k)), true
	case allowedcaller.VerdictRepositoryOnly:
		return failure.NewReason(conditionRepositoryOnly, failure.Position(k)), true
	case allowedcaller.VerdictNeitherMatches:
	}
	return failure.NewReason(conditionNeitherMatches), true
}
