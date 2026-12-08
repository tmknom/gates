package authz

import (
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/stringclaims"
)

// AuthenticatedTokenRequest は、発行要求と、それを出した認証済みの Caller の組（認証済みの発行要求）である。
// 事前認可、ポリシー読み取り許可の確定、発行許可の確定が、同じ Caller、文字列の Claim の集合、発行要求で判定するよう、一つの値で渡す。
// フィールドを非公開にし、ゼロ値以外は NewAuthenticatedTokenRequest でしか作れないようにする。
type AuthenticatedTokenRequest struct {
	caller       caller.Caller
	claims       stringclaims.StringClaims
	tokenRequest request.TokenRequest
}

// NewAuthenticatedTokenRequest は、認証済みの Caller と発行要求から認証済みの発行要求を作る。
// Caller と文字列の Claim の集合を別々に受け取らない理由は Lambda Design の「Logical Components」に記述する。
func NewAuthenticatedTokenRequest(authenticated caller.Authenticated, tokenRequest request.TokenRequest) AuthenticatedTokenRequest {
	return AuthenticatedTokenRequest{caller: authenticated.Caller(), claims: authenticated.StringClaims(), tokenRequest: tokenRequest}
}

// isZero は、認証を経た Caller か形式検証を経た発行要求を持たない値かを返す。ゼロ値と、どちらかのゼロ値から作った値が当たる。
// NewCaller を経た Caller の Owner ID はゼロ値にならず、形式検証を経た発行要求は対象を 1 件以上持つため、その二つで見分ける。
func (r AuthenticatedTokenRequest) isZero() bool {
	return r.caller.OwnerID().IsZero() || len(r.tokenRequest.Repositories()) == 0
}
