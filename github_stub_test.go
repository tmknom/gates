package main

import (
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

// githubAPI は、GitHub API の代わりのサーバーが、Installation の取得、発行、失効に返す応答である。
type githubAPI struct {
	installation githubResponse
	issuance     githubResponse
	revocation   int
}

type githubResponse struct {
	status int
	body   string
}

// githubRequestID は、GitHub API の代わりのサーバーがすべての応答に付ける GitHub の request ID である。
const githubRequestID = "E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD"

// newGitHubClient は、api で応答する TLS のテスト用サーバーに接続する GitHub Client を作る。
func newGitHubClient(t *testing.T, api githubAPI) *github.Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/"+allowedOwnerName+"/installation", respondGitHub(api.installation))
	mux.HandleFunc("POST /app/installations/12345678/access_tokens", respondGitHub(api.issuance))
	mux.HandleFunc("DELETE /installation/token", respondGitHub(githubResponse{status: api.revocation}))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("GitHub API received an unexpected request %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	})
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	apiHost, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(server.Certificate())
	return github.NewClient(github.WithAPIHost(apiHost), github.WithRootCAs(rootCAs))
}

func respondGitHub(response githubResponse) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-GitHub-Request-Id", githubRequestID)
		w.WriteHeader(response.status)
		_, _ = io.WriteString(w, response.body)
	}
}
