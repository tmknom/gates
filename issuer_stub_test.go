package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/go-jose/go-jose/v4"
)

// issuerStub は、Issuer の Discovery と JWKS を返す TLS のテスト用サーバーで、GATES 用 OIDC JWT をテスト用の鍵で署名する。
// Issuer はこのサーバーの URL で、ポートが実行ごとに変わる。
type issuerStub struct {
	server *httptest.Server
	key    *rsa.PrivateKey
}

const (
	discoveryPath = "/.well-known/openid-configuration"
	jwksPath      = "/jwks"
	issuerKeyID   = "test-key"
	// issuerPlaceholder は、Claims Set の雛形と、期待する監査記録で、Issuer の URL を置く位置を示す。
	issuerPlaceholder = "ISSUER"
)

// sharedIssuerKey は、鍵の生成が遅いため 1 回だけ作る。
var sharedIssuerKey = sync.OnceValues(func() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
})

// newIssuerStub は、Issuer のサーバーを立てる。discovery が nil なら、このサーバーの JWKS を指す Discovery を返す。
func newIssuerStub(t *testing.T, discovery http.HandlerFunc) *issuerStub {
	t.Helper()
	key, err := sharedIssuerKey()
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	stub := &issuerStub{key: key}
	jwks, err := json.Marshal(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: key.Public(), KeyID: issuerKeyID, Algorithm: string(jose.RS256), Use: "sig"}}})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+jwksPath, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(jwks) })
	if discovery == nil {
		discovery = func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprintf(w, `{"issuer":%q,"jwks_uri":%q}`, stub.url(), stub.url()+jwksPath)
		}
	}
	mux.HandleFunc("GET "+discoveryPath, discovery)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("issuer received an unexpected request %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	})
	stub.server = httptest.NewTLSServer(mux)
	t.Cleanup(stub.server.Close)
	return stub
}

func (s *issuerStub) url() string { return s.server.URL }

func (s *issuerStub) rootCAs() *x509.CertPool {
	pool := x509.NewCertPool()
	pool.AddCert(s.server.Certificate())
	return pool
}

// token は、claimsSet の雛形の issuerPlaceholder を Issuer の URL に置き換えた Payload を、テスト用の鍵で署名する。
func (s *issuerStub) token(t *testing.T, claimsSet string) string {
	t.Helper()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jose.JSONWebKey{Key: s.key, KeyID: issuerKeyID}}, nil)
	if err != nil {
		t.Fatalf("NewSigner returned error: %v", err)
	}
	signed, err := signer.Sign([]byte(strings.ReplaceAll(claimsSet, issuerPlaceholder, s.url())))
	if err != nil {
		t.Fatalf("Sign returned error: %v", err)
	}
	token, err := signed.CompactSerialize()
	if err != nil {
		t.Fatalf("CompactSerialize returned error: %v", err)
	}
	return token
}
