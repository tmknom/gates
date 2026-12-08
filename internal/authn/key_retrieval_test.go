package authn

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // G505: 証明書の指紋の x5t の形を確かめるために SHA-1 を使う
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/go-jose/go-jose/v4"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
)

// documents は、Discovery と JWKS で同じ規則になることを文書ごとに確かめるための表である。
var documents = []struct {
	name    string
	respond func(*issuerStub, http.HandlerFunc)
	current func(*issuerStub) http.HandlerFunc
}{
	{"discovery", (*issuerStub).respondDiscovery, func(s *issuerStub) http.HandlerFunc { return *s.discovery.Load() }},
	{"jwks", (*issuerStub).respondJWKS, func(s *issuerStub) http.HandlerFunc { return *s.jwks.Load() }},
}

// retrievalFailures は、上限の間に前回と同じ種別を返すことを種別ごとに確かめるための表である。
var retrievalFailures = []struct {
	name   string
	status int
	want   failure.Kind
}{
	{"transient failure", 500, failure.KindTransientFailure},
	{"internal failure", 404, failure.KindInternalFailure},
}

const (
	discoveryPath = "/.well-known/openid-configuration"
	jwksPath      = "/.well-known/jwks"

	// responseMarker は、応答本文がエラー文言に漏れていないことを確かめる目印である。
	responseMarker = "response-body-marker"
)

// issuerStub は Discovery と JWKS を返す Issuer で、応答の差し替えと取得回数の記録ができる。
type issuerStub struct {
	server            *httptest.Server
	discoveryRequests atomic.Int32
	jwksRequests      atomic.Int32
	// otherRequests は、Discovery と JWKS のほかのパスへの要求の数で、要求には 404 を返す
	otherRequests  atomic.Int32
	newConnections atomic.Int32
	discovery      atomic.Pointer[http.HandlerFunc]
	jwks           atomic.Pointer[http.HandlerFunc]
	// certificate は、サーバーが接続ごとに示す証明書で、差し替えると以後の接続に効く
	certificate atomic.Pointer[tls.Certificate]
	// maxTLSVersion は、サーバーが以後の接続で話す TLS の最も新しいバージョンで、ゼロ値は crypto/tls の既定である
	maxTLSVersion atomic.Uint32
	// logs は verifier が作る Verifier のログの出力先である。slog の Handler が書き込みを直列にする
	logs bytes.Buffer
}

// movableClock は testNow から進められる時計で、取得の最中に stub の handler からも進めるため atomic に持つ。
type movableClock struct {
	elapsed atomic.Int64
}

type roundTripFunc func(*http.Request) (*http.Response, error)

// requestRecorder は、文書の要求のメソッドと TLS の接続の状態を記録してから、元の handler に渡す。
type requestRecorder struct {
	mu       sync.Mutex
	method   string
	tlsState *tls.ConnectionState
}

// certificateAuthority は、TLS のサーバー証明書を発行する認証局で、クライアントはこの認証局だけを信頼する。
type certificateAuthority struct {
	key         *rsa.PrivateKey
	certificate *x509.Certificate
}

// certificateIdentity は、サーバー証明書が表すサーバーの名前と IP アドレスである。
type certificateIdentity struct {
	dnsNames []string
	ips      []net.IP
}

// Issuer の発見（WebFinger など）を行わず、固定の Issuer の Discovery と JWKS だけを要求する。
//
//trace:checks GOJ-DISCOVERY-ISSUER OIDCD-ISSUER-DISCOVERY-OPTIONAL
func TestAuthenticate_RetrievesKeysFromIssuer(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))

	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
	if requests := stub.jwksRequests.Load(); requests != 1 {
		t.Errorf("JWKS requests = %d, want 1", requests)
	}
	if requests := stub.otherRequests.Load(); requests != 0 {
		t.Errorf("requests to other paths = %d, want 0", requests)
	}
}

func TestAuthenticate_OpensConnectionForEachRetrieval(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))

	if got := stub.newConnections.Load(); got != 2 {
		t.Errorf("new connections = %d, want 2", got)
	}
}

//trace:checks AC-QUALITY-001 AC-AUTHN-005
func TestAuthenticate_RetrievalFailure(t *testing.T) {
	closeConnection := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("Hijack returned error: %v", err)
			return
		}
		_ = conn.Close()
	}
	truncateBody := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, `{"issuer":`)
	}
	redirectToDocument := func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, r.URL.Path, http.StatusFound) //nolint:gosec // G710: テスト内の Issuer が自身の同じパスへ転送するだけで、外部へは転送しない
	}
	tests := []struct {
		name    string
		handler http.HandlerFunc
		want    failure.Kind
	}{
		{"connection closed returns transient failure", closeConnection, failure.KindTransientFailure},
		{"status 500 returns transient failure", respondStatus(500), failure.KindTransientFailure},
		{"status 403 returns transient failure", respondStatus(403), failure.KindTransientFailure},
		{"status 429 returns transient failure", respondStatus(429), failure.KindTransientFailure},
		{"body cut off returns transient failure", truncateBody, failure.KindTransientFailure},
		{"status 404 returns internal failure", respondStatus(404), failure.KindInternalFailure},
		{"redirect returns internal failure", redirectToDocument, failure.KindInternalFailure},
		{"non JSON body returns internal failure", respondBody("<html>" + responseMarker), failure.KindInternalFailure},
	}
	for _, document := range documents {
		for _, tt := range tests {
			t.Run(document.name+" "+tt.name, func(t *testing.T) {
				stub := newIssuerStub(t, testKey(t), testKeyID)
				document.respond(stub, tt.handler)
				token := stub.token(t, testKey(t), testKeyID)

				got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

				assertRejected(t, got, err, tt.want, token)
			})
		}
	}
}

func TestAuthenticate_UnacceptableDiscovery(t *testing.T) {
	tests := []struct {
		name string
		body func(stub *issuerStub) string
	}{
		{"different issuer", func(stub *issuerStub) string {
			return discoveryBodyOf("https://other.example/"+responseMarker, stub.issuer()+jwksPath)
		}},
		{"jwks_uri over http", func(stub *issuerStub) string {
			return discoveryBodyOf(stub.issuer(), strings.Replace(stub.issuer(), "https://", "http://", 1)+"/"+responseMarker)
		}},
		{"jwks_uri on another host", func(stub *issuerStub) string {
			return discoveryBodyOf(stub.issuer(), "https://other.example/"+responseMarker)
		}},
		{"jwks_uri on another port", func(stub *issuerStub) string {
			// Issuer の末尾はポートのため、数字を足すとホストが同じままポートの値だけが変わる
			return discoveryBodyOf(stub.issuer(), stub.issuer()+"0/"+responseMarker)
		}},
		{"jwks_uri unparsable", func(stub *issuerStub) string {
			return discoveryBodyOf(stub.issuer(), "https://["+responseMarker)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns internal failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondDiscovery(respondBody(tt.body(stub)))
			token := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindInternalFailure, token)
			if requests := stub.jwksRequests.Load(); requests != 0 {
				t.Errorf("JWKS requests = %d, want 0", requests)
			}
		})
	}
}

