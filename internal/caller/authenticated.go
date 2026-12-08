package caller

import "github.com/tmknom/gates/internal/stringclaims"

// Authenticated は、Caller と、その Caller を確定した GATES 用 OIDC JWT の署名検証済みの Claims Set の文字列の Claim の集合の組（認証済みの Caller）である。
// 二つを一つの値で運ぶ理由は Lambda Design の「Logical Components」に記述する。
// フィールドを非公開にし、ゼロ値以外は NewAuthenticated でしか作れないようにする。
type Authenticated struct {
	caller Caller
	claims stringclaims.StringClaims
}

// NewAuthenticated は、同じ GATES 用 OIDC JWT の同じ Payload から作った Caller と文字列の Claim の集合を組にする。
// 同じ Payload に由来することは呼び出し側が保つ。
func NewAuthenticated(c Caller, claims stringclaims.StringClaims) Authenticated {
	return Authenticated{caller: c, claims: claims}
}

// Caller は、Caller を返す。
func (a Authenticated) Caller() Caller {
	return a.caller
}

// StringClaims は、Caller を確定した JWT の文字列の Claim の集合を返す。
func (a Authenticated) StringClaims() stringclaims.StringClaims {
	return a.claims
}
