// Package oidcjwt は、認証を通る前の GATES 用 OIDC JWT の型を提供する。
package oidcjwt

import (
	"github.com/tmknom/gates/internal/credential"
	"github.com/tmknom/gates/internal/nonzero"
)

// Unverified は、Payload の id_token から取り出した、未検証の GATES 用 OIDC JWT である。
type Unverified struct {
	credential.Redacted
	// credential.Redacted の規則に従い、ポインタで持つ
	value *string
}

// NewUnverified は、Payload の id_token の値から未検証の GATES 用 OIDC JWT を作る。
func NewUnverified(value string) Unverified {
	return Unverified{value: &value}
}

// IsZero は、NewUnverified を経ていないゼロ値かを返す。
func (t Unverified) IsZero() bool {
	return t.value == nil
}

// Expose は、JWT の値を返す。認証のために OIDC Verifier だけが呼ぶ。
func (t Unverified) Expose() string {
	// ゼロ値は Payload の形式検証が error とともに返す値で、認証する値がない
	nonzero.Require(t)
	return *t.value
}