// 集合として解釈できない JWKS は使用可能な鍵が含まれていても、使用可能な鍵のない JWKS も、集合全体を拒否する。
//
//trace:checks AC-AUTHN-005
func TestAuthenticate_UnacceptableJWKS(t *testing.T) {
	usable := jwkWith(t, testKey(t), testKeyID, nil)
	tests := []struct {
		name string
		body string
	}{
		{"keys not an array", `{"keys":{"` + responseMarker + `":` + usable + `}}`},
		{"duplicate keys at the root", `{"keys":[` + usable + `],"keys":[` + usable + `]}`},
		{"duplicate unknown name at the root", `{"keys":[` + usable + `],"unknown":1,"unknown":2}`},
		{"invalid UTF-8 in a key", jwksOf(usable, "{\"kty\":\"RSA\",\"kid\":\"\xff\"}")},
		{"only an excluded key", jwksOf(`{"kty":"EC","kid":"` + testKeyID + `","crv":"P-256"}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns internal failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondJWKS(respondBody(tt.body))
			token := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindInternalFailure, token)
		})
	}
}

// 秘密鍵か対称鍵の値を含む JWK は、使用可能な鍵の後にあっても集合全体を拒否させ、ほかの JWK も除外として記録しない。
func TestAuthenticate_JWKSWithSecretKeyMaterial(t *testing.T) {
	tests := []struct {
		name   string
		secret string
	}{
		{"RSA private key", strings.TrimSuffix(strings.TrimPrefix(jwksBodyOf(t, jose.JSONWebKey{Key: generateKey(t), KeyID: "secret"}), `{"keys":[`), `]}`)},
		{"RSA public key with a prime", jwkWith(t, generateKey(t), "secret", map[string]any{"p": "AQ"})},
		{"RSA key with other primes", jwkWith(t, generateKey(t), "secret", map[string]any{"oth": []any{map[string]any{"r": responseMarker, "d": "AQ", "t": "AQ"}}})},
		{"symmetric key", `{"kty":"oct","kid":"secret","k":"` + responseMarker + `"}`},
		{"EC private key", `{"kty":"EC","kid":"secret","crv":"P-256","d":"` + responseMarker + `"}`},
		{"RSA key with a symmetric key value", jwkWith(t, generateKey(t), "secret", map[string]any{"k": responseMarker})},
		{"AKP private key", `{"kty":"AKP","kid":"secret","alg":"ML-DSA-44","pub":"AQ","priv":"` + responseMarker + `"}`},
		{"RSA key with an AKP private key value", jwkWith(t, generateKey(t), "secret", map[string]any{"priv": responseMarker})},
		// 名前の重複で JWK として読めなくても、秘密鍵の値があれば除外ではなく集合全体を拒否する
		{"private key with a duplicate member name", `{"kid":"secret",` + jwkWith(t, generateKey(t), "secret", map[string]any{"d": responseMarker})[1:]},
		// 重複した kty のどれかが oct なら、並び順によらず集合全体を拒否する
		{"oct before a duplicate kty without a key value", `{"kty":"oct","kty":"RSA","kid":"secret"}`},
		{"oct after a duplicate kty without a key value", `{"kty":"RSA","kty":"oct","kid":"secret"}`},
	}
	// 秘密鍵の値の前に除外される JWK を置き、鍵ごとの判定より先に集合全体を確かめることを確かめる
	excluded := `{"kty":"EC","kid":"excluded","crv":"P-256"}`
	for _, tt := range tests {
		t.Run(tt.name+" returns internal failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondJWKS(respondBody(jwksOf(excluded, jwkWith(t, testKey(t), testKeyID, nil), tt.secret)))
			token := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindInternalFailure, token)
			if records := excludedRecords(t, &stub.logs); len(records) != 0 {
				t.Errorf("excluded records = %v, want none", records)
			}
			if strings.Contains(stub.logs.String(), responseMarker) {
				t.Errorf("logs %q contain the secret value", stub.logs.String())
			}
		})
	}
}

// 除外される JWK のうち鍵の値を使うものは、2047 bit の法を除き key の公開鍵から作り、keyID は除外の記録に残る kid である。
//
//trace:checks AC-AUTHN-005
func TestAuthenticate_ExcludedJWK(t *testing.T) {
	const keyID = "excluded"
	key := generateKey(t)
	shortKey, err := rsa.GenerateKey(rand.Reader, 2047) //nolint:gosec // G403: 使用可能な鍵の下限のすぐ下で JWK を除外することを確かめるため、短い鍵を意図して作る
	if err != nil {
		t.Fatalf("GenerateKey returned error: %v", err)
	}
	issuer := generateKey(t)
	issuerCert := selfSignedCertificate(t, issuer, x509.KeyUsageCertSign)
	unrelatedCert := selfSignedCertificate(t, generateKey(t), x509.KeyUsageCertSign)
	leafCert := selfSignedCertificate(t, key, x509.KeyUsageDigitalSignature)
	leafSHA1, leafSHA256 := sha1.Sum(leafCert.Raw), sha256.Sum256(leafCert.Raw) //nolint:gosec // G401: x5t は証明書の SHA-1 の指紋と定められている
	jwk := func(members map[string]any) string { return jwkWith(t, key, keyID, members) }
	tests := []struct {
		name  string
		jwk   string
		keyID string
	}{
		{"key not an object", `"` + responseMarker + `"`, ""},
		{"duplicate member name", `{"kid":"` + keyID + `",` + jwk(nil)[1:], ""},
		{"non RSA key", `{"kty":"EC","kid":"` + keyID + `","crv":"P-256"}`, keyID},
		{"kty that is not a string", jwk(map[string]any{"kty": 1}), keyID},
		{"no kid", jwkWith(t, key, "", nil), ""},
		{"modulus that is not Base64urlUInt", jwk(map[string]any{"n": "!" + responseMarker}), keyID},
		{"modulus with a leading zero octet", jwk(map[string]any{"n": base64.RawURLEncoding.EncodeToString(append([]byte{0}, key.N.Bytes()...))}), keyID},
		{"exponent with a leading zero octet", jwk(map[string]any{"e": "AAEAAQ"}), keyID},
		{"modulus of 2047 bits", jwkWith(t, shortKey, keyID, nil), keyID},
		{"even modulus", jwk(map[string]any{"n": base64.RawURLEncoding.EncodeToString(new(big.Int).Lsh(key.N, 1).Bytes())}), keyID},
		{"exponent 1", jwk(map[string]any{"e": "AQ"}), keyID},
		{"even exponent", jwk(map[string]any{"e": "AQAA"}), keyID},
		// 2^31 + 1 は奇数のため、上限だけが除外できる
		{"exponent above 2^31 - 1", jwk(map[string]any{"e": "gAAAAQ"}), keyID},
		{"use for encryption", jwk(map[string]any{"use": "enc"}), keyID},
		{"empty use", jwk(map[string]any{"use": ""}), keyID},
		{"empty alg", jwk(map[string]any{"alg": ""}), keyID},
		{"key_ops without verify", jwk(map[string]any{"key_ops": []string{"sign"}}), keyID},
		{"empty key_ops", jwk(map[string]any{"key_ops": []string{}}), keyID},
		{"key_ops that is null", jwk(map[string]any{"key_ops": nil}), keyID},
		{"key_ops with a non string element", jwk(map[string]any{"key_ops": []any{1}}), keyID},
		{"key_ops with a duplicate", jwk(map[string]any{"key_ops": []string{"verify", "verify"}}), keyID},
		{"alg other than RS256", jwk(map[string]any{"alg": "RS384"}), keyID},
		{"use and key_ops that disagree", jwk(map[string]any{"use": "sig", "key_ops": []string{"verify", "encrypt"}}), keyID},
		{"empty x5c", jwk(map[string]any{"x5c": []string{}}), keyID},
		{"x5c that is not a certificate", jwk(map[string]any{"x5c": []string{base64.StdEncoding.EncodeToString([]byte(responseMarker))}}), keyID},
		{"x5c of another key", jwk(map[string]any{"x5c": x5cOf(issuerCert)}), keyID},
		{"x5c whose key usage excludes digital signatures", jwk(map[string]any{"x5c": x5cOf(selfSignedCertificate(t, key, x509.KeyUsageKeyEncipherment))}), keyID},
		{"x5c whose second certificate is not the issuer", jwk(map[string]any{"x5c": x5cOf(issuedCertificate(t, key, issuerCert, issuer), unrelatedCert)}), keyID},
		// Key Usage の拡張があってビットが一つもなければ、digitalSignature を許していない
		{"x5c whose key usage extension has no bits", jwk(map[string]any{"x5c": x5cOf(certificateWithEmptyKeyUsage(t, key))}), keyID},
		{"empty x5t", jwk(map[string]any{"x5t": ""}), keyID},
		{"empty x5t#S256", jwk(map[string]any{"x5t#S256": ""}), keyID},
		// SHA-1 と SHA-256 の指紋を 16 進数字で書いた値は、20 と 32 オクテットの Base64url ではない
		{"x5t of a hexadecimal thumbprint", jwk(map[string]any{"x5c": x5cOf(leafCert), "x5t": hexThumbprint(leafSHA1[:])}), keyID},
		{"x5t#S256 of a hexadecimal thumbprint", jwk(map[string]any{"x5c": x5cOf(leafCert), "x5t#S256": hexThumbprint(leafSHA256[:])}), keyID},
		// IPvFuture のホストを持つ値は RFC 3986 の URI だが、検証ライブラリは URL として解析できない
		{"x5u that does not parse as a URL", jwk(map[string]any{"x5u": "https://[v1.fe]/cert"}), keyID},
	}
	for _, tt := range tests {
		t.Run(tt.name+" next to a usable key is excluded and recorded", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondJWKS(respondBody(jwksOf(tt.jwk, jwkWith(t, testKey(t), testKeyID, nil))))
			verifier := stub.verifier(t)

			assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))
			// 除外した JWK の kid は保持しないため、その kid の JWT は鍵の値によらず拒否される
			token := stub.token(t, key, keyID)
			got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)

			records := excludedRecords(t, &stub.logs)
			if len(records) == 0 {
				t.Fatalf("logs %q have no excluded record", stub.logs.String())
			}
			record := records[0]
			if record["level"] != "WARN" || record["index"] != float64(0) || record["kid"] != tt.keyID || record["reason"] == "" {
				t.Errorf("excluded record = %v, want WARN with index 0, kid %q, and a reason", record, tt.keyID)
			}
			modulus := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
			for _, value := range []string{responseMarker, "go-jose", modulus} {
				if strings.Contains(stub.logs.String(), value) {
					t.Errorf("logs %q contain %q", stub.logs.String(), value)
				}
			}
		})
	}
}

func TestAuthenticate_UsableJWK(t *testing.T) {
	issuer := generateKey(t)
	issuerCert := selfSignedCertificate(t, issuer, x509.KeyUsageCertSign)
	leafCert := selfSignedCertificate(t, testKey(t), x509.KeyUsageDigitalSignature)
	leafSHA1, leafSHA256 := sha1.Sum(leafCert.Raw), sha256.Sum256(leafCert.Raw) //nolint:gosec // G401: x5t は証明書の SHA-1 の指紋と定められている
	tests := []struct {
		name    string
		members map[string]any
	}{
		{"no use, key_ops, or alg", nil},
		{"key_ops with verify and an operation outside signatures but no use", map[string]any{"key_ops": []string{"verify", "encrypt"}}},
		{"use and key_ops limited to signature operations", map[string]any{"use": "sig", "key_ops": []string{"sign", "verify"}}},
		{"x5c of a self-signed certificate without key usage", map[string]any{"x5c": x5cOf(selfSignedCertificate(t, testKey(t), 0))}},
		{"x5c of a certificate for digital signatures", map[string]any{"x5c": x5cOf(selfSignedCertificate(t, testKey(t), x509.KeyUsageDigitalSignature))}},
		{"x5c with its issuer", map[string]any{"x5c": x5cOf(issuedCertificate(t, testKey(t), issuerCert, issuer), issuerCert)}},
		{"x5u that parses as a URL", map[string]any{"x5u": "https://example.com/cert"}},
		// スキームのない相対参照は URI ではないが、GATES は x5u の値を使わない
		{"x5u that is a relative reference", map[string]any{"x5u": "cert"}},
		{"x5c with its x5t and x5t#S256", map[string]any{
			"x5c":      x5cOf(leafCert),
			"x5t":      base64.RawURLEncoding.EncodeToString(leafSHA1[:]),
			"x5t#S256": base64.RawURLEncoding.EncodeToString(leafSHA256[:]),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns Caller", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondJWKS(respondBody(jwksOf(jwkWith(t, testKey(t), testKeyID, tt.members))))

			assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
		})
	}
}

// 指数の境界の鍵を JWT の署名に使う鍵として作らずに、保持されたことを確かめる。
// 保持された鍵で署名が一致しなければ認証失敗になり、除外されれば使用可能な鍵がなく内部障害になる。
func TestAuthenticate_ExponentAtBoundaryIsKept(t *testing.T) {
	tests := []struct {
		name     string
		exponent string
	}{
		{"exponent 3", "Aw"},
		{"exponent 2^31 - 1", "f____w"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			stub.respondJWKS(respondBody(jwksOf(jwkWith(t, testKey(t), testKeyID, map[string]any{"e": tt.exponent}))))
			token := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
		})
	}
}

func TestAuthenticate_SameKeyID(t *testing.T) {
	t.Run("two usable keys under another key ID return Caller", func(t *testing.T) {
		stub := newIssuerStub(t, testKey(t), testKeyID)
		stub.respondJWKS(respondBody(jwksOf(
			jwkWith(t, generateKey(t), "shared", nil),
			jwkWith(t, generateKey(t), "shared", nil),
			jwkWith(t, testKey(t), testKeyID, nil),
		)))

		assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
	})
	t.Run("two usable keys are rejected, retrieved again, and the key left after rotation returns Caller", func(t *testing.T) {
		stub := newIssuerStub(t, testKey(t), testKeyID)
		clock := &movableClock{}
		verifier := stub.verifierWithClock(t, clock.now)
		// 先頭の鍵で署名する。一意性を判定しなければ go-jose が先頭の鍵を選んで受理する
		stub.respondJWKS(respondBody(jwksOf(jwkWith(t, testKey(t), testKeyID, nil), jwkWith(t, generateKey(t), testKeyID, nil))))
		token := stub.token(t, testKey(t), testKeyID)
		got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
		assertRejected(t, got, err, failure.KindAuthenticationFailure, token)

		stub.respondJWKS(respondBody(jwksOf(jwkWith(t, testKey(t), testKeyID, nil))))
		clock.advance(keyRetrievalInterval)
		assertAuthenticated(t, verifier, token)
		if requests := stub.jwksRequests.Load(); requests != 2 {
			t.Errorf("JWKS requests = %d, want 2", requests)
		}
	})
	t.Run("an excluded JWK before a usable key returns Caller", func(t *testing.T) {
		stub := newIssuerStub(t, testKey(t), testKeyID)
		excluded := jwkWith(t, generateKey(t), testKeyID, map[string]any{"use": "enc"})
		stub.respondJWKS(respondBody(jwksOf(excluded, jwkWith(t, testKey(t), testKeyID, nil))))

		assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
	})
}

//trace:checks AC-AUTHN-005 GOJ-HEADER-JSON RFC7515-HEADER-NAME-DUPLICATE RFC7515-HEADER-NAME-UNIQUE RFC7515-JSON-STRICT RFC7515-JSON-TRAILING-INVALID RFC7519-VALIDATE-HEADER-JSON RFC8725-UTF8-APPLICATION RFC8725-UTF8-IMPLEMENTATION
func TestAuthenticate_UnacceptableHeaderIsRejectedWithoutRetrieval(t *testing.T) {
	const base = `"alg":"RS256","kid":"` + testKeyID + `"`
	tests := []struct {
		name   string
		header string
	}{
		{"crit with an unsupported extension", `{` + base + `,"crit":["exp"],"exp":1}`},
		{"empty crit", `{` + base + `,"crit":[]}`},
		{"crit with a registered name", `{` + base + `,"crit":["alg"]}`},
		{"crit naming b64", `{` + base + `,"crit":["b64"],"b64":true}`},
		{"crit that is null", `{` + base + `,"crit":null}`},
		{"b64 false", `{` + base + `,"b64":false}`},
		{"b64 true", `{` + base + `,"b64":true}`},
		{"b64 that is not a boolean", `{` + base + `,"b64":"false"}`},
		{"duplicate name", `{` + base + `,"kid":"` + testKeyID + `"}`},
		{"duplicate name after unescaping", `{` + base + `,` + escapedName("kid") + `:"` + testKeyID + `"}`},
		{"invalid UTF-8", `{` + base + `,"unknown":"` + "\xff" + `"}`},
		{"UTF-16 with a byte order mark", utf16WithByteOrderMark(`{` + base + `}`)},
		{"UTF-32", utf32LittleEndian(`{` + base + `}`)},
		{"trailing comma", `{` + base + `,}`},
		{"text after the object", `{` + base + `}x`},
		{"second object after the object", `{` + base + `}{}`},
		{"array", `[{` + base + `}]`},
		{"null", `null`},
		{"alg none", `{"alg":"none","kid":"` + testKeyID + `"}`},
		{"no kid", `{"alg":"RS256"}`},
		{"empty kid", `{"alg":"RS256","kid":""}`},
		// 検証ライブラリが値を読む Header Parameter は、読めない値なら拒否する（GOJ-HEADER-KEY-REFERENCE、GOJ-HEADER-UNKNOWN）
		{"jwk that is not a JWK", `{` + base + `,"jwk":"key"}`},
		{"x5c that is not an array", `{` + base + `,"x5c":"MIIC"}`},
		{"nonce that is not a string", `{` + base + `,"nonce":1}`},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			token := stub.tokenWithHeader(t, testKey(t), tt.header)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
			if requests := stub.documentRequests(); requests != 0 {
				t.Errorf("retrieved documents %d times, want 0", requests)
			}
		})
	}
}

// cty の拒否は値によらないため、Nested JWT を示す値で確かめる。メディアタイプの値は大文字と小文字を区別せず、
// application/ を省いた形も同じメディアタイプを表すため、Nested JWT を示す値の書き方ごとに確かめる。
//
//trace:checks AC-AUTHN-005 GOJ-HEADER-CTY RFC7519-IMPL-NESTED-OPTIONAL RFC7519-VALIDATE-NESTED
func TestAuthenticate_NestedJWTIsRejectedWithoutRetrieval(t *testing.T) {
	for _, cty := range []string{"JWT", "jwt", "application/JWT"} {
		t.Run(cty+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			token := stub.tokenWithHeader(t, testKey(t), `{"alg":"RS256","kid":"`+testKeyID+`","cty":"`+cty+`"}`)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
			if requests := stub.documentRequests(); requests != 0 {
				t.Errorf("retrieved documents %d times, want 0", requests)
			}
		})
	}
}

// x5t は、GitHub OIDC JWT の研究文書が記録した実測の値
//
//trace:checks GOJ-SERIALIZATION-COMPACT GOJ-HEADER-JSON GH-OIDC-HEADER-OBSERVED
func TestAuthenticate_ObservedHeaderIsAccepted(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	token := stub.tokenWithHeader(t, testKey(t), `{"alg":"RS256","kid":"`+testKeyID+`","typ":"JWT","x5t":"ykNaY4qM_ta4k2TgZOCEYLkcYlA"}`)

	assertAuthenticated(t, stub.verifier(t), token)
}

//trace:checks GOJ-HEADER-UNKNOWN RFC7519-VALIDATE-HEADER-PARAMETERS
func TestAuthenticate_UnknownHeaderIsIgnored(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	token := stub.tokenWithHeader(t, testKey(t), `{"alg":"RS256","kid":"`+testKeyID+`","unknown":{"nested":1}}`)

	assertAuthenticated(t, stub.verifier(t), token)
}

func TestAuthenticate_StringNonceIsAccepted(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	token := stub.tokenWithHeader(t, testKey(t), `{"alg":"RS256","kid":"`+testKeyID+`","nonce":"n"}`)

	assertAuthenticated(t, stub.verifier(t), token)
}

func TestAuthenticate_KeyHeadersDoNotChangeRetrievalOrVerificationKey(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	var requested []string
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requested = append(requested, req.URL.String())
		return stub.server.Client().Transport.RoundTrip(req)
	})
	verifier, err := NewVerifier(stub.issuer(), testAudience, testClock, discardLog, WithTransport(transport))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}

	assertAuthenticated(t, verifier, stub.tokenWithHeader(t, testKey(t), attackerKeyHeader(t, generateKey(t))))

	if want := []string{stub.issuer() + discoveryPath, stub.issuer() + jwksPath}; !slices.Equal(requested, want) {
		t.Errorf("requested = %v, want %v", requested, want)
	}
}

func TestAuthenticate_SignatureByKeyInHeaderReturnsAuthenticationFailure(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	attacker := generateKey(t)
	token := stub.tokenWithHeader(t, attacker, attackerKeyHeader(t, attacker))

	got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
}

func TestAuthenticate_ResponseSizeLimit(t *testing.T) {
	validBodies := []struct {
		name    string
		body    func(stub *issuerStub) string
		respond func(*issuerStub, http.HandlerFunc)
	}{
		{"discovery", (*issuerStub).discoveryBody, (*issuerStub).respondDiscovery},
		{"jwks", func(*issuerStub) string { return jwksBody(t, testKey(t), testKeyID) }, (*issuerStub).respondJWKS},
	}
	for _, document := range validBodies {
		t.Run(document.name+" at the limit returns Caller", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			document.respond(stub, respondBody(padded(document.body(stub), keyRetrievalSizeLimit)))

			assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
		})
		t.Run(document.name+" over the limit returns internal failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			document.respond(stub, respondBody(padded(document.body(stub), keyRetrievalSizeLimit+1)))
			token := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindInternalFailure, token)
			// 拒否の理由の条件は定数の文字列のため、上限の値を写している。上限を変えて文言が古いまま残れば失敗させる
			if want := fmt.Sprintf("response exceeds %d bytes", keyRetrievalSizeLimit); !strings.HasSuffix(err.Error(), want) {
				t.Errorf("Authenticate error = %q, want suffix %q", err.Error(), want)
			}
		})
	}
}

//trace:checks AC-QUALITY-001
func TestAuthenticate_DeadlineExceededReturnsTransientFailure(t *testing.T) {
	waitForDisconnect := func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }
	authenticateWithDeadline := func(t *testing.T, verifier *Verifier, token string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
		defer cancel()

		got, _, err := verifier.Authenticate(ctx, unverifiedOIDCJWT(t, token))

		assertRejected(t, got, err, failure.KindTransientFailure, token)
	}
	t.Run("discovery deadline exceeded returns transient failure", func(t *testing.T) {
		stub := newIssuerStub(t, testKey(t), testKeyID)
		stub.respondDiscovery(waitForDisconnect)

		authenticateWithDeadline(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
	})
	// 先に Discovery を保持し、期限が JWKS の取得の間に切れるようにする
	t.Run("jwks deadline exceeded returns transient failure", func(t *testing.T) {
		stub := newIssuerStub(t, testKey(t), testKeyID)
		clock := &movableClock{}
		verifier := stub.verifierWithClock(t, clock.now)
		assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))
		stub.respondJWKS(waitForDisconnect)
		clock.advance(keyRetrievalInterval)

		authenticateWithDeadline(t, verifier, stub.token(t, generateKey(t), "unknown"))
	})
}

// deadlineRecorder は、各取得の要求に付いた期限とそこまでの時間を記録し、実際の通信は stub に任せる。
type deadlineRecorder struct {
	transport http.RoundTripper
	deadlines []time.Time
	remaining []time.Duration
}

func (d *deadlineRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	deadline, ok := req.Context().Deadline()
	if !ok {
		return nil, errors.New("request has no deadline")
	}
	d.deadlines = append(d.deadlines, deadline)
	d.remaining = append(d.remaining, time.Until(deadline))
	return d.transport.RoundTrip(req)
}

func TestAuthenticate_EachRetrievalHasItsOwnTimeout(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	recorder := &deadlineRecorder{transport: stub.server.Client().Transport}
	verifier, err := NewVerifier(stub.issuer(), testAudience, testClock, discardLog, WithTransport(recorder))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}

	assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))

	if len(recorder.remaining) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorder.remaining))
	}
	for i, remaining := range recorder.remaining {
		// 実行の遅れで短くなる分を見込む
		if remaining > keyRetrievalTimeout || remaining < keyRetrievalTimeout/2 {
			t.Errorf("request %d remaining = %v, want about %v", i, remaining, keyRetrievalTimeout)
		}
	}
	// 1 つの期限を共有すると同じ時刻になる
	if !recorder.deadlines[1].After(recorder.deadlines[0]) {
		t.Errorf("deadlines = %v, want the second later than the first", recorder.deadlines)
	}
}

func TestAuthenticate_CommunicationFailureKeepsResponseValuesOutOfError(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	stub.respondDiscovery(respondBody(discoveryBodyOf(stub.issuer(), stub.issuer()+"/"+responseMarker)))
	transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == discoveryPath {
			return stub.server.Client().Transport.RoundTrip(req)
		}
		return nil, errors.New("malformed HTTP response " + responseMarker)
	})
	verifier, err := NewVerifier(stub.issuer(), testAudience, testClock, discardLog, WithTransport(transport))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	token := stub.token(t, testKey(t), testKeyID)

	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindTransientFailure, token)
}

func TestAuthenticate_RequestsDocumentsWithoutCache(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	recordHeader := func(next http.HandlerFunc, got *atomic.Value) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			got.Store(r.Header.Get("Cache-Control"))
			next(w, r)
		}
	}
	var discoveryHeader, jwksHeader atomic.Value
	stub.respondDiscovery(recordHeader(*stub.discovery.Load(), &discoveryHeader))
	stub.respondJWKS(recordHeader(*stub.jwks.Load(), &jwksHeader))

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))

	if got := discoveryHeader.Load(); got != "no-cache" {
		t.Errorf("discovery Cache-Control = %v, want no-cache", got)
	}
	if got := jwksHeader.Load(); got != "no-cache" {
		t.Errorf("JWKS Cache-Control = %v, want no-cache", got)
	}
}

//trace:checks GOJ-DISCOVERY-ISSUER OIDCD-CONFIG-GET OIDCD-TLS-SUPPORT OIDCD-TLS-CONFIDENTIALITY RFC7515-TLS-CONFIDENTIALITY GH-OIDC-DISCOVERY-TLS
func TestAuthenticate_RequestsDiscoveryWithGetOverTLS(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	var recorder requestRecorder
	stub.respondDiscovery(recorder.wrap(*stub.discovery.Load()))

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))

	recorder.assertSecureGet(t, "discovery")
}

//trace:checks GOJ-DISCOVERY-JWKS-URI OIDCD-TLS-SUPPORT OIDCD-TLS-CONFIDENTIALITY RFC7515-TLS-CONFIDENTIALITY GH-OIDC-DISCOVERY-TLS
func TestAuthenticate_RequestsJWKSOverTLS(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	var recorder requestRecorder
	stub.respondJWKS(recorder.wrap(*stub.jwks.Load()))

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))

	recorder.assertSecureGet(t, "jwks")
}

// JWS Compact Serialization の JOSE Header はすべて署名の対象のため、署名した後で kid を JWKS のほかの鍵に書き換えた JWT は、
// その鍵で署名が一致せず拒否される。鍵の選択に使う kid が、完全性の保護に頼らずに済む例外に依存しないことを確かめる。
//
//trace:checks GOJ-SERIALIZATION-COMPACT RFC7515-KEY-HEADER-PROTECT
func TestAuthenticate_KeyIDRewrittenAfterSigningIsRejected(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	stub.respondJWKS(respondBody(jwksOf(jwkWith(t, testKey(t), testKeyID, nil), jwkWith(t, generateKey(t), "other-key", nil))))
	signed := strings.Split(stub.token(t, testKey(t), testKeyID), ".")
	token := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"RS256","kid":"other-key"}`)) + "." + signed[1] + "." + signed[2]

	got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
}

// TLS 1.3 を話さないサーバーからは、Discovery を読まない。
//
//trace:checks GOJ-DISCOVERY-ISSUER
func TestAuthenticate_DiscoveryWithoutTLS13IsNotRead(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	stub.maxTLSVersion.Store(tls.VersionTLS12)
	token := stub.token(t, testKey(t), testKeyID)

	got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindTransientFailure, token)
	if requests := stub.discoveryRequests.Load(); requests != 0 {
		t.Errorf("discovery requests = %d, want 0", requests)
	}
}

// JSON のエスケープを解いた issuer が固定の Issuer と一致すれば、Discovery を使う。
//
//trace:checks GOJ-DISCOVERY-ISSUER OIDCD-STRING-UNESCAPE
func TestAuthenticate_EscapedDiscoveryIssuerIsAccepted(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	escaped := `https:\/\/` + strings.TrimPrefix(stub.issuer(), "https://")
	stub.respondDiscovery(respondBody(`{"issuer":"` + escaped + `","jwks_uri":"` + stub.issuer() + jwksPath + `"}`))

	assertAuthenticated(t, stub.verifier(t), stub.token(t, testKey(t), testKeyID))
}

// Issuer と同じホストとポートの JWKS でも、サーバー証明書を検証し、信頼しない証明書なら JWKS を読まない。
// Discovery の取得の後で証明書を差し替える。取得ごとに接続を張るため、JWKS の取得は新しい証明書で TLS を始める。
//
//trace:checks GOJ-DISCOVERY-JWKS-URI OIDCD-TLS-CERTIFICATE RFC7515-TLS-SERVER-IDENTITY
func TestAuthenticate_JWKSWithUntrustedCertificateIsNotRead(t *testing.T) {
	// httptest のサーバーはどれも同じ証明書を使うため、信頼しない証明書は別に作る
	untrustedKey := generateKey(t)
	untrusted := tls.Certificate{
		Certificate: [][]byte{selfSignedCertificate(t, untrustedKey, x509.KeyUsageDigitalSignature).Raw},
		PrivateKey:  untrustedKey,
	}
	stub := newIssuerStub(t, testKey(t), testKeyID)
	discovery := *stub.discovery.Load()
	stub.respondDiscovery(func(w http.ResponseWriter, r *http.Request) {
		discovery(w, r)
		stub.certificate.Store(&untrusted)
	})
	token := stub.token(t, testKey(t), testKeyID)

	got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindTransientFailure, token)
	if requests := stub.jwksRequests.Load(); requests != 0 {
		t.Errorf("JWKS requests = %d, want 0", requests)
	}
}

//trace:checks GOJ-DISCOVERY-ISSUER OIDCD-TLS-CERTIFICATE OIDCD-CONFIG-TLS-CHECK RFC7515-TLS-SERVER-IDENTITY
func TestAuthenticate_DefaultClientRejectsUntrustedCertificate(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	verifier, err := NewVerifier(stub.issuer(), testAudience, testClock, discardLog)
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	token := stub.token(t, testKey(t), testKeyID)

	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindTransientFailure, token)
	if requests := stub.discoveryRequests.Load(); requests != 0 {
		t.Errorf("discovery requests = %d, want 0", requests)
	}
}

