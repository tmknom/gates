// Package policydocument は、保護対象の一覧とリポジトリポリシーの文書を読んで値を作り、値を作れない誤りを文書の中の位置の文言に写す。
// 文書の大きさと書式のバージョンのように、値ではなく文書に課す条件もここで確かめる。
// 値の package が、文書の書式と位置を知らずに値を作れるようにするため。
package policydocument

import (
	"fmt"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/strictyaml"
)

var allowedCallerKeys = []string{"claims", "permissions"}

// ReadAllowedCallers は、許可 Caller の列を読んで許可 Caller の集合を作り、作れない誤りを位置とともに c に加える。
// 重複は同じ集合の中だけで判定する。保護対象の一覧で別の保護対象の許可 Caller とは比べない。
// Claim の条件を作れない許可 Caller は重複の判定に含めず、権限の上限を作れない許可 Caller はゼロ値の権限の上限で含める。条件があれば呼び出し元が結果を捨てる。
// 誤りは許可 Caller ごとに集め、重複の誤りをその許可 Caller の誤りの最後に加えてから、書かれた順に c に移す。重複は列の全体から判定するが、誤りは許可 Caller ごとに書かれた順に示すため。
func ReadAllowedCallers(n strictyaml.Node, path string, c *strictyaml.Conditions) allowedcaller.Set {
	items := strictyaml.ReadSequence(n, path, c)
	conditions := make([]strictyaml.Conditions, len(items))
	var callers []allowedcaller.AllowedCaller
	var positions []int
	for j, item := range items {
		caller, ok := readAllowedCaller(item, fmt.Sprintf("%s[%d]", path, j), &conditions[j])
		if !ok {
			continue
		}
		callers = append(callers, caller)
		positions = append(positions, j)
	}
	set, duplicate := allowedcaller.NewSet(callers)
	if duplicate != nil {
		for _, k := range duplicate.Indexes {
			j := positions[k]
			conditions[j].Add("%s[%d] is a duplicate allowed caller", path, j)
		}
	}
	for j := range conditions {
		for _, condition := range conditions[j].List() {
			c.Add("%s", condition)
		}
	}
	return set
}

// readAllowedCaller は、許可 Caller を一つ読む。許可 Caller の対応か Claim の条件を読めないか、Claim の条件を作れなければ ok に false を返す。
// 必須の名前の欠落は、claims と permissions の対応の中の誤りを示した後に示す。欠落は対応の中の位置ではなく、許可 Caller が満たす条件であるため。
func readAllowedCaller(n strictyaml.Node, path string, c *strictyaml.Conditions) (caller allowedcaller.AllowedCaller, ok bool) {
	fields := strictyaml.ReadFields(n, path, allowedCallerKeys, c)
	if fields == nil {
		return allowedcaller.AllowedCaller{}, false
	}
	claimsPath := path + ".claims"
	condition, missing, conditionOK := readClaimCondition(fields["claims"], claimsPath, c)
	limit := readLimit(fields["permissions"], path+".permissions", c)
	for _, name := range missing {
		c.Add("%s.%s is required", claimsPath, name)
	}
	if !conditionOK {
		return allowedcaller.AllowedCaller{}, false
	}
	return allowedcaller.NewAllowedCaller(condition, limit), true
}

// readClaimCondition は、Claim の名前をキー、Claim の値を値とする対応を、書かれた順の組として読み、Claim の条件を作る。
// 欠けた必須の名前は、示す順を呼び出し元が決めるため、条件に加えずに返す。
// 誤りに Claim の名前と値を含めない理由は YAML Formats に記述する。
func readClaimCondition(n strictyaml.Node, path string, c *strictyaml.Conditions) (condition allowedcaller.ClaimCondition, missing []string, ok bool) {
	written, ok := strictyaml.ReadStringPairs(n, path, c)
	if !ok {
		return allowedcaller.ClaimCondition{}, nil, false
	}
	pairs := make([]allowedcaller.ClaimConditionPair, 0, len(written))
	for _, pair := range written {
		pairs = append(pairs, allowedcaller.ClaimConditionPair{Name: pair.Key, Value: pair.Value})
	}
	condition, invalid := allowedcaller.NewClaimCondition(pairs)
	if invalid == nil {
		return condition, nil, true
	}
	if invalid.Empty {
		c.Add("%s must have at least one claim", path)
	}
	for _, i := range invalid.DuplicateNameIndexes {
		c.Add("%s: entries[%d] is a duplicate claim name", path, i)
	}
	return allowedcaller.ClaimCondition{}, invalid.MissingNames, false
}

// readLimit は、権限名をキー、水準を値とする対応を、書かれた順の組として権限の上限に渡す。
// 権限名の重複も権限の上限の条件として判定させるため、キーの重複をここでは判定しない。
func readLimit(n strictyaml.Node, path string, c *strictyaml.Conditions) permission.Limit {
	pairs, ok := strictyaml.ReadStringPairs(n, path, c)
	if !ok {
		return permission.Limit{}
	}
	entries := make([]permission.LimitEntry, 0, len(pairs))
	for _, pair := range pairs {
		entries = append(entries, permission.LimitEntry{Name: pair.Key, Level: pair.Value})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		c.Add("%s: %v", path, err)
	}
	return limit
}
