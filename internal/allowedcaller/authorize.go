package allowedcaller

import (
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// Verdict は、許可 Caller の判定結果である。VerdictAllowed だけが要求を許す。
// 誤りではなく判定結果を返すのは、拒否の理由の文言と示す位置が、保護対象の一覧とリポジトリポリシーで異なるため。区分と優先の順は Lambda Design の「Audit Record」に従う。
type Verdict int

const (
	// VerdictNoAllowedCallers は、集合に許可 Caller がないことを表す。
	VerdictNoAllowedCallers Verdict = iota
	// VerdictNeitherMatches は、repository_id と repository のどちらの組も一致する許可 Caller がないことを表す。
	VerdictNeitherMatches
	// VerdictRepositoryOnly は、repository の組が一致し、repository_id の組が一致しない許可 Caller があることを表す。
	VerdictRepositoryOnly
	// VerdictRepositoryIDOnly は、repository_id の組が一致し、repository の組が一致しない許可 Caller があることを表す。
	VerdictRepositoryIDOnly
	// VerdictOtherConditionsUnmet は、repository_id と repository の両方の組が一致する許可 Caller はあるが、すべての組が一致する許可 Caller はないことを表す。
	VerdictOtherConditionsUnmet
	// VerdictExceedsPermissionLimit は、Caller が当たる許可 Caller の権限の上限の和に、要求の Permissions が含まれないことを表す。
	VerdictExceedsPermissionLimit
	// VerdictAllowed は、Caller が当たる許可 Caller の権限の上限の和に、要求の Permissions が含まれることを表す。
	VerdictAllowed
)

// Authorize は、Claim の条件のすべての組が Claims Set と一致する許可 Caller を探し、それらの権限の上限の和に要求を照合する（RULE-017）。
// repository_id だけか repository だけが一致する判定結果に限り、該当する最初の許可 Caller の書かれた順の位置を添え、ほかの判定結果には -1 を添える。
// 位置を添える判定結果を限る理由は Lambda Design の「Audit Record」に記述する。
func (s Set) Authorize(claims stringclaims.StringClaims, permissions permission.Permissions) (Verdict, int) {
	if len(s.callers) == 0 {
		return VerdictNoAllowedCallers, -1
	}
	var matchedLimits []permission.Limit
	bothRequired := false
	idOnly, repositoryOnly := -1, -1
	for k, a := range s.callers {
		repositoryIDMatches := matchesClaim(claims, repositoryIDClaim, a.condition.repositoryID)
		repositoryMatches := matchesClaim(claims, repositoryClaim, a.condition.repository)
		switch {
		case repositoryIDMatches && repositoryMatches && a.othersMatch(claims):
			matchedLimits = append(matchedLimits, a.limit)
		case repositoryIDMatches && repositoryMatches:
			bothRequired = true
		case repositoryIDMatches:
			if idOnly < 0 {
				idOnly = k
			}
		case repositoryMatches:
			if repositoryOnly < 0 {
				repositoryOnly = k
			}
		}
	}
	if len(matchedLimits) > 0 {
		if permission.UnionContains(matchedLimits, permissions) {
			return VerdictAllowed, -1
		}
		return VerdictExceedsPermissionLimit, -1
	}
	switch {
	case bothRequired:
		return VerdictOtherConditionsUnmet, -1
	case idOnly >= 0:
		return VerdictRepositoryIDOnly, idOnly
	case repositoryOnly >= 0:
		return VerdictRepositoryOnly, repositoryOnly
	}
	return VerdictNeitherMatches, -1
}

// othersMatch は、repository_id と repository を除く Claim の条件の組が、どれも Claims Set と一致するかを返す。
func (a AllowedCaller) othersMatch(claims stringclaims.StringClaims) bool {
	for _, pair := range a.condition.others {
		if !matchesClaim(claims, pair.Name, pair.Value) {
			return false
		}
	}
	return true
}

// matchesClaim は、Claims Set に同じ名前の文字列の Claim があり、値がバイト列として等しいかを返す。
// パターン、前方一致、大文字小文字の同一視、Unicode の正規化をしない理由は RULE-017 に記述する。
func matchesClaim(claims stringclaims.StringClaims, name, value string) bool {
	claim, ok := claims.StringClaim(name)
	return ok && claim == value
}