// クライアントが信頼する証明書でも、Issuer のホストの証明書でなければ Discovery を読まない。
// 同じ発行者の、Issuer のホストの証明書なら読めることを並べて確かめ、拒否の理由がホスト名の不一致だけであることを示す。
//
//trace:checks GOJ-DISCOVERY-ISSUER OIDCD-TLS-CERTIFICATE OIDCD-CONFIG-TLS-CHECK RFC7515-TLS-SERVER-IDENTITY
func TestAuthenticate_DiscoveryWithCertificateForAnotherHostIsNotRead(t *testing.T) {
	authority := newCertificateAuthority(t)
	tests := []struct {
		name     string
		identity certificateIdentity
		accepted bool
	}{
		{"certificate for the issuer host is read", certificateIdentity{ips: []net.IP{net.IPv4(127, 0, 0, 1)}}, true},
		{"certificate for another host is not read", certificateIdentity{dnsNames: []string{"other.example"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			certificate := authority.issue(t, tt.identity)
			stub.certificate.Store(&certificate)
			verifier := authority.verifier(t, stub)
			token := stub.token(t, testKey(t), testKeyID)

			if tt.accepted {
				assertAuthenticated(t, verifier, token)
				return
			}
			got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
			assertRejected(t, got, err, failure.KindTransientFailure, token)
			if requests := stub.discoveryRequests.Load(); requests != 0 {
				t.Errorf("discovery requests = %d, want 0", requests)
			}
		})
	}
}

// Discovery の取得の後で、クライアントが信頼するが Issuer のホストのものでない証明書に差し替え、JWKS を読まないことを確かめる。
//
//trace:checks GOJ-DISCOVERY-JWKS-URI OIDCD-TLS-CERTIFICATE RFC7515-TLS-SERVER-IDENTITY
func TestAuthenticate_JWKSWithCertificateForAnotherHostIsNotRead(t *testing.T) {
	authority := newCertificateAuthority(t)
	issuerHost := authority.issue(t, certificateIdentity{ips: []net.IP{net.IPv4(127, 0, 0, 1)}})
	anotherHost := authority.issue(t, certificateIdentity{dnsNames: []string{"other.example"}})
	stub := newIssuerStub(t, testKey(t), testKeyID)
	stub.certificate.Store(&issuerHost)
	discovery := *stub.discovery.Load()
	stub.respondDiscovery(func(w http.ResponseWriter, r *http.Request) {
		discovery(w, r)
		stub.certificate.Store(&anotherHost)
	})
	token := stub.token(t, testKey(t), testKeyID)

	got, _, err := authority.verifier(t, stub).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindTransientFailure, token)
	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
	if requests := stub.jwksRequests.Load(); requests != 0 {
		t.Errorf("JWKS requests = %d, want 0", requests)
	}
}

