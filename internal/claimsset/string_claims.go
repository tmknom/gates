package claimsset

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// StringClaims は、署名検証済みの Claims Set のうち、値が JSON の文字列である Claim の、名前から値への対応（文字列の Claim の集合）である。
// Authorization に渡すのはこの値だけで、Claims Set の全体と文字列でない値を読める形にしない。理由は Lambda Design の「Logical Components」に記述する。
type StringClaims struct {
	values map[string]string
}

// StringClaim は、エスケープを解いた後の名前が一致する Claim の、エスケープを解いた後の値を返す。
// Claims Set にない Claim と、値が文字列でない Claim には false を返す。
func (c StringClaims) StringClaim(name string) (string, bool) {
	value, ok := c.values[name]
	return value, ok
}

// stringClaim は、Claim の値のうち、文字列だけを復号する。
// 文字列でない値を any に復号しないのは、範囲外の数値などの復号の失敗で、照合に使わない Claim が Claims Set 全体を拒否させないためである。
type stringClaim struct {
	value    string
	isString bool
}

func (c *stringClaim) UnmarshalJSONFrom(d *jsontext.Decoder) error {
	if d.PeekKind() != '"' {
		return d.SkipValue()
	}
	c.isString = true
	return json.UnmarshalDecode(d, &c.value)
}

// newStringClaims は、JSON オブジェクトのトップレベルの Claim のうち、値が文字列のものを集める。JSON オブジェクトでなければ false を返す。
// 値の復号の失敗はオブジェクト全体の失敗にし、Claim を黙って落とさない。監査記録に残した Claim が照合からだけ消えないようにするため。
func newStringClaims(object jsontext.Value) (StringClaims, bool) {
	var members map[string]stringClaim
	if err := json.Unmarshal(object, &members); err != nil || members == nil {
		return StringClaims{}, false
	}
	values := make(map[string]string)
	for name, member := range members {
		if member.isString {
			values[name] = member.value
		}
	}
	return StringClaims{values: values}, true
}
