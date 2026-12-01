package claimsset

import (
	"encoding/json/jsontext"
	"encoding/json/v2"

	"github.com/tmknom/gates/internal/stringclaims"
)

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
func newStringClaims(object jsontext.Value) (stringclaims.StringClaims, bool) {
	var members map[string]stringClaim
	if err := json.Unmarshal(object, &members); err != nil || members == nil {
		return stringclaims.StringClaims{}, false
	}
	values := make(map[string]string)
	for name, member := range members {
		if member.isString {
			values[name] = member.value
		}
	}
	return stringclaims.New(values), true
}
