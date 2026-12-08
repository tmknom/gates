package github

import (
	"github.com/tmknom/gates/internal/credential"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
)

// AppJWT は、KMS Signer が作り、GitHub Client が GitHub API の認証に使う GitHub App JWT である。
// 値を取り出す口を非公開にし、GitHub Client の外で値を読めないことを型で守る。
// KMS Signer と Token Issuer は、この型を issuance.AppJWT として運ぶ。
type AppJWT struct {
	credential.Redacted
	// credential.Redacted の規則に従い、ポインタで持つ
	value *string
}

// NewAppJWT は、JWS Compact Serialization の GitHub App JWT を AppJWT にする。
// 参照できるのは Runtime Entry だけである。理由は Lambda Design の「Logical Components」にある。
// 形を検証しないのは、形を保証するのが組み立てる KMS Signer で、受け付けるかを判定するのが GitHub だからである。
func NewAppJWT(compact string) issuance.AppJWT {
	return AppJWT{value: &compact}
}

// IsZero は、NewAppJWT を経ていないゼロ値かを返す。
func (j AppJWT) IsZero() bool {
	return j.value == nil
}

// MarkAppJWT は、issuance.AppJWT を満たすための印である。
func (AppJWT) MarkAppJWT() {}

// expose は、GitHub API の認証に使う値を返す。
func (j AppJWT) expose() string {
	// ゼロ値は NewAppJWT を経ておらず、認証に送る値がない
	nonzero.Require(j)
	return *j.value
}

// appJWTOf は、KMS Signer と Token Issuer が運んだ GitHub App JWT を、この package の型に戻す。
// NewAppJWT を参照できるのは Runtime Entry だけのため、ほかの型は渡らない。渡ればゼロ値になり、expose が止める。
func appJWTOf(appJWT issuance.AppJWT) AppJWT {
	j, _ := appJWT.(AppJWT)
	return j
}
