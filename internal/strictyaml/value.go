package strictyaml

import (
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// ClaimConditionPair は、Claim の条件に書かれた、Claim の名前と値の組である。
type ClaimConditionPair struct {
	Name  string
	Value string
}

type stringPair struct {
	key   string
	value string
}

// ReadRepositoryID は、ID を引用符で囲んだ 10 進表記として読む。理由は YAML Formats の「Protected Repositories」に記述する。
func ReadRepositoryID(n Node, path string, c *Conditions) (githubid.RepositoryID, bool) {
	s, ok := readQuoted(n, path, c)
	if !ok {
		return githubid.RepositoryID{}, false
	}
	id, err := githubid.ParseRepositoryID(s)
	if err != nil {
		c.Add("%s %v", path, err)
		return githubid.RepositoryID{}, false
	}
	return id, true
}

// ReadRepositoryName は、オーナー名を含まないリポジトリ名を読む。
func ReadRepositoryName(n Node, path string, c *Conditions) (string, bool) {
	s, ok := ReadString(n, path, c)
	if !ok {
		return "", false
	}
	if err := repository.ValidateRepositoryName(s); err != nil {
		c.Add("%s %v", path, err)
		return "", false
	}
	return s, true
}

// ReadLimit は、権限名をキー、水準を値とする対応を、書かれた順の組として権限の上限に渡す。
// 権限名の重複も権限の上限の条件として判定させるため、キーの重複をここでは判定しない。
func ReadLimit(n Node, path string, c *Conditions) permission.Limit {
	pairs, ok := readStringPairs(n, path, c)
	if !ok {
		return permission.Limit{}
	}
	entries := make([]permission.LimitEntry, 0, len(pairs))
	for _, pair := range pairs {
		entries = append(entries, permission.LimitEntry{Name: pair.key, Level: pair.value})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		c.Add("%s: %v", path, err)
	}
	return limit
}

// ReadClaimCondition は、Claim の名前をキー、Claim の値を値とする対応を、書かれた順の組として読む。
// 名前と値の文字種、長さ、形式を問わない理由と、誤りに名前と値を含めないことは YAML Formats に記述する。
func ReadClaimCondition(n Node, path string, c *Conditions) ([]ClaimConditionPair, bool) {
	pairs, ok := readStringPairs(n, path, c)
	if !ok {
		return nil, false
	}
	if len(pairs) == 0 {
		c.Add("%s must have at least one claim", path)
		return nil, false
	}
	condition := make([]ClaimConditionPair, 0, len(pairs))
	names := make(map[string]bool, len(pairs))
	valid := true
	for i, pair := range pairs {
		if names[pair.key] {
			c.Add("%s: entries[%d] is a duplicate claim name", path, i)
			valid = false
		}
		names[pair.key] = true
		condition = append(condition, ClaimConditionPair{Name: pair.key, Value: pair.value})
	}
	return condition, valid
}

// readStringPairs は、キーも値も文字列のスカラーである対応を、書かれた順の組として返す。
// YAML として読めない組（文字列でないキー、マージキー、エイリアス、文字列でない値）があれば、ok に false を返し、呼び出し元はほかの組の誤りを示さない。
// 読めない組を除いて確かめると、示す位置が書かれた順とずれるためである。
func readStringPairs(n Node, path string, c *Conditions) ([]stringPair, bool) {
	pairs, complete, ok := readMapping(n, path, c)
	if !ok {
		return nil, false
	}
	read := make([]stringPair, 0, len(pairs))
	for _, pair := range pairs {
		if !accept(pair.value, c) {
			complete = false
			continue
		}
		if !isString(pair.value) {
			c.Add("%s: entries[%d] has a value that is not a string", path, pair.index)
			complete = false
			continue
		}
		read = append(read, stringPair{key: pair.key, value: pair.value.node.Value})
	}
	return read, complete
}
