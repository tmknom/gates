package authn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/request"
)

// Verifier は、固定設定と公開鍵の集合に照らして GATES 用 OIDC JWT を認証する。
type Verifier struct {
	issuer string
	keys   oidc.KeySet
	config *oidc.Config
}

// clockSkew は iat の判定に使う許容時計差である。go-oidc の nbf の猶予は固定値で、テストがこの値との一致を確かめる。
const clockSkew = 5 * time.Minute

// awsAudience は AWS 用 OIDC JWT の Audience で、認証の固定設定（INV-005）が GATES 用 Audience に禁じる値である。
const awsAudience = "sts.amazonaws.com"

// githubURL と、githubURL に "/" を続けた値で始まる値が、認証の固定設定（INV-005）が GATES 用 Audience に禁じる github.com の URL である。
const githubURL = "https://github.com"

// keySetRecorder は、公開鍵の取得の失敗と、署名を検証した Payload を、Verify の戻り値の外に持ち出す。
// go-oidc の Verify は oidc.KeySet の error を %v で包むため、戻り値からは失敗の値を取り出せない。
// go-oidc は署名を検証してから iss、aud、exp、nbf を判定し、それらで拒否すると Payload を返さない。
type keySetRecorder struct {
	keys oidc.KeySet
	// retrievalFailure は、公開鍵の取得の失敗の値で、取得に失敗しなければ nil である
	retrievalFailure error
	claimsSet        claimsset.SignatureVerified
}

// NewVerifier は固定設定を確かめ、Issuer の Discovery と JWKS から公開鍵を取得する Verifier を作る。
// 通信は最初の Authenticate まで行わない。log は除外した JWK の記録に使う。
func NewVerifier(issuer, audience string, now func() time.Time, log *slog.Logger, opts ...Option) (*Verifier, error) {
	issuerURL, err := parseIssuer(issuer)
	if err != nil {
		return nil, err
	}
	if audience == "" {
		return nil, fmt.Errorf("%w: must not be empty", ErrInvalidAudience)
	}
	if audience == awsAudience {
		return nil, fmt.Errorf("%w: must differ from the audience of the OIDC JWT for AWS", ErrInvalidAudience)
	}
	if isGitHubURL(audience) {
		return nil, fmt.Errorf("%w: must not be %s or start with %s/, which does not identify GATES", ErrInvalidAudience, githubURL, githubURL)
	}
	return newVerifier(issuer, audience, newIssuerKeySet(issuerURL, now, log, opts...), now), nil
}

// newVerifier は now を go-oidc の設定に渡し、go-oidc と Authenticate の判定を同じ時計で行う。
func newVerifier(issuer, audience string, keys oidc.KeySet, now func() time.Time) *Verifier {
	config := &oidc.Config{
		ClientID:             audience,
		SupportedSigningAlgs: []string{oidc.RS256},
		Now:                  now,
	}
	return &Verifier{issuer: issuer, keys: keys, config: config}
}

func (r *keySetRecorder) VerifySignature(ctx context.Context, jwt string) ([]byte, error) {
	payload, err := r.keys.VerifySignature(ctx, jwt)
	if err != nil {
		// 公開鍵の集合が失敗の値で返すのは取得の失敗だけで、署名の不一致のような拒否は失敗の値でない error で返す
		if _, ok := errors.AsType[failure.Failure](err); ok {
			r.retrievalFailure = err
		}
		return nil, err
	}
	claimsSet, err := claimsset.NewSignatureVerified(payload)
	// checkClaimsSet が同じ Payload を先に拒否するため届かないが、署名を検証した値を記録できないまま受理しないよう、拒否して Fail Closed にする
	if err != nil {
		return nil, authenticationFailure(failure.NewCondition("invalid claims set"))
	}
	r.claimsSet = claimsSet
	return payload, nil
}