func TestAuthenticate_JWKSFailureKeepsDiscovery(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	clock := &movableClock{}
	verifier := stub.verifierWithClock(t, clock.now)
	token := stub.token(t, testKey(t), testKeyID)
	valid := *stub.jwks.Load()
	stub.respondJWKS(respondStatus(500))

	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
	assertRejected(t, got, err, failure.KindTransientFailure, token)

	stub.respondJWKS(valid)
	clock.advance(keyRetrievalInterval)
	assertAuthenticated(t, verifier, token)
	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
}

func TestAuthenticate_ReusesRetrievedDiscoveryAndKeys(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	verifier := stub.verifier(t)
	token := stub.token(t, testKey(t), testKeyID)

	assertAuthenticated(t, verifier, token)
	assertAuthenticated(t, verifier, token)

	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
	if requests := stub.jwksRequests.Load(); requests != 1 {
		t.Errorf("JWKS requests = %d, want 1", requests)
	}
}

func TestAuthenticate_KeyRotationRetrievesJWKSAgain(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	clock := &movableClock{}
	verifier := stub.verifierWithClock(t, clock.now)
	assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))

	rotated := generateKey(t)
	stub.respondJWKS(respondBody(jwksBody(t, rotated, "rotated")))
	clock.advance(keyRetrievalInterval)
	assertAuthenticated(t, verifier, stub.token(t, rotated, "rotated"))

	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
}

