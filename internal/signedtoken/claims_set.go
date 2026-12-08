package signedtoken

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"

	"github.com/tmknom/gates/internal/failure"
)

const maxAcceptedNumericDate = 253402300799

// numericDateClaims は、NumericDate の範囲を確かめる Claim と、満たさなかったときの条件である。
// 拒否の理由の条件は定数の文字列だけから作るため、Claim 名を書式で埋めずに、Claim ごとに条件を持つ。
var numericDateClaims = []struct {
	name      string
	condition failure.Condition
}{
	{name: "exp", condition: failure.NewCondition("exp must be an integer NumericDate within the accepted range")},
	{name: "iat", condition: failure.NewCondition("iat must be an integer NumericDate within the accepted range")},
	{name: "nbf", condition: failure.NewCondition("nbf must be an integer NumericDate within the accepted range")},
}

// checkClaimsSet は、go-oidc が読む Claim を受理の判定に使ってよい Claim の組かを、go-oidc が読む前に確かめる。
// go-oidc の Config にこれらの判定を有効にする設定はなく、encoding/json (v1) で読むため、Payload を encoding/json/v2 で読む。
// encoding/json/v2 のエラー文言は入力の断片を含むため包まない。
func checkClaimsSet(rawClaims []byte) error {
	// encoding/json/v2 は null をエラーにせず nil の map に復号するため、nil を JSON オブジェクトでない Claims Set として拒否する
	var claimsSet map[string]jsontext.Value
	if err := json.Unmarshal(rawClaims, &claimsSet); err != nil || claimsSet == nil {
		return authenticationFailure(failure.NewCondition("claims cannot be decoded"))
	}
	for name := range claimsSet {
		if isClaimAlias(name) {
			return authenticationFailure(failure.NewCondition("a claim name is an alias of iss, aud, exp, iat, or nbf"))
		}
	}
	for _, date := range numericDateClaims {
		// exp と iat の欠落は go-oidc の判定と checkRegisteredClaims の判定が拒否し、nbf は欠落を許す
		if value, ok := claimsSet[date.name]; ok && !isAcceptedNumericDate(value) {
			return authenticationFailure(date.condition)
		}
	}
	return nil
}

// isClaimAlias は、GOJ-CLAIM-NAME-ALIAS が拒否する別名かを判定する。
// go-oidc の encoding/json (v1) は別名も正しい名前の Claim として読み、後に現れた値で上書きする。
// strings.EqualFold を使うのは、v1 の名前の照合と同じく Unicode の単純な Case Folding で比べ、U+017F のような ASCII 以外の文字にも一致するため。
func isClaimAlias(name string) bool {
	for _, claimName := range []string{"iss", "aud", "exp", "iat", "nbf"} {
		if name != claimName && strings.EqualFold(name, claimName) {
			return true
		}
	}
	return false
}

// isAcceptedNumericDate は、go-oidc が変換した時刻を受理の判定に使ってよい値かを判定する。
// go-oidc の jsonTime は数字文字列を受理し、小数を切り捨て、範囲の外の値を time.Unix で桁あふれさせる。
// encoding/json/v2 は null を整数に復号してもエラーにしないため、先に種類を確かめる。
// 小数部、指数部、桁あふれの拒否は encoding/json/v2 の整数の復号に任せる。
func isAcceptedNumericDate(value jsontext.Value) bool {
	if value.Kind() != jsontext.KindNumber {
		return false
	}
	var seconds int64
	if err := json.Unmarshal(value, &seconds); err != nil {
		return false
	}
	return 0 <= seconds && seconds <= maxAcceptedNumericDate
}
