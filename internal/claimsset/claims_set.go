// Package claimsset は、OIDC Verifier が作り、監査記録が書き、許可 Caller の Claim の条件との照合に使う署名検証済みの Claims Set である。
// import できる package を限り、Authorization が Claims Set の全体を受け取れないようにするため、Authorization も使う Caller の package と分ける。
package claimsset

import (
	"encoding/json/jsontext"
	"errors"

	"github.com/tmknom/gates/internal/stringclaims"
)

// SignatureVerified は、署名検証済みの Claims Set である。
// 監査記録に書く JSON と、照合に使う文字列の Claim の集合だけを返す。
// 認証とワークフロー起動属性の判断に使わないことは型では守れず、この package を import できる package を限って守る。
type SignatureVerified struct {
	json         string
	stringClaims stringclaims.StringClaims
}

// ErrInvalidClaimsSet は、RFC 7493 の JSON オブジェクトでない Payload から署名検証済みの Claims Set を作ろうとしたことを表す。
var ErrInvalidClaimsSet = errors.New("invalid claims set")

// NewSignatureVerified は、署名を検証した Payload を JSON として再符号化し、署名検証済みの Claims Set を作る。
// 文字列の Claim の集合を、監査記録に書く再符号化した JSON から作るのは、記録した Claim と照合した Claim を食い違わせないためである。
// EscapeForJS は、slog の JSON Handler が文字列の属性で U+2028 と U+2029 をエスケープするのに揃える。
// Format は数値の表記を変えないため、数値を復号して書き直す方法を採らない。
func NewSignatureVerified(payload []byte) (SignatureVerified, error) {
	value := jsontext.Value(payload).Clone()
	// jsontext のエラー文言は入力の断片を含むため包まない
	if err := value.Format(jsontext.EscapeForJS(true)); err != nil {
		return SignatureVerified{}, ErrInvalidClaimsSet
	}
	stringClaims, ok := newStringClaims(value)
	if !ok {
		return SignatureVerified{}, ErrInvalidClaimsSet
	}
	return SignatureVerified{json: string(value), stringClaims: stringClaims}, nil
}

// IsZero は、NewSignatureVerified を経ていないゼロ値かを返す。
func (s SignatureVerified) IsZero() bool {
	return s.json == ""
}

// StringClaims は、許可 Caller の Claim の条件との照合に使う文字列の Claim の集合を返す。ゼロ値からは、どの Claim も持たない値を返す。
func (s SignatureVerified) StringClaims() stringclaims.StringClaims {
	return s.stringClaims
}

// MarshalJSON は、再符号化した Claims Set の JSON オブジェクトを返す。
func (s SignatureVerified) MarshalJSON() ([]byte, error) {
	return []byte(s.json), nil
}
