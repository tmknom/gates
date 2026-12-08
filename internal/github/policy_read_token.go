package github

import (
	"github.com/tmknom/gates/internal/credential"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
)

// PolicyReadToken は、ポリシー読み取りトークンの発行応答から読み取ったポリシー読み取りトークンである。
// GitHub の上では Installation Access Token と同じ形だが、値を取り出せるのが GitHub Client だけのため、別の型にして公開の取り出し口を持たせない。
// 照合の package（internal/issuance）は、この型を issuance.PolicyReadToken として運ぶ。
type PolicyReadToken struct {
	credential.Redacted
	// credential.Redacted の規則に従い、ポインタで持つ
	value *string
}

// IsZero は、発行応答から読み取っていないゼロ値かを返す。
func (t PolicyReadToken) IsZero() bool {
	return t.value == nil
}

// MarkPolicyReadToken は、issuance.PolicyReadToken を満たすための印である。
func (PolicyReadToken) MarkPolicyReadToken() {}

// expose は、GitHub API の認証に使う値を返す。
func (t PolicyReadToken) expose() string {
	// ゼロ値は発行応答から読み取ったトークンではなく、送る値がない
	nonzero.Require(t)
	return *t.value
}

// policyReadTokenOf は、照合の package が運んだポリシー読み取りトークンを、この package の型に戻す。
// 発行結果を作れるのは GitHub Client だけのため、ほかの型は渡らない。渡ればゼロ値になり、expose が止める。
func policyReadTokenOf(token issuance.PolicyReadToken) PolicyReadToken {
	t, _ := token.(PolicyReadToken)
	return t
}
