package authn

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/signedtoken"
)

const (
	testAudience = "gates"
	testKeyID    = "test-key"
)

// testNow は validClaims の iat と同じ時刻で、実時間に依存せず時間条件の境界を確かめるために固定する。
var testNow = time.Unix(1700000000, 0)

// sharedKey は、鍵の生成が遅いため 1 回だけ作る。
var sharedKey = sync.OnceValues(func() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
})

// validClaims は、実 JWT と同じく Caller の確定に読まない Claim も含む、正当な Claim の組を返す。
func validClaims() map[string]any {
	return map[string]any{
		"iss":                 "https://token.actions.githubusercontent.com",
		"aud":                 "gates",
		"exp":                 1700000300,
		"iat":                 1700000000,
		"nbf":                 1699999700,
		"jti":                 "example-jti",
		"sub":                 "repo:octo@11/app@22:ref:refs/heads/main",
		"repository":          "octo/app",
		"repository_owner_id": "11",
		"repository_id":       "22",
		"run_id":              "33",
		"run_attempt":         "2",
		"actor":               "octocat",
		"actor_id":            "583231",
		"event_name":          "push",
		"ref":                 "refs/heads/main",
		"sha":                 "ffac537e6cbbf934b08745a378932722df287a53",
		"workflow_ref":        "octo/app/.github/workflows/ci.yml@refs/heads/main",
		"job_workflow_ref":    "octo/app/.github/workflows/job.yml@refs/heads/main",
		"environment":         "production",
	}
}

func validAttributes() caller.WorkflowTriggerAttributes {
	return caller.WorkflowTriggerAttributes{
		Actor:          "octocat",
		ActorID:        "583231",
		EventName:      "push",
		Ref:            "refs/heads/main",
		SHA:            "ffac537e6cbbf934b08745a378932722df287a53",
		WorkflowRef:    "octo/app/.github/workflows/ci.yml@refs/heads/main",
		JobWorkflowRef: "octo/app/.github/workflows/job.yml@refs/heads/main",
		Environment:    "production",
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

func newCaller(t *testing.T, ownerID, repositoryID, runID, runAttempt int64, attributes caller.WorkflowTriggerAttributes) caller.Caller {
	t.Helper()
	c, _, ok := caller.NewCaller(ownerID, repositoryID, runID, runAttempt, attributes)
	if !ok {
		t.Fatal("NewCaller returned not ok")
	}
	return c
}

// validClaimsAnd は、正当な Claim の組の末尾に JSON のメンバーを足す。復号以外の規則で拒否されない状態で、復号の規則を確かめるため。
func validClaimsAnd(t *testing.T, members string) string {
	t.Helper()
	return strings.TrimSuffix(string(marshalClaims(t, validClaims())), "}") + "," + members + "}"
}

// escapedName は、先頭の文字を Unicode エスケープで書いた JSON の文字列を返す。エスケープを解いた後の名前で比較されることを確かめるため。
func escapedName(name string) string {
	return fmt.Sprintf(`"%cu%04x%s"`, '\\', name[0], name[1:])
}

func unverifiedOIDCJWT(t *testing.T, token string) request.UnverifiedOIDCJWT {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"version":      1,
		"id_token":     token,
		"repositories": []string{"octo/app"},
		"permissions":  map[string]string{"contents": "read"},
	})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	raw, _, err := request.Validate(payload)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	return raw
}

// hasKind は、err が kind の種別の失敗の値かを返す。
func hasKind(err error, kind failure.Kind) bool {
	f, ok := errors.AsType[failure.Failure](err)
	return ok && f.Kind() == kind
}

// testKey は、テストが共有する鍵を返す。
func testKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := sharedKey()
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	return key
}

// issuerStub は、testKey の公開鍵を JWKS で公開する Issuer で、Verifier の組み立てと、その Issuer の JWT の署名を受け持つ。
// 認証の入口を、標準仕様に沿う検証の部品を差し替えずに確かめるため、実際の取得を通す。
type issuerStub struct {
	server *httptest.Server
	// jwksStatus は、0 でなければ JWKS の要求に返すステータスで、Issuer の障害を作る。テストの開始前に設定する
	jwksStatus int
}

func newIssuerStub(t *testing.T) *issuerStub {
	t.Helper()
	stub := &issuerStub{}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(t, w, map[string]string{"issuer": stub.issuer(), "jwks_uri": stub.issuer() + "/.well-known/jwks"})
	})
	mux.HandleFunc("/.well-known/jwks", func(w http.ResponseWriter, _ *http.Request) {
		if stub.jwksStatus != 0 {
			w.WriteHeader(stub.jwksStatus)
			return
		}
		public := testKey(t).PublicKey
		writeJSON(t, w, map[string]any{"keys": []map[string]string{{
			"kty": "RSA",
			"kid": testKeyID,
			"n":   base64.RawURLEncoding.EncodeToString(public.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(public.E)).Bytes()),
		}}})
	})
	stub.server = httptest.NewTLSServer(mux)
	t.Cleanup(stub.server.Close)
	return stub
}

func (s *issuerStub) issuer() string { return s.server.URL }

func (s *issuerStub) verifier(t *testing.T) *Verifier {
	t.Helper()
	return NewVerifier(s.tokens(t))
}

// tokens は、stub を Issuer とする標準仕様に沿う検証を作る。
func (s *issuerStub) tokens(t *testing.T) *signedtoken.Verifier {
	t.Helper()
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(s.server.Certificate())
	tokens, err := signedtoken.NewVerifier(s.issuer(), testAudience, func() time.Time { return testNow }, slog.New(slog.DiscardHandler), signedtoken.WithRootCAs(rootCAs))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	return tokens
}

// claims は、validClaims の iss を stub に替え、overrides を重ねた Claim の組を返す。
func (s *issuerStub) claims(overrides map[string]any) map[string]any {
	claims := claimsWith(map[string]any{"iss": s.issuer()})
	maps.Copy(claims, overrides)
	return claims
}

// sign は payload に、key で RS256 の署名をした JWS Compact Serialization を返す。
func sign(t *testing.T, key *rsa.PrivateKey, payload []byte) string {
	t.Helper()
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"` + testKeyID + `"}`))
	signingInput := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15 returned error: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Errorf("Marshal returned error: %v", err)
		return
	}
	// 書き込みの失敗は、応答を受け取る Verifier の失敗としてテストに現れる
	_, _ = w.Write(b)
}
