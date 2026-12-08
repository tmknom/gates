// Package signedtoken は、GATES 用 OIDC JWT を標準仕様に沿って検証する、認証の標準仕様に沿う検証である。
// GitHub に固有の Claim を解釈せず、署名を検証した Payload を返す。
package signedtoken

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/repository"
)

// Verifier は、固定設定と公開鍵の集合に照らして GATES 用 OIDC JWT を検証する。
type Verifier struct {
	issuer string
	keys   oidc.KeySet
	config *oidc.Config
}

// Payload は、署名を検証した GATES 用 OIDC JWT の Payload と、その登録済みの Claim の判定の結果である。
// フィールドを非公開にし、署名を検証した Payload を Verify の外で作れないようにする。外で作れるゼロ値は RegisteredClaims が拒否する。
type Payload struct {
	raw []byte
	// registeredClaims は、登録済みの Claim の判定で拒否したときの失敗の値で、受理したときは nil である
	registeredClaims error
}

// keySetRecorder は、公開鍵の取得の失敗と、署名を検証した Payload を、Verify の戻り値の外に持ち出す。
// go-oidc の Verify は oidc.KeySet の error を %v で包むため、戻り値からは失敗の値を取り出せない。
// go-oidc は署名を検証してから iss、aud、exp、nbf を判定し、それらで拒否すると Payload を返さない。
type keySetRecorder struct {
	keys oidc.KeySet
	// retrievalFailure は、公開鍵の取得の失敗の値で、取得に失敗しなければ nil である
	retrievalFailure error
	// payload は、署名を検証した Payload で、署名を検証しなければ nil である
	payload []byte
}

// clockSkew は iat の判定に使う許容時計差である。go-oidc の nbf の猶予は固定値で、テストがこの値との一致を確かめる。
const clockSkew = 5 * time.Minute

// awsAudience は AWS 用 OIDC JWT の Audience で、認証の固定設定（INV-005）が GATES 用 Audience に禁じる値である。
const awsAudience = "sts.amazonaws.com"

// githubURL と、githubURL に "/" を続けた値で始まる値が、認証の固定設定（INV-005）が GATES 用 Audience に禁じる github.com の URL である。
const githubURL = "https://github.com"

// conditionUnverified は、go-oidc が拒否したときの条件である。go-oidc の文言は JWT の値を含み得るため、拒否の理由に使わない。
var conditionUnverified = failure.NewCondition("key selection, signature, issuer, audience, or time condition is not satisfied")

// NewVerifier は固定設定を確かめ、Issuer の Discovery と JWKS から公開鍵を取得する Verifier を作る。
// 通信は最初の Verify まで行わない。log は除外した JWK の記録に使う。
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

// newVerifier は now を go-oidc の設定に渡し、go-oidc と Verify の判定を同じ時計で行う。
func newVerifier(issuer, audience string, keys oidc.KeySet, now func() time.Time) *Verifier {
	config := &oidc.Config{
		ClientID:             audience,
		SupportedSigningAlgs: []string{oidc.RS256},
		Now:                  now,
	}
	return &Verifier{issuer: issuer, keys: keys, config: config}
}

// Verify は、未検証の GATES 用 OIDC JWT の署名を検証し、署名を検証した Payload を返す。
// 登録済みの Claim の判定の結果は Payload が持つ。署名を検証した後の拒否でも、Payload を返すためである。
//
// error は署名を検証できなかったときの失敗の値で、種別は認証失敗、Issuer の一時的な障害、内部障害のどれか一つである。
// 登録済みの Claim の判定の失敗の値は、種別が認証失敗である。
// 拒否の理由は、条件の固定の文言と、Issuer の応答のステータスだけから作る。
// JWT とその断片と Claim の値は未検証の主体の情報で、検証ライブラリ、通信、復号の文言と、Issuer の応答本文や本文から読んだ値には、それらや Issuer が返した任意の内容が入り得るため、拒否の理由に入れない。
func (v *Verifier) Verify(ctx context.Context, jwt string) (Payload, error) {
	// Lambda Design の「取得前の拒否」に当たる条件を、公開鍵を取得する前に判定する
	signature, err := parseCompact(jwt)
	if err != nil {
		return Payload{}, err
	}
	if err := checkJOSEHeader(jwt); err != nil {
		return Payload{}, err
	}
	// 署名を検証する前の Payload は拒否の判定だけに使い、返す Payload は署名を検証したものにする
	if err := checkClaimsSet(signature.UnsafePayloadWithoutVerification()); err != nil {
		return Payload{}, err
	}

	// 記録先を呼び出しごとに分けるため、呼び出しごとに組み立てる。go-oidc の検証器は値を持つだけで、組み立ては軽い
	recorder := &keySetRecorder{keys: v.keys}
	idToken, err := oidc.NewVerifier(v.issuer, recorder, v.config).Verify(ctx, jwt)
	if recorder.payload == nil {
		if recorder.retrievalFailure != nil {
			return Payload{}, recorder.retrievalFailure
		}
		return Payload{}, authenticationFailure(conditionUnverified)
	}
	return Payload{raw: recorder.payload, registeredClaims: v.checkRegisteredClaims(idToken, err)}, nil
}

// checkRegisteredClaims は、署名を検証した JWT の登録済みの Claim の判定の結果を返す。
// rejected は、go-oidc が署名を検証した後に Claim の復号か iss、aud、exp、nbf の判定で拒否したときの error である。
// go-oidc が受理したときは、go-oidc が判定しないか判定が足りない条件を確かめる。
func (v *Verifier) checkRegisteredClaims(idToken *oidc.IDToken, rejected error) error {
	if rejected != nil {
		return authenticationFailure(conditionUnverified)
	}
	// go-oidc は aud の含有だけを確かめるため、ここでは要素数だけを判定する
	if len(idToken.Audience) != 1 {
		return authenticationFailure(failure.NewCondition("aud must have exactly one value"))
	}
	// go-oidc は iat を読むだけで検証しない
	if idToken.IssuedAt.IsZero() {
		return authenticationFailure(failure.NewCondition("iat is required"))
	}
	now := v.config.Now()
	if idToken.IssuedAt.After(now.Add(clockSkew)) {
		return authenticationFailure(failure.NewCondition("iat must not be later than the current time plus the clock skew"))
	}
	// go-oidc の exp の判定は Expiry.Before(now) で、現在時刻と等しい exp を受理する。設定で変えられないため重ねて判定する
	if !now.Before(idToken.Expiry) {
		return authenticationFailure(failure.NewCondition("exp must be later than the current time"))
	}
	return nil
}

// Bytes は、署名を検証した Payload を返す。
func (p Payload) Bytes() []byte {
	return p.raw
}

// RegisteredClaims は、登録済みの Claim の判定で拒否したときの失敗の値を返し、受理したときは nil を返す。
// Verify を経ていないゼロ値は、署名を検証していないため拒否を返し、受理したものとして読ませない。
func (p Payload) RegisteredClaims() error {
	if p.raw == nil {
		return authenticationFailure(conditionUnverified)
	}
	return p.registeredClaims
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
	r.payload = payload
	return payload, nil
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
