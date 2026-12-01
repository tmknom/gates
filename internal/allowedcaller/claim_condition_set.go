package allowedcaller

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/strictyaml"
)

// ClaimConditionSet は、Claim の条件で照合する許可 Caller の集合である。書かれた順を保つ。ゼロ値は空の集合で、どの要求も許さない。
type ClaimConditionSet struct {
	callers []claimConditionCaller
}

// claimConditionCaller は、Claim の条件と権限の上限の組である許可 Caller である。
// Claim の条件を、必ず持つ repository_id と repository の値と、残りの組に分けて持つ。必須の組を欠く許可 Caller を作れないようにするため。
type claimConditionCaller struct {
	repositoryID string
	repository   string
	others       []strictyaml.ClaimConditionPair
	limit        permission.Limit
}

const (
	repositoryIDClaim = "repository_id"
	repositoryClaim   = "repository"
)

var policyKeys = []string{"claims", "permissions"}

// ReadClaimConditionSet は、許可 Caller の列を読み、INV-016 と INV-017 が許可 Caller に求める条件を確かめる。
// 重複は同じ集合の中だけで判定する。保護対象の一覧で別の保護対象の許可 Caller とは比べない。
// Claim の条件を読めないか必須の名前を欠く許可 Caller は集合に加えない。条件があれば呼び出し元が結果を捨てる。
// 重複は総当たりではなく、Claim の条件から作ったキーの集合で判定する。大きさの上限に収まるリポジトリポリシーでも許可 Caller を数百件書けるため。
func ReadClaimConditionSet(n strictyaml.Node, path string, c *strictyaml.Conditions) ClaimConditionSet {
	var callers []claimConditionCaller
	seen := make(map[string]bool)
	for j, item := range strictyaml.ReadSequence(n, path, c) {
		path := fmt.Sprintf("%s[%d]", path, j)
		fields := strictyaml.ReadFields(item, path, policyKeys, c)
		if fields == nil {
			continue
		}
		condition, conditionOK := strictyaml.ReadClaimCondition(fields["claims"], path+".claims", c)
		limit := strictyaml.ReadLimit(fields["permissions"], path+".permissions", c)
		if !conditionOK {
			continue
		}
		caller, ok := newClaimConditionCaller(condition, limit, path+".claims", c)
		if !ok {
			continue
		}
		key := conditionKey(condition)
		if seen[key] {
			c.Add("%s is a duplicate allowed caller", path)
		}
		seen[key] = true
		callers = append(callers, caller)
	}
	return ClaimConditionSet{callers: callers}
}

// newClaimConditionCaller の必須の組を求める理由は Domain Model の「Protected Repositories」に記述する。
func newClaimConditionCaller(condition []strictyaml.ClaimConditionPair, limit permission.Limit, path string, c *strictyaml.Conditions) (claimConditionCaller, bool) {
	caller := claimConditionCaller{limit: limit}
	var hasRepositoryID, hasRepository bool
	for _, pair := range condition {
		switch pair.Name {
		case repositoryIDClaim:
			caller.repositoryID, hasRepositoryID = pair.Value, true
		case repositoryClaim:
			caller.repository, hasRepository = pair.Value, true
		default:
			caller.others = append(caller.others, pair)
		}
	}
	if !hasRepositoryID {
		c.Add("%s.%s is required", path, repositoryIDClaim)
	}
	if !hasRepository {
		c.Add("%s.%s is required", path, repositoryClaim)
	}
	return caller, hasRepositoryID && hasRepository
}

// conditionKey は、Claim の条件を名前と値の組の集合として比べるキーを返す。
// 組を名前で並べ、名前と値の長さを前置してつなぐ。区切りの文字だけでつなぐと、区切りの文字を含む値の組と別の組が同じキーになるため。
// 名前は Claim の条件の中で重複しないため、名前で並べれば順序は一つに決まる。
func conditionKey(condition []strictyaml.ClaimConditionPair) string {
	sorted := slices.SortedFunc(slices.Values(condition), func(a, b strictyaml.ClaimConditionPair) int {
		return strings.Compare(a.Name, b.Name)
	})
	var key strings.Builder
	for _, pair := range sorted {
		for _, s := range []string{pair.Name, pair.Value} {
			key.WriteString(strconv.Itoa(len(s)))
			key.WriteByte(':')
			key.WriteString(s)
		}
	}
	return key.String()
}
