package signedtoken

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/tmknom/gates/internal/failure"
)

const (
	testAudience = "gates"
	testKeyID    = "test-key"
)

// testNow は validClaims の iat と同じ時刻で、実時間に依存せず時間条件の境界を確かめるために固定する。
var testNow = time.Unix(1700000000, 0)

// discardLog は、ログを確かめないテストが Verifier に渡す logger である。
var discardLog = slog.New(slog.DiscardHandler)

// sharedKey は、鍵の生成が遅いため 1 回だけ作る。
var sharedKey = sync.OnceValues(func() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
})

// claimAliasLetters は、GOJ-CLAIM-NAME-ALIAS が別名の範囲として定める、別名を持つ 5 つの Claim 名の各文字と同じ文字に畳み込まれる文字の組である。
var claimAliasLetters = map[rune][]rune{
	'a': []rune("aA"), 'b': []rune("bB"), 'd': []rune("dD"), 'e': []rune("eE"),
	'f': []rune("fF"), 'i': []rune("iI"), 'n': []rune("nN"), 'p': []rune("pP"),
	's': []rune("sSſ"), 't': []rune("tT"), 'u': []rune("uU"), 'x': []rune("xX"),
}

// validClaims は、登録済みの Claim の判定を通る Claim の組を返す。判定に読まない Claim（jti）も含む。
func validClaims() map[string]any {
	return map[string]any{
		"iss": "https://token.actions.githubusercontent.com",
		"aud": "gates",
		"exp": 1700000300,
		"iat": 1700000000,
		"nbf": 1699999700,
		"jti": "example-jti",
	}
}

func marshalClaims(t *testing.T, claims map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	return b
}

func claimsWith(overrides map[string]any) map[string]any {
	claims := validClaims()
	maps.Copy(claims, overrides)
	return claims
}

func claimsWithout(names ...string) map[string]any {
	claims := validClaims()
	for _, name := range names {
		delete(claims, name)
	}
	return claims
}

// validClaimsAnd は、正当な Claim の組の末尾に JSON のメンバーを足す。復号以外の規則で拒否されない状態で、復号の規則を確かめるため。
func validClaimsAnd(t *testing.T, members string) string {
	t.Helper()
	return strings.TrimSuffix(string(marshalClaims(t, validClaims())), "}") + "," + members + "}"
}

// claimAliases は、各文字を letters の返す文字に置き換えて作れる名前のうち元の名前と異なるものを、元の名前を値とする map で返す。
func claimAliases(letters func(rune) []rune) map[string]string {
	aliases := map[string]string{}
	for _, name := range []string{"iss", "aud", "exp", "iat", "nbf"} {
		spellings := []string{""}
		for _, r := range name {
			var next []string
			for _, prefix := range spellings {
				for _, letter := range letters(r) {
					next = append(next, prefix+string(letter))
				}
			}
			spellings = next
		}
		for _, spelling := range spellings {
			if spelling != name {
				aliases[spelling] = name
			}
		}
	}
	return aliases
}

func testClock() time.Time { return testNow }

// testKey は、テストが共有する鍵を返す。
func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := sharedKey()
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	return key
}

// generateKey は、共有する鍵と異なる鍵を作る。
func generateKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	return key
}

// signWithKeyID は keyID をヘッダーの kid に書く。keyID が空なら kid のない JWT になる。
func signWithKeyID(t *testing.T, algorithm jose.SignatureAlgorithm, key *rsa.PrivateKey, keyID string, payload []byte) string {
	t.Helper()
	signingKey := jose.SigningKey{Algorithm: algorithm, Key: jose.JSONWebKey{Key: key, KeyID: keyID}}
	signer, err := jose.NewSigner(signingKey, nil)
	if err != nil {
		t.Fatalf("NewSigner returned error: %v", err)
	}
	signed, err := signer.Sign(payload)
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}
	token, err := signed.CompactSerialize()
	if err != nil {
		t.Fatalf("CompactSerialize returned error: %v", err)
	}
	return token
}

// escapedName は、先頭の文字を Unicode エスケープで書いた JSON の文字列を返す。エスケープを解いた後の名前で比較されることを確かめるため。
func escapedName(name string) string {
	return fmt.Sprintf(`"%cu%04x%s"`, '\\', name[0], name[1:])
}

// tokenPayload は、JWS Compact Serialization の token の Payload を復号して返す。
func tokenPayload(t *testing.T, token string) []byte {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts, want 3", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("DecodeString returned error: %v", err)
	}
	return payload
}

// verify は、Verify の error か、署名を検証した後の登録済みの Claim の判定の失敗を返す。
// 拒否を確かめるテストが、署名を検証する前と後のどちらで拒否されたかによらず、拒否の種別と文言を確かめるため。
func verify(ctx context.Context, verifier *Verifier, token string) error {
	payload, err := verifier.Verify(ctx, token)
	if err != nil {
		return err
	}
	return payload.RegisteredClaims()
}

// hasKind は、err が kind の種別の失敗の値かを返す。一時的な障害は、依存先が Issuer であることも確かめる。
func hasKind(err error, kind failure.Kind) bool {
	f, ok := errors.AsType[failure.Failure](err)
	if !ok || f.Kind() != kind {
		return false
	}
	return kind != failure.KindTransientFailure || f.Dependency() == failure.Issuer
}
