// Package allowedcaller は、Claim の条件、許可 Caller、許可 Caller の集合と、その判定である。
// 保護対象の一覧とリポジトリポリシーは、許可 Caller を同じ形で持ち、Caller が許可 Caller に当たるかを同じ規則で判定する（RULE-015、RULE-016、RULE-017）。
// 値は文書の書式によらずに作り、文書からの読み取りは書式を読む側が持つ。
package allowedcaller

import (
	"slices"

	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/permission"
)

// Set は、許可 Caller の集合である。作るときに渡された順を保つ。ゼロ値は空の集合で、どの要求も許さない。
type Set struct {
	callers []AllowedCaller
}

// AllowedCaller は、Claim の条件と権限の上限の組である許可 Caller である。
type AllowedCaller struct {
	condition ClaimCondition
	limit     permission.Limit
}

// DuplicateAllowedCallers は、前の許可 Caller と Claim の条件がまったく同じ許可 Caller があり、許可 Caller の集合を作れないことを表す。
type DuplicateAllowedCallers struct {
	// Indexes は、重複した許可 Caller の、渡された列の中の位置である。
	Indexes []int
}

// NewAllowedCaller は、Claim の条件と権限の上限から許可 Caller を作る。
func NewAllowedCaller(condition ClaimCondition, limit permission.Limit) AllowedCaller {
	nonzero.Require(condition)
	return AllowedCaller{condition: condition, limit: limit}
}

// IsZero は、許可 Caller が NewAllowedCaller を経ていないかを返す。
func (a AllowedCaller) IsZero() bool {
	return a.condition.IsZero()
}

// NewSet は、許可 Caller の列から、INV-016 と INV-017 が求める、Claim の条件がまったく同じ許可 Caller の重複がないことを確かめて集合を作る。
// 重複があれば、後に現れた許可 Caller の位置を返す。NewAllowedCaller を経ていない許可 Caller は、Claim の条件の不変条件を確かめていないため受け付けない。
// 重複は総当たりではなく、Claim の条件から作ったキーの集合で判定する。大きさの上限に収まるリポジトリポリシーでも許可 Caller を数百件書けるため。
func NewSet(callers []AllowedCaller) (Set, *DuplicateAllowedCallers) {
	seen := make(map[string]bool, len(callers))
	var duplicates []int
	for k, caller := range callers {
		nonzero.Require(caller)
		key := caller.condition.key()
		if seen[key] {
			duplicates = append(duplicates, k)
		}
		seen[key] = true
	}
	if len(duplicates) > 0 {
		return Set{}, &DuplicateAllowedCallers{Indexes: duplicates}
	}
	return Set{callers: slices.Clone(callers)}, nil
}
