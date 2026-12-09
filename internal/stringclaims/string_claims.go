// Package stringclaims は、文字列の Claim の集合である。
// 認可が許可 Caller の Claim の条件と照合するのはこの値だけで、署名検証済みの Claims Set の全体を受け取らない。理由は Lambda Design の「Logical Components」に記述する。
package stringclaims

import "maps"

// StringClaims は、署名検証済みの Claims Set から、Claim の名前で文字列の値を引くための見え方（文字列の Claim の集合）である。
// 値が JSON の文字列である Claim の、名前から値への対応で持つ。
// ゼロ値は Claim を持たない集合である。
type StringClaims struct {
	values map[string]string
}

// New は、Claim の名前から値への対応を写して、文字列の Claim の集合を作る。
func New(values map[string]string) StringClaims {
	return StringClaims{values: maps.Clone(values)}
}

// StringClaim は、名前が一致する Claim の値を返す。集合にない名前には false を返す。
func (c StringClaims) StringClaim(name string) (string, bool) {
	value, ok := c.values[name]
	return value, ok
}