// Authenticate は、未検証の GATES 用 OIDC JWT から Caller を確定し、同じ Payload の文字列の Claim の集合と組にした認証済みの Caller を返す。
// 署名検証済みの Claims Set は、署名検証の後の判定で error を返すときにも返す。署名を検証しなかったときはゼロ値を返す。
//
// error は失敗の値で、種別は認証失敗、Issuer の一時的な障害、内部障害のどれか一つである。
// 拒否の理由は、条件の固定の文言と、Issuer の応答のステータスだけから作る。
// 認証前の Claim の値と、JWT とその断片は未検証の主体の情報で、検証ライブラリ、通信、復号の文言と、Issuer の応答本文や本文から読んだ値には、それらや Issuer が返した任意の内容が入り得るため、拒否の理由に入れない。
func (v *Verifier) Authenticate(ctx context.Context, unverifiedOIDCJWT request.UnverifiedOIDCJWT) (caller.Authenticated, claimsset.SignatureVerified, error) {
	jwt := unverifiedOIDCJWT.Expose()

	// Lambda Design の「取得前の拒否」に当たる条件を、公開鍵を取得する前に判定する
	signature, err := parseCompact(jwt)
	if err != nil {
		return caller.Authenticated{}, claimsset.SignatureVerified{}, err
	}
	if err := checkJOSEHeader(jwt); err != nil {
		return caller.Authenticated{}, claimsset.SignatureVerified{}, err
	}
	// 署名を検証する前の Payload は拒否の判定だけに使い、Caller と署名検証済みの Claims Set は検証済みの Payload から作る
	if err := checkClaimsSet(signature.UnsafePayloadWithoutVerification()); err != nil {
		return caller.Authenticated{}, claimsset.SignatureVerified{}, err
	}

	// 記録先を呼び出しごとに分けるため、呼び出しごとに組み立てる。go-oidc の検証器は値を持つだけで、組み立ては軽い
	recorder := &keySetRecorder{keys: v.keys}
	verified, err := v.verify(ctx, jwt, recorder)
	if err != nil {
		return caller.Authenticated{}, recorder.claimsSet, err
	}
	return caller.NewAuthenticated(verified, recorder.claimsSet.StringClaims()), recorder.claimsSet, nil
}

func (v *Verifier) verify(ctx context.Context, jwt string, recorder *keySetRecorder) (caller.Caller, error) {
	idToken, err := oidc.NewVerifier(v.issuer, recorder, v.config).Verify(ctx, jwt)
	if err != nil {
		if recorder.retrievalFailure != nil {
			return caller.Caller{}, recorder.retrievalFailure
		}
		// go-oidc の文言は JWT の値を含み得るため、error を包まない
		return caller.Caller{}, authenticationFailure(failure.NewCondition("key selection, signature, issuer, audience, or time condition is not satisfied"))
	}

	// Claims は encoding/json (v1) で復号するため、重複したキーを拒否する callerFromClaims に生の JSON を渡す。
	// Verify が同じ Payload を復号済みで失敗しない。失敗しても raw が空のまま callerFromClaims が拒否する
	var raw json.RawMessage
	_ = idToken.Claims(&raw)

	// go-oidc は aud の含有だけを確かめるため、ここでは要素数だけを判定する
	if len(idToken.Audience) != 1 {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("aud must have exactly one value"))
	}
	// go-oidc は iat を読むだけで検証しない
	if idToken.IssuedAt.IsZero() {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("iat is required"))
	}
	now := v.config.Now()
	if idToken.IssuedAt.After(now.Add(clockSkew)) {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("iat must not be later than the current time plus the clock skew"))
	}
	// go-oidc の exp の判定は Expiry.Before(now) で、現在時刻と等しい exp を受理する。設定で変えられないため重ねて判定する
	if !now.Before(idToken.Expiry) {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("exp must be later than the current time"))
	}

	return callerFromClaims(raw)
}

func isGitHubURL(audience string) bool {
	prefix := githubURL + "/"
	return repository.EqualFoldASCII(audience, githubURL) ||
		len(audience) >= len(prefix) && repository.EqualFoldASCII(audience[:len(prefix)], prefix)
}

// parseIssuer は認証の固定設定（INV-005）の条件を Issuer について確かめる。
// go-oidc は JWT の iss を設定の文字列と比べ、Discovery の照合は解析後の値と比べる。
// 解析で変わる値を通すと、Discovery の照合を通ったまま、設定の誤りがすべての JWT の不正に見える。
// Host から組み立て直して比べるのは、ほかの要素を列挙すると、列挙から漏れた表現 (空の Query など) を通すため。
// 空のポートとホスト名のない値は組み立て直しても一致するため、別に判定する。
func parseIssuer(issuer string) (*url.URL, error) {
	issuerURL, err := url.Parse(issuer)
	if err != nil || issuerURL.Hostname() == "" || strings.HasSuffix(issuerURL.Host, ":") ||
		(&url.URL{Scheme: "https", Host: issuerURL.Host}).String() != issuer {
		return nil, fmt.Errorf("%w: must be an https URL with only a host and an optional port", ErrInvalidIssuer)
	}
	return issuerURL, nil
}