func TestAuthenticate_RetrievalIntervalAfterSuccess(t *testing.T) {
	tests := []struct {
		name     string
		elapsed  time.Duration
		wantJWKS int32
	}{
		{"59 seconds rejects without retrieval", 59 * time.Second, 1},
		{"one minute retrieves again", time.Minute, 2},
		{"clock moved back retrieves again", -time.Second, 2},
	}
	tokens := []struct {
		name  string
		keyID string
	}{
		{"unknown key ID", "unknown"},
		{"known key ID with a mismatched signature", testKeyID},
	}
	for _, tt := range tests {
		for _, tokenCase := range tokens {
			t.Run(tokenCase.name+" after "+tt.name, func(t *testing.T) {
				stub := newIssuerStub(t, testKey(t), testKeyID)
				clock := &movableClock{}
				verifier := stub.verifierWithClock(t, clock.now)
				assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))
				token := stub.token(t, generateKey(t), tokenCase.keyID)

				clock.advance(tt.elapsed)
				got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

				assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
				if requests := stub.jwksRequests.Load(); requests != tt.wantJWKS {
					t.Errorf("JWKS requests = %d, want %d", requests, tt.wantJWKS)
				}
			})
		}
	}
}

// 取得の完了から数えると、取得にかかった時間の分だけ再取得が遅れる。
func TestAuthenticate_RetrievalIntervalCountsFromRetrievalStart(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	clock := &movableClock{}
	verifier := stub.verifierWithClock(t, clock.now)
	valid := *stub.jwks.Load()
	const retrievalDuration = 10 * time.Second
	stub.respondJWKS(func(w http.ResponseWriter, r *http.Request) {
		clock.advance(retrievalDuration)
		valid(w, r)
	})
	assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))
	stub.respondJWKS(valid)
	token := stub.token(t, generateKey(t), "unknown")

	clock.advance(time.Minute - retrievalDuration)
	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

	assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
	if requests := stub.jwksRequests.Load(); requests != 2 {
		t.Errorf("JWKS requests = %d, want 2", requests)
	}
}

