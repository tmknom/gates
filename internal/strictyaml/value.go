package strictyaml

import (
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
)

// StringPair は、対応の中の、キーも値も文字列のスカラーである組である。
type StringPair struct {
	Key   string
	Value string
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

// ReadStringPairs は、キーも値も文字列のスカラーである対応を、書かれた順の組として返す。キーの重複は、キーの意味によって扱いが変わるため、呼び出し元が判定する。
// YAML として読めない組（文字列でないキー、マージキー、エイリアス、文字列でない値）があれば、ok に false を返し、呼び出し元はほかの組の誤りを示さない。
// 読めない組を除いて確かめると、示す位置が書かれた順とずれるためである。
func ReadStringPairs(n Node, path string, c *Conditions) ([]StringPair, bool) {
	pairs, complete, ok := readMapping(n, path, c)
	if !ok {
		return nil, false
	}
	read := make([]StringPair, 0, len(pairs))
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
		read = append(read, StringPair{Key: pair.key, Value: pair.value.node.Value})
	}
	return read, complete
}
