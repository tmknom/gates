package protected

import (
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
)

// 発行後の判定の拒否の理由の条件である。名前と ID の食い違いを分ける理由は Lambda Design の「Audit Record」に記述する。
var (
	conditionProtectedIDMismatch   = failure.NewCondition("protected repositories[%d] matches the repository name but not the repository id")
	conditionProtectedNameMismatch = failure.NewCondition("protected repositories[%d] matches the repository id but not the repository name")
	// conditionIncompleteEffectiveRepository は、実効対象の Repository ID か完全名がゼロ値であることを表す。対応を確かめられないため、食い違いがないとは読まない
	conditionIncompleteEffectiveRepository = failure.NewCondition("effective repository id and full name must be set")
)

// Verify は、実効対象と各保護対象について、リポジトリ名の一致と Repository ID の一致が同値であるか（INV-012）を判定し、一覧の並びで最初の食い違いの理由を、denied を true にして返す。
// 名前が一致した保護対象だけでなくすべての保護対象と比べる理由は Lambda Design の「Processing Flow」に記述する。
// 実効対象のオーナーは、所有オーナーの Owner ID の照合が確かめるため、ここではリポジトリ名だけを比べる。
func (r Repositories) Verify(effectiveRepositoryID githubid.RepositoryID, effectiveFullName repository.FullName) (reason failure.Reason, denied bool) {
	if !r.created {
		return failure.NewReason(conditionUninitialized), true
	}
	if effectiveRepositoryID == (githubid.RepositoryID{}) || effectiveFullName.RepositoryName() == "" {
		return failure.NewReason(conditionIncompleteEffectiveRepository), true
	}
	for j, p := range r.repositories {
		nameMatches := repository.EqualFoldASCII(effectiveFullName.RepositoryName(), p.name)
		idMatches := effectiveRepositoryID == p.id
		switch {
		case nameMatches && !idMatches:
			return failure.NewReason(conditionProtectedIDMismatch, failure.Position(j)), true
		case idMatches && !nameMatches:
			return failure.NewReason(conditionProtectedNameMismatch, failure.Position(j)), true
		}
	}
	return failure.Reason{}, false
}