// 公開 API では単調時計と壁時計の読みが食い違う時刻を作れず、比べ方の違いが振る舞いに現れないため、保持した取得の開始時刻を確かめる。
func TestIssuerKeySet_RetrievalIntervalUsesWallClock(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	reading := time.Now()
	now := reading.Add(testNow.Sub(reading))
	if !hasMonotonicReading(now) {
		t.Fatalf("clock time %v has no monotonic reading", now)
	}
	issuer, err := url.Parse(stub.issuer())
	if err != nil {
		t.Fatalf("url.Parse returned error: %v", err)
	}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(stub.server.Certificate())
	keySet := newIssuerKeySet(issuer, func() time.Time { return now }, slog.New(slog.DiscardHandler), WithRootCAs(rootCAs))

	if _, err := keySet.VerifySignature(t.Context(), stub.token(t, testKey(t), testKeyID)); err != nil {
		t.Fatalf("VerifySignature returned error: %v", err)
	}

	if got := keySet.retrievalStartedAt; !got.Equal(now) || hasMonotonicReading(got) {
		t.Errorf("retrieval start = %v, want %v without a monotonic reading", got, now)
	}
}

func TestAuthenticate_RetrievalIntervalAfterFailureWithKeys(t *testing.T) {
	for _, previous := range retrievalFailures {
		t.Run(previous.name+" is returned without retrieval and retrieved again after the interval", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			clock := &movableClock{}
			verifier := stub.verifierWithClock(t, clock.now)
			token := stub.token(t, testKey(t), testKeyID)
			assertAuthenticated(t, verifier, token)
			rotated := generateKey(t)
			rotatedToken := stub.token(t, rotated, "rotated")

			stub.respondJWKS(respondStatus(previous.status))
			clock.advance(keyRetrievalInterval)
			got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, rotatedToken))
			assertRejected(t, got, err, previous.want, rotatedToken)
			requests := stub.documentRequests()

			stub.respondJWKS(respondBody(jwksBody(t, rotated, "rotated")))
			clock.advance(keyRetrievalInterval - time.Second)
			got, _, err = verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, rotatedToken))
			assertRejected(t, got, err, previous.want, rotatedToken)
			assertFailureKindOnly(t, err)
			// 上限の間でも、手元の鍵で検証できる JWT の検証は妨げない
			assertAuthenticated(t, verifier, token)
			if got := stub.documentRequests(); got != requests {
				t.Errorf("document requests = %d, want %d", got, requests)
			}

			clock.advance(time.Second)
			assertAuthenticated(t, verifier, rotatedToken)
		})
	}
}

func TestAuthenticate_RetrievalIntervalAfterFailureWithoutKeys(t *testing.T) {
	for _, document := range documents {
		for _, previous := range retrievalFailures {
			t.Run(document.name+" "+previous.name+" is returned without retrieval and retrieved again after the interval", func(t *testing.T) {
				stub := newIssuerStub(t, testKey(t), testKeyID)
				clock := &movableClock{}
				verifier := stub.verifierWithClock(t, clock.now)
				token := stub.token(t, testKey(t), testKeyID)
				valid := document.current(stub)

				document.respond(stub, respondStatus(previous.status))
				got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
				assertRejected(t, got, err, previous.want, token)
				requests := stub.documentRequests()

				document.respond(stub, valid)
				clock.advance(keyRetrievalInterval - time.Second)
				got, _, err = verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
				assertRejected(t, got, err, previous.want, token)
				assertFailureKindOnly(t, err)
				if got := stub.documentRequests(); got != requests {
					t.Errorf("document requests = %d, want %d", got, requests)
				}

				clock.advance(time.Second)
				assertAuthenticated(t, verifier, token)
			})
		}
	}
}

// 失敗を残すと、前回取得した JWKS の鍵で検証できないと分かった後も取得の失敗を返す。
func TestAuthenticate_SuccessfulRetrievalClearsPreviousFailure(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	clock := &movableClock{}
	verifier := stub.verifierWithClock(t, clock.now)
	token := stub.token(t, testKey(t), testKeyID)
	valid := *stub.jwks.Load()

	stub.respondJWKS(respondStatus(500))
	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
	assertRejected(t, got, err, failure.KindTransientFailure, token)

	stub.respondJWKS(valid)
	clock.advance(keyRetrievalInterval)
	assertAuthenticated(t, verifier, token)

	unknownKeyToken := stub.token(t, generateKey(t), "unknown")
	got, _, err = verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, unknownKeyToken))
	assertRejected(t, got, err, failure.KindAuthenticationFailure, unknownKeyToken)
}

//trace:checks GOJ-SIGNATURE RFC7519-VALIDATE-JWS
func TestAuthenticate_RetrievedKeysRejectInvalidToken(t *testing.T) {
	tests := []struct {
		name  string
		token func(t *testing.T, stub *issuerStub) string
	}{
		{"signature by another key under the same key ID", func(t *testing.T, stub *issuerStub) string {
			return stub.token(t, generateKey(t), testKeyID)
		}},
		{"unknown key ID", func(t *testing.T, stub *issuerStub) string {
			return stub.token(t, generateKey(t), "unknown")
		}},
		{"issuer differing from the fixed one", func(t *testing.T, _ *issuerStub) string {
			return signWithKeyID(t, jose.RS256, testKey(t), testKeyID, marshalClaims(t, claimsWith(map[string]any{"iss": "https://other.example"})))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			token := tt.token(t, stub)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
		})
	}
}

func TestAuthenticate_ConcurrentCallsShareRetrieval(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	verifier := stub.verifier(t)
	token := unverifiedOIDCJWT(t, stub.token(t, testKey(t), testKeyID))

	var calls sync.WaitGroup
	for range 8 {
		calls.Go(func() {
			if _, _, err := verifier.Authenticate(t.Context(), token); err != nil {
				t.Errorf("Authenticate returned error: %v", err)
			}
		})
	}
	calls.Wait()

	if requests := stub.discoveryRequests.Load(); requests != 1 {
		t.Errorf("discovery requests = %d, want 1", requests)
	}
	if requests := stub.jwksRequests.Load(); requests != 1 {
		t.Errorf("JWKS requests = %d, want 1", requests)
	}
}

func TestAuthenticate_ConcurrentUnknownKeyIDsStayWithinRetrievalInterval(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	verifier := stub.verifier(t)
	unknownKeyToken := unverifiedOIDCJWT(t, stub.token(t, generateKey(t), "unknown"))

	var calls sync.WaitGroup
	for range 8 {
		calls.Go(func() {
			if _, _, err := verifier.Authenticate(t.Context(), unknownKeyToken); !hasKind(err, failure.KindAuthenticationFailure) {
				t.Errorf("Authenticate error = %v, want authentication failure", err)
			}
		})
	}
	calls.Wait()

	if requests := stub.jwksRequests.Load(); requests != 1 {
		t.Errorf("JWKS requests = %d, want 1", requests)
	}
}

// keySetRecorder を呼び出しごとに分けないと、取得に至らずに拒否された呼び出しが、別の呼び出しの取得の失敗を受け取る。
func TestAuthenticate_ConcurrentRetrievalFailureDoesNotReachCallsRejectedWithoutRetrieval(t *testing.T) {
	stub := newIssuerStub(t, testKey(t), testKeyID)
	clock := &movableClock{}
	verifier := stub.verifierWithClock(t, clock.now)
	assertAuthenticated(t, verifier, stub.token(t, testKey(t), testKeyID))
	stub.respondJWKS(respondStatus(500))
	clock.advance(keyRetrievalInterval)

	unknownKeyToken := unverifiedOIDCJWT(t, stub.token(t, generateKey(t), "unknown"))
	otherAudience := marshalClaims(t, claimsWith(map[string]any{"iss": stub.issuer(), "aud": "other"}))
	rejectedToken := unverifiedOIDCJWT(t, signWithKeyID(t, jose.RS256, testKey(t), testKeyID, otherAudience))

	var calls sync.WaitGroup
	for range 8 {
		calls.Go(func() {
			if _, _, err := verifier.Authenticate(t.Context(), unknownKeyToken); !hasKind(err, failure.KindTransientFailure) {
				t.Errorf("unknown key error = %v, want transient failure", err)
			}
		})
		calls.Go(func() {
			if _, _, err := verifier.Authenticate(t.Context(), rejectedToken); !hasKind(err, failure.KindAuthenticationFailure) {
				t.Errorf("other audience error = %v, want authentication failure", err)
			}
		})
	}
	calls.Wait()
}

// 名前の判定と NumericDate の判定は、鍵情報に依存しないため取得の前に行う。
//
//trace:checks AC-AUTHN-004 GOJ-CLAIMS-JSON RFC7519-CLAIM-NAME-DUPLICATE RFC7519-CLAIM-NAME-UNIQUE RFC8725-UTF8-APPLICATION RFC8725-UTF8-IMPLEMENTATION
func TestAuthenticate_UnacceptableClaimsSetIsRejectedWithoutRetrieval(t *testing.T) {
	tests := []struct {
		name    string
		leading string
		omitted string
	}{
		{"duplicate claim name", `"jti":"a","jti":"b"`, "jti"},
		{"duplicate claim name after unescaping", `"jti":"a",` + escapedName("jti") + `:"b"`, "jti"},
		{"invalid UTF-8", "\"jti\":\"\xff\"", "jti"},
		{"claim name differing only by case", `"EXP":1700000300`, "exp"},
		{"numeric date as a string", `"exp":"1700000300"`, "exp"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			claims := claimsWith(map[string]any{"iss": stub.issuer()})
			delete(claims, tt.omitted)
			payload := append([]byte("{"+tt.leading+","), marshalClaims(t, claims)[1:]...)
			token := signWithKeyID(t, jose.RS256, testKey(t), testKeyID, payload)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
			if requests := stub.documentRequests(); requests != 0 {
				t.Errorf("retrieved documents %d times, want 0", requests)
			}
		})
	}
}

