// Package strictyaml は、保護対象の一覧とリポジトリポリシーの YAML の文書を、認可に要らない機能を拒否しながら構文の上で読む。
// 値に復号した結果で確かめないのは、復号した値からは、重複したキー、引用符の有無、タグ、アンカーを見分けられないためである。
// 受け付ける範囲と、ID と名前の値の書式は YAML Formats の「Protected Repositories」に従い、満たさなかった条件を位置とともに集める。
package strictyaml

import (
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"

	yaml "go.yaml.in/yaml/v3"
)

// syntaxErrorLine は、YAML のライブラリの構文の誤りの文言のうち、行番号だけを取り出す。文言の残りは入力の断片を含み得るため捨てる。
var syntaxErrorLine = regexp.MustCompile(`^yaml: line ([0-9]+): `)

// Decode は、文書の文字列を確かめてから構文木に復号し、トップレベルの節を返す。
// 文字の符号化が正しくないか、文書を読めないか 1 件もなければ、条件を加えて false とゼロ値の節を返す。ほかの条件は集めて true を返す。
func Decode(document string, c *Conditions) (Node, bool) {
	if !scanText(document, c) {
		return Node{}, false
	}
	root, ok := decodeDocument(document, c)
	if !ok {
		return Node{}, false
	}
	scanTags(root, c)
	return Node{node: root.Content[0]}, true
}

// decodeDocument は、文書を構文木に復号し、文書がちょうど 1 件であることを確かめる。
// 文書を読めないか 1 件もなければ false を返し、2 件目があれば条件を加えて 1 件目を返す。
// 構文木への復号はエイリアスを展開せず、重複したキーも誤りにしないため、それらは読み取りで確かめる。
func decodeDocument(document string, c *Conditions) (*yaml.Node, bool) {
	decoder := yaml.NewDecoder(strings.NewReader(document))
	var root yaml.Node
	if err := decoder.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			c.Add("document must be a mapping")
		} else {
			addSyntaxError(err, c)
		}
		return nil, false
	}
	var next yaml.Node
	if err := decoder.Decode(&next); !errors.Is(err, io.EOF) {
		c.Add("must be a single document")
	}
	return &root, true
}

// scanTags は、構文木のすべての節を書かれた順にたどり、具体的なタグを持つ節を、タグを置いた行とともに拒否する。
// 非特定タグ ! と、それを逐語的に書いた !<!> は、このライブラリでは構文木の印（TaggedStyle）が付かずタグのない節と同じに読まれ、YAML Formats の規定どおり読み飛ばす。
// 入れ子の深さによらずスタックを使い切らないよう、再帰せずに明示的なスタックでたどる。
func scanTags(root *yaml.Node, c *Conditions) {
	stack := []*yaml.Node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n.Style&yaml.TaggedStyle != 0 {
			c.Add("line %d: must not have an explicit tag", n.Line)
		}
		for _, content := range slices.Backward(n.Content) {
			stack = append(stack, content)
		}
	}
}

func addSyntaxError(err error, c *Conditions) {
	if m := syntaxErrorLine.FindStringSubmatch(err.Error()); m != nil {
		c.Add("line %s: is not valid YAML", m[1])
		return
	}
	c.Add("is not valid YAML")
}
