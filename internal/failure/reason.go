package failure

import "fmt"

// Condition は、満たさなかった条件か、失敗した呼び出しの識別である。拒否の理由の固定の部分を表す。
// 前に足す段階の名前と位置（`repositories[%d]` など）の書式にも使う。どちらも、コードが定めた固定の文言に、型で限った値を埋めたものだからである。
// 可変の部分は、書式の動詞の位置に Value で埋める。
type Condition struct {
	format conditionFormat
}

var conditionGitHubRequestID = NewCondition("github request id %q")

// conditionFormat を非公開の型にし、NewCondition に定数の文字列だけを渡せるようにする。
// 型付きでない定数は非公開の型に代入できるが、string の変数は代入できないため、実行時の値が条件の文言に入る経路がない。
type conditionFormat string

// Reason は、拒否の理由である。条件の識別と、型で限った可変の部分だけから作る。
// フィールドを非公開にし、ゼロ値以外は NewReason でしか作れないようにする。
type Reason struct {
	text string
}

// NewCondition は、条件を作る。format は定数の文字列だけを受け取る。
// 可変の部分を埋める位置には、fmt の書式の動詞（位置とステータスは %d、識別子は %q）を書く。
func NewCondition(format conditionFormat) Condition {
	return Condition{format: format}
}

// NewReason は、条件の書式に values を埋めた拒否の理由を作る。
func NewReason(c Condition, values ...Value) Reason {
	return Reason{text: c.render(values)}
}

// Prefixed は、段階の名前か位置を前に足した拒否の理由を返す。下位の部品が作った理由を、上位の部品が包む代わりに使う。
func (r Reason) Prefixed(c Condition, values ...Value) Reason {
	return Reason{text: c.render(values) + ": " + r.text}
}

// WithGitHubRequestID は、GitHub の request ID を、相関 ID と見分けるラベルを付けて後ろに足した拒否の理由を返す。
// GitHub API の呼び出しの失敗と照合失敗が、同じ表記で request ID を書くために使う。
func (r Reason) WithGitHubRequestID(id GitHubRequestID) Reason {
	return Reason{text: r.text + ", " + conditionGitHubRequestID.render([]Value{id})}
}

// String は、拒否の理由の表記を返す。
func (r Reason) String() string {
	return r.text
}

// IsZero は、NewReason を経ていないゼロ値かを返す。
func (r Reason) IsZero() bool {
	return r.text == ""
}

func (c Condition) render(values []Value) string {
	if len(values) == 0 {
		return string(c.format)
	}
	args := make([]any, len(values))
	for i, v := range values {
		args[i] = v
	}
	return fmt.Sprintf(string(c.format), args...)
}