// Claims Set が JSON オブジェクトであることも鍵情報に依存しないため、取得の前に判定する。
// 配列や文字列は復号の error で拒否され、null だけが error にならずに復号される。
// UTF-8 でない符号化（UTF-16、UTF-32）で書いた JSON オブジェクトも、JSON オブジェクトとして読まない。
//
//trace:checks GOJ-CLAIMS-JSON RFC7515-JSON-STRICT RFC7515-JSON-TRAILING-INVALID RFC7519-VALIDATE-CLAIMS-JSON RFC8725-UTF8-APPLICATION RFC8725-UTF8-IMPLEMENTATION
func TestAuthenticate_ClaimsSetThatIsNotJSONObjectIsRejectedWithoutRetrieval(t *testing.T) {
	tests := []struct {
		name  string
		build func(claims string) string
	}{
		{"null", func(string) string { return `null` }},
		{"UTF-16 with a byte order mark", utf16WithByteOrderMark},
		{"UTF-32", utf32LittleEndian},
		{"array", func(claims string) string { return "[" + claims + "]" }},
		{"trailing comma", func(claims string) string { return strings.TrimSuffix(claims, "}") + ",}" }},
		{"text after the object", func(claims string) string { return claims + "x" }},
		{"second object after the object", func(claims string) string { return claims + "{}" }},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure", func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			claims := string(marshalClaims(t, claimsWith(map[string]any{"iss": stub.issuer()})))
			token := signWithKeyID(t, jose.RS256, testKey(t), testKeyID, []byte(tt.build(claims)))

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, token))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, token)
			if requests := stub.documentRequests(); requests != 0 {
				t.Errorf("retrieved documents %d times, want 0", requests)
			}
		})
	}
}

// go-oidc の解析は JSON 形式と空白を含む JWT を通し、go-jose の解析は CR と LF を読み飛ばすため、正当な署名でも拒否することを確かめる。
//
//trace:checks GOJ-SERIALIZATION-COMPACT RFC7515-BASE64URL-FORMAT RFC7515-COMPACT-FORMAT RFC7519-IMPL-ENCRYPTED-OPTIONAL RFC7519-SERIALIZATION RFC7519-VALIDATE-HEADER-BASE64URL RFC7519-VALIDATE-JWS-OR-JWE RFC7519-VALIDATE-MESSAGE-BASE64URL RFC7519-VALIDATE-PERIOD
func TestAuthenticate_NonCompactSerializationIsRejectedWithoutRetrieval(t *testing.T) {
	tests := []struct {
		name      string
		serialize func(t *testing.T, compact string) string
	}{
		{"JSON serialization returns authentication failure", func(t *testing.T, compact string) string {
			t.Helper()
			signature, err := jose.ParseSignedCompact(compact, []jose.SignatureAlgorithm{jose.RS256})
			if err != nil {
				t.Fatalf("ParseSignedCompact returned error: %v", err)
			}
			return signature.FullSerialize()
		}},
		{"compact with whitespace returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.Replace(compact, ".", ". ", 1)
		}},
		{"compact with CR returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.Replace(compact, ".", ".\r", 1)
		}},
		{"compact with LF returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.Replace(compact, ".", ".\n", 1)
		}},
		{"no period returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.ReplaceAll(compact, ".", "")
		}},
		{"two parts returns authentication failure", func(_ *testing.T, compact string) string {
			return compact[:strings.LastIndex(compact, ".")]
		}},
		{"four parts returns authentication failure", func(_ *testing.T, compact string) string {
			return compact + "." + compact[strings.LastIndex(compact, ".")+1:]
		}},
		{"five parts of JWE Compact Serialization returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.Replace(compact, ".", "...", 1)
		}},
		{"padding returns authentication failure", func(_ *testing.T, compact string) string {
			return strings.Replace(compact, ".", "=.", 1)
		}},
		{"Base64 standard alphabet returns authentication failure", func(_ *testing.T, compact string) string {
			return compact[:strings.LastIndex(compact, ".")+1] + "+" + compact[strings.LastIndex(compact, ".")+2:]
		}},
		{"Base64 standard alphabet in Payload returns authentication failure", func(_ *testing.T, compact string) string {
			return compact[:strings.Index(compact, ".")+1] + "+" + compact[strings.Index(compact, ".")+2:]
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newIssuerStub(t, testKey(t), testKeyID)
			compact := stub.token(t, testKey(t), testKeyID)

			got, _, err := stub.verifier(t).Authenticate(t.Context(), unverifiedOIDCJWT(t, tt.serialize(t, compact)))

			assertRejected(t, got, err, failure.KindAuthenticationFailure, compact)
			if requests := stub.documentRequests(); requests != 0 {
				t.Errorf("retrieved documents %d times, want 0", requests)
			}
		})
	}
}

func newIssuerStub(t *testing.T, key *rsa.PrivateKey, keyID string) *issuerStub {
	t.Helper()
	stub := &issuerStub{}
	mux := http.NewServeMux()
	mux.HandleFunc(discoveryPath, func(w http.ResponseWriter, r *http.Request) {
		stub.discoveryRequests.Add(1)
		(*stub.discovery.Load())(w, r)
	})
	mux.HandleFunc(jwksPath, func(w http.ResponseWriter, r *http.Request) {
		stub.jwksRequests.Add(1)
		(*stub.jwks.Load())(w, r)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		stub.otherRequests.Add(1)
		http.NotFound(w, r)
	})
	stub.server = httptest.NewUnstartedServer(mux)
	// 接続ごとに certificate の証明書を示す。StartTLS は自身の証明書を Certificates に加え、この設定を残す
	stub.server.TLS = &tls.Config{GetConfigForClient: func(*tls.ClientHelloInfo) (*tls.Config, error) {
		return &tls.Config{Certificates: []tls.Certificate{*stub.certificate.Load()}, MaxVersion: uint16(stub.maxTLSVersion.Load())}, nil
	}}
	stub.server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			stub.newConnections.Add(1)
		}
	}
	// 証明書を信頼しないクライアントのテストで、サーバーのログがテストの出力に混ざらないようにする
	stub.server.Config.ErrorLog = log.New(io.Discard, "", 0)
	stub.server.StartTLS()
	stub.certificate.Store(&stub.server.TLS.Certificates[0])
	t.Cleanup(stub.server.Close)

	stub.respondDiscovery(respondBody(stub.discoveryBody()))
	stub.respondJWKS(respondBody(jwksBody(t, key, keyID)))
	return stub
}

func (s *issuerStub) respondDiscovery(handler http.HandlerFunc) { s.discovery.Store(&handler) }

func (s *issuerStub) respondJWKS(handler http.HandlerFunc) { s.jwks.Store(&handler) }

func (s *issuerStub) issuer() string { return s.server.URL }

func (s *issuerStub) discoveryBody() string {
	return discoveryBodyOf(s.issuer(), s.issuer()+jwksPath)
}

func (s *issuerStub) verifier(t *testing.T) *Verifier {
	t.Helper()
	return s.verifierWithClock(t, testClock)
}

func (s *issuerStub) verifierWithClock(t *testing.T, now func() time.Time) *Verifier {
	t.Helper()
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(s.server.Certificate())
	verifier, err := NewVerifier(s.issuer(), testAudience, now, slog.New(slog.NewJSONHandler(&s.logs, nil)), WithRootCAs(rootCAs))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	return verifier
}

func (s *issuerStub) documentRequests() int32 {
	return s.discoveryRequests.Load() + s.jwksRequests.Load()
}

// token は stub を Issuer とする JWT を、keyID を添えて key で署名する。
func (s *issuerStub) token(t *testing.T, key *rsa.PrivateKey, keyID string) string {
	t.Helper()
	claims := marshalClaims(t, claimsWith(map[string]any{"iss": s.issuer()}))
	return signWithKeyID(t, jose.RS256, key, keyID, claims)
}

func (s *issuerStub) tokenWithHeader(t *testing.T, key *rsa.PrivateKey, header string) string {
	t.Helper()
	return signWithHeader(t, key, header, marshalClaims(t, claimsWith(map[string]any{"iss": s.issuer()})))
}

func (c *movableClock) now() time.Time { return testNow.Add(time.Duration(c.elapsed.Load())) }

func (c *movableClock) advance(d time.Duration) { c.elapsed.Add(int64(d)) }

// hasMonotonicReading は、time.Time の String が単調時計の読みを「m=」で示すことを使う。
func hasMonotonicReading(t time.Time) bool { return strings.Contains(t.String(), " m=") }

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func (r *requestRecorder) wrap(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.method, r.tlsState = req.Method, req.TLS
		r.mu.Unlock()
		next(w, req)
	}
}

