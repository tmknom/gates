package allowedcaller

import (
	"slices"
	"strconv"
	"strings"
)

// ClaimConditionPair は、Claim の条件の、Claim の名前と値の組である。
type ClaimConditionPair struct {
	Name  string
	Value string
}

// ClaimCondition は、Claim の条件である。
// 必ず持つ repository_id と repository の値と、残りの組に分けて持つ。必須の組を欠く Claim の条件を作れないようにするため。
// constructed は、NewClaimCondition を経たことを表す。値が空文字列の有効な条件と、ゼロ値を見分けるため。
type ClaimCondition struct {
	repositoryID string
	repository   string
	others       []ClaimConditionPair
	constructed  bool
}

// InvalidClaimCondition は、名前と値の組の列から Claim の条件を作れない理由である。
// 位置を組の列の何番目かと欠けた必須の名前で持ち、組の名前と値を持たない。誤りの文言に Claim の条件の名前と値を含めないため（YAML Formats）。
type InvalidClaimCondition struct {
	Empty bool
	// DuplicateNameIndexes は、前の組と名前が同じ組の、列の中の位置である。
	DuplicateNameIndexes []int
	MissingNames         []string
}

const (
	repositoryIDClaim = "repository_id"
	repositoryClaim   = "repository"
)

// NewClaimCondition は、名前と値の組の列から、INV-016 と INV-017 が Claim の条件に求める条件を確かめて Claim の条件を作る。
// 作れなければ、作れない理由を返す。名前と値の文字種、長さ、形式は問わない（INV-016、INV-017）。必須の組を求める理由は Domain Model の「Protected Repositories」に記述する。
// 組がない、名前が重複する組がある、必須の名前が欠けている、の順に確かめ、最初に当たった理由だけを返す。前の理由に当たる組の列は名前から値への対応になっておらず、後の条件を確かめる対象にならないため。
func NewClaimCondition(pairs []ClaimConditionPair) (ClaimCondition, *InvalidClaimCondition) {
	if len(pairs) == 0 {
		return ClaimCondition{}, &InvalidClaimCondition{Empty: true}
	}
	names := make(map[string]bool, len(pairs))
	var duplicates []int
	for i, pair := range pairs {
		if names[pair.Name] {
			duplicates = append(duplicates, i)
		}
		names[pair.Name] = true
	}
	if len(duplicates) > 0 {
		return ClaimCondition{}, &InvalidClaimCondition{DuplicateNameIndexes: duplicates}
	}
	var missing []string
	for _, name := range []string{repositoryIDClaim, repositoryClaim} {
		if !names[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return ClaimCondition{}, &InvalidClaimCondition{MissingNames: missing}
	}
	condition := ClaimCondition{constructed: true}
	for _, pair := range pairs {
		switch pair.Name {
		case repositoryIDClaim:
			condition.repositoryID = pair.Value
		case repositoryClaim:
			condition.repository = pair.Value
		default:
			condition.others = append(condition.others, pair)
		}
	}
	return condition, nil
}

// IsZero は、Claim の条件が NewClaimCondition を経ていないかを返す。
func (c ClaimCondition) IsZero() bool {
	return !c.constructed
}

// key は、Claim の条件を名前と値の組の集合として比べるキーを返す。
// 組を名前で並べ、名前と値の長さを前置してつなぐ。区切りの文字だけでつなぐと、区切りの文字を含む値の組と別の組が同じキーになるため。
// 名前は Claim の条件の中で重複しないため、名前で並べれば順序は一つに決まる。
func (c ClaimCondition) key() string {
	all := append([]ClaimConditionPair{{Name: repositoryIDClaim, Value: c.repositoryID}, {Name: repositoryClaim, Value: c.repository}}, c.others...)
	slices.SortFunc(all, func(a, b ClaimConditionPair) int {
		return strings.Compare(a.Name, b.Name)
	})
	var key strings.Builder
	for _, pair := range all {
		for _, s := range []string{pair.Name, pair.Value} {
			key.WriteString(strconv.Itoa(len(s)))
			key.WriteByte(':')
			key.WriteString(s)
		}
	}
	return key.String()
}
