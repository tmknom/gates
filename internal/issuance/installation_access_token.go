package issuance

import (
	"github.com/tmknom/gates/internal/credential"
	"github.com/tmknom/gates/internal/nonzero"
)

// InstallationAccessToken は、発行応答から読み取った Installation Access Token である。
// 値を取り出せるコンポーネントは、Lambda Design の「Logical Components」の資格情報の表に従う。
type InstallationAccessToken struct {
	credential.Redacted
	// credential.Redacted の規則に従い、ポインタで持つ
	value *string
}

// NewInstallationAccessToken は、発行応答のトークン文字列を Installation Access Token にする。呼ぶのは GitHub Client だけである。
// 読み取る文字列の規則は Lambda Design の「GitHub Client」に記述する。
func NewInstallationAccessToken(value string) InstallationAccessToken {
	return InstallationAccessToken{value: &value}
}

// IsZero は、NewInstallationAccessToken を経ていないゼロ値かを返す。
func (t InstallationAccessToken) IsZero() bool {
	return t.value == nil
}

// Expose は、値を返す。呼ぶのは、成功応答を書く Lambda Handler と、失効の要求に付ける GitHub Client だけである。
func (t InstallationAccessToken) Expose() string {
	// ゼロ値は発行応答から読み取ったトークンではなく、送る値も応答に入れる値もない
	nonzero.Require(t)
	return *t.value
}