// assertSecureGet は、文書を GET で、TLS 1.3 で要求したことを確かめる。
// TLS 1.3 の暗号スイートはどれも機密性と完全性を保護する AEAD で、tls.CipherSuites に含まれる。
func (r *requestRecorder) assertSecureGet(t *testing.T, document string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.method != http.MethodGet {
		t.Errorf("%s method = %q, want GET", document, r.method)
	}
	if r.tlsState == nil {
		t.Fatalf("%s was requested without TLS", document)
	}
	if r.tlsState.Version != tls.VersionTLS13 {
		t.Errorf("%s TLS version = %x, want TLS 1.3", document, r.tlsState.Version)
	}
	if !slices.ContainsFunc(tls.CipherSuites(), func(suite *tls.CipherSuite) bool { return suite.ID == r.tlsState.CipherSuite }) {
		t.Errorf("%s cipher suite = %s, want one of tls.CipherSuites", document, tls.CipherSuiteName(r.tlsState.CipherSuite))
	}
}

func discoveryBodyOf(issuer, jwksURI string) string {
	return fmt.Sprintf(`{"issuer":%q,"jwks_uri":%q}`, issuer, jwksURI)
}

func jwksBody(t *testing.T, key *rsa.PrivateKey, keyID string) string {
	t.Helper()
	return jwksBodyOf(t, publicJWK(key, keyID))
}

func jwksBodyOf(t *testing.T, key jose.JSONWebKey) string {
	t.Helper()
	body, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{key}})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	return string(body)
}

func publicJWK(key *rsa.PrivateKey, keyID string) jose.JSONWebKey {
	return jose.JSONWebKey{Key: key.Public(), KeyID: keyID, Algorithm: string(jose.RS256), Use: "sig"}
}

func respondBody(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }
}

func respondStatus(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseMarker)
	}
}

// padded は JSON の後ろに空白を足し、復号できる本文のまま大きさだけを size に揃える。
func padded(body string, size int) string {
	return body + strings.Repeat(" ", size-len(body))
}

// assertRejected は失敗の種別と、どの拒否でも JWT の断片、応答本文、ライブラリの文言がエラー文言に入らないことを確かめる。
func assertRejected(t *testing.T, got caller.Authenticated, err error, want failure.Kind, token string) {
	t.Helper()
	if !hasKind(err, want) {
		t.Fatalf("Authenticate error = %v, want %v", err, want)
	}
	if got.Caller() != (caller.Caller{}) {
		t.Errorf("Authenticate = %+v, want zero Caller", got.Caller())
	}
	forbidden := append(strings.Split(token, "."), responseMarker, "oidc:", "go-jose")
	for _, value := range forbidden {
		if strings.Contains(err.Error(), value) {
			t.Errorf("error message %q contains %q", err.Error(), value)
		}
	}
}

func assertAuthenticated(t *testing.T, verifier *Verifier, token string) {
	t.Helper()
	got, _, err := verifier.Authenticate(t.Context(), unverifiedOIDCJWT(t, token))
	if err != nil {
		t.Fatalf("Authenticate returned error: %v", err)
	}
	if want := newCaller(t, 11, 22, 33, 2, validAttributes()); got.Caller() != want {
		t.Errorf("Authenticate = %+v, want %+v", got.Caller(), want)
	}
}

// excludedRecords は、ログから除外した JWK の記録だけを取り出す。
func excludedRecords(t *testing.T, logs *bytes.Buffer) []map[string]any {
	t.Helper()
	var records []map[string]any
	for line := range strings.Lines(logs.String()) {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("Unmarshal returned error: %v", err)
		}
		if record["msg"] == "jwk excluded" {
			records = append(records, record)
		}
	}
	return records
}

// jwkWith は key の公開鍵の JWK を、members のメンバーで上書きした JSON で返す。
func jwkWith(t *testing.T, key *rsa.PrivateKey, keyID string, members map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(jose.JSONWebKey{Key: key.Public(), KeyID: keyID})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	var jwk map[string]any
	if err := json.Unmarshal(encoded, &jwk); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	maps.Copy(jwk, members)
	overridden, err := json.Marshal(jwk)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	return string(overridden)
}

func jwksOf(keys ...string) string {
	return `{"keys":[` + strings.Join(keys, ",") + `]}`
}

// selfSignedCertificate は subject の公開鍵の自己署名の証明書を作る。
func selfSignedCertificate(t *testing.T, subject *rsa.PrivateKey, keyUsage x509.KeyUsage) *x509.Certificate {
	t.Helper()
	template := &x509.Certificate{SerialNumber: big.NewInt(1), KeyUsage: keyUsage}
	return createCertificate(t, template, template, subject, subject)
}

func newCertificateAuthority(t *testing.T) *certificateAuthority {
	t.Helper()
	key := generateKey(t)
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test authority"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	return &certificateAuthority{key: key, certificate: createCertificate(t, template, template, key, key)}
}

// issue は identity を表すサーバー証明書を、認証局の鍵で署名して作る。
func (a *certificateAuthority) issue(t *testing.T, identity certificateIdentity) tls.Certificate {
	t.Helper()
	key := generateKey(t)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(2),
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     identity.dnsNames,
		IPAddresses:  identity.ips,
	}
	certificate := createCertificate(t, template, a.certificate, key, a.key)
	return tls.Certificate{Certificate: [][]byte{certificate.Raw}, PrivateKey: key}
}

// verifier は、stub を Issuer とし、TLS のサーバー証明書をこの認証局だけで検証する Verifier を作る。
func (a *certificateAuthority) verifier(t *testing.T, stub *issuerStub) *Verifier {
	t.Helper()
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(a.certificate)
	verifier, err := NewVerifier(stub.issuer(), testAudience, testClock, discardLog, WithRootCAs(rootCAs))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	return verifier
}

// issuedCertificate は subject の公開鍵の証明書を、発行者の証明書 parent の鍵 signer で署名して作る。
func issuedCertificate(t *testing.T, subject *rsa.PrivateKey, parent *x509.Certificate, signer *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	return createCertificate(t, &x509.Certificate{SerialNumber: big.NewInt(1)}, parent, subject, signer)
}

func createCertificate(t *testing.T, template, parent *x509.Certificate, subject, signer *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	der, err := x509.CreateCertificate(rand.Reader, template, parent, &subject.PublicKey, signer)
	if err != nil {
		t.Fatalf("CreateCertificate returned error: %v", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("ParseCertificate returned error: %v", err)
	}
	return cert
}

// certificateWithEmptyKeyUsage は、ビットが一つもない Key Usage の拡張を持つ subject の自己署名の証明書を作る。
// x509.CreateCertificate は KeyUsage が 0 だと拡張を作らないため、拡張の DER（長さ 1 の BIT STRING）を直接加える。
func certificateWithEmptyKeyUsage(t *testing.T, subject *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	template := &x509.Certificate{
		SerialNumber:    big.NewInt(1),
		ExtraExtensions: []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 15}, Critical: true, Value: []byte{0x03, 0x01, 0x00}}},
	}
	return createCertificate(t, template, template, subject, subject)
}

// hexThumbprint は指紋を 16 進数字の文字列にし、それを Base64url で符号化する。
func hexThumbprint(digest []byte) string {
	return base64.RawURLEncoding.EncodeToString([]byte(hex.EncodeToString(digest)))
}

// x5cOf は証明書を JWK の x5c の値にする。
func x5cOf(certs ...*x509.Certificate) []string {
	var encoded []string
	for _, cert := range certs {
		encoded = append(encoded, base64.StdEncoding.EncodeToString(cert.Raw))
	}
	return encoded
}

// signWithHeader は Protected Header を JSON のまま受ける。重複した名前のように、署名器から作れない Header にも署名するため。
func signWithHeader(t *testing.T, key *rsa.PrivateKey, header string, payload []byte) string {
	t.Helper()
	signingInput := base64.RawURLEncoding.EncodeToString([]byte(header)) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("SignPKCS1v15 returned error: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

// utf16WithByteOrderMark は、s をバイト順マークを付けた UTF-16（ビッグエンディアン）で符号化する。
func utf16WithByteOrderMark(s string) string {
	encoded := []byte{0xFE, 0xFF}
	for _, unit := range utf16.Encode([]rune(s)) {
		encoded = binary.BigEndian.AppendUint16(encoded, unit)
	}
	return string(encoded)
}

// utf32LittleEndian は、s をバイト順マークのない UTF-32（リトルエンディアン）で符号化する。
func utf32LittleEndian(s string) string {
	var encoded []byte
	for _, r := range s {
		encoded = binary.LittleEndian.AppendUint32(encoded, uint32(r))
	}
	return string(encoded)
}

func attackerKeyHeader(t *testing.T, attacker *rsa.PrivateKey) string {
	t.Helper()
	return `{"alg":"RS256","kid":"` + testKeyID + `","jwk":` + jwkWith(t, attacker, testKeyID, nil) +
		`,"jku":"https://attacker.example/jwks","x5u":"https://attacker.example/cert"}`
}

// assertFailureKindOnly は、上限の間の失敗に前回の取得の応答の内容が持ち越されていないことを確かめる。
func assertFailureKindOnly(t *testing.T, err error) {
	t.Helper()
	if strings.Contains(err.Error(), "status") {
		t.Errorf("error message %q contains the previous response status", err.Error())
	}
}
