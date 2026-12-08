// Package authn は、GATES 用 OIDC JWT を認証する OIDC Verifier で、認証の GitHub の Claim の解釈を持つ。
// 標準仕様に沿う検証が返した、署名を検証した Payload から Caller と署名検証済みの Claims Set を作る。
package authn

import (
	"context"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/signedtoken"
)

// Verifier は、GATES 用 OIDC JWT を標準仕様に沿って検証し、GitHub の Claim を解釈して Caller を確定する。
type Verifier struct {
	tokens *signedtoken.Verifier
}

// NewVerifier は、tokens で署名と登録済みの Claim を検証する Verifier を作る。
func NewVerifier(tokens *signedtoken.Verifier) *Verifier {
	return &Verifier{tokens: tokens}
}

// Authenticate は、未検証の GATES 用 OIDC JWT から Caller を確定し、同じ Payload の文字列の Claim の集合と組にした認証済みの Caller を返す。
// 署名検証済みの Claims Set は、署名検証の後の判定で error を返すときにも返す。署名を検証しなかったときはゼロ値を返す。
//
// error は失敗の値で、種別は認証失敗、Issuer の一時的な障害、内部障害のどれか一つである。
// 拒否の理由は、条件の固定の文言と、Issuer の応答のステータスだけから作る。
// 認証前の Claim の値と、JWT とその断片は未検証の主体の情報で、検証ライブラリ、通信、復号の文言と、Issuer の応答本文や本文から読んだ値には、それらや Issuer が返した任意の内容が入り得るため、拒否の理由に入れない。
func (v *Verifier) Authenticate(ctx context.Context, unverifiedOIDCJWT request.UnverifiedOIDCJWT) (caller.Authenticated, claimsset.SignatureVerified, error) {
	payload, err := v.tokens.Verify(ctx, unverifiedOIDCJWT.Expose())
	if err != nil {
		return caller.Authenticated{}, claimsset.SignatureVerified{}, err
	}
	return interpret(payload.Bytes(), payload.RegisteredClaims())
}

// interpret は、署名を検証した Payload から署名検証済みの Claims Set を作り、登録済みの Claim の判定 registeredClaims が受理していれば Caller を確定する。
func interpret(payload []byte, registeredClaims error) (caller.Authenticated, claimsset.SignatureVerified, error) {
	claimsSet, err := claimsset.NewSignatureVerified(payload)
	// 標準仕様に沿う検証が JSON オブジェクトでない Payload を先に拒否するため届かないが、記録できないまま受理しないよう、拒否して Fail Closed にする
	if err != nil {
		return caller.Authenticated{}, claimsset.SignatureVerified{}, authenticationFailure(failure.NewCondition("invalid claims set"))
	}
	if registeredClaims != nil {
		return caller.Authenticated{}, claimsSet, registeredClaims
	}
	verified, err := callerFromClaims(payload)
	if err != nil {
		return caller.Authenticated{}, claimsSet, err
	}
	return caller.NewAuthenticated(verified, claimsSet.StringClaims()), claimsSet, nil
}
