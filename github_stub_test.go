package main

import (
	"bytes"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

// githubAPI は、GitHub API の代わりのサーバーが返す応答である。
// ポリシー読み取りトークンの応答のゼロ値と、policies にないリポジトリへの取得は、その要求が来ない場面のもので、要求が来ればテストの失敗にする。
type githubAPI struct {
	installation githubResponse
	issuance     githubResponse
	revocation   int

	policyReadIssuance   githubResponse
	policyReadRevocation int
	// policies は、リポジトリ名から、そのリポジトリポリシーの取得の応答への対応である
	policies map[string]githubResponse
}

type githubResponse struct {
	status int
	body   string
}

const (
	// githubRequestID は、GitHub API の代わりのサーバーがすべての応答に付ける GitHub の request ID である。
	githubRequestID = "E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD"
	// policyReadToken は、ポリシー読み取りトークンの発行応答の場面がトークンに使う値である。失効の要求の認証で、どちらのトークンの失効かを見分ける。
	policyReadToken = "ghs_policy-read-token-marker" //nolint:gosec // 資格情報ではなく、発行応答の場面が使う目印の値である
)

// newGitHubClient は、api で応答する TLS のテスト用サーバーに接続する GitHub Client を作る。
// 発行 API は 1 回の発行処理で 2 回呼ばれ得るため、要求の本文が single_file の権限を含めばポリシー読み取りトークンの発行として応答する。
func newGitHubClient(t *testing.T, api githubAPI) *github.Client {
	t.Helper()
	unexpected := func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("GitHub API received an unexpected request %s %s", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/"+allowedOwnerName+"/installation", func(w http.ResponseWriter, r *http.Request) {
		checkSignedAppJWT(t, r)
		respondGitHub(api.installation)(w, r)
	})
	mux.HandleFunc("POST /app/installations/12345678/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		checkSignedAppJWT(t, r)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the issuance request body returned error: %v", err)
		}
		if !bytes.Contains(body, []byte(`"single_file"`)) {
			respondGitHub(api.issuance)(w, r)
			return
		}
		if api.policyReadIssuance.status == 0 {
			unexpected(w, r)
			return
		}
		respondGitHub(api.policyReadIssuance)(w, r)
	})
	mux.HandleFunc("DELETE /installation/token", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+policyReadToken {
			respondGitHub(githubResponse{status: api.revocation})(w, r)
			return
		}
		if api.policyReadRevocation == 0 {
			unexpected(w, r)
			return
		}
		respondGitHub(githubResponse{status: api.policyReadRevocation})(w, r)
	})
	mux.HandleFunc("GET /repos/"+allowedOwnerName+"/{repo}/contents/gates.yaml", func(w http.ResponseWriter, r *http.Request) {
		policy, ok := api.policies[r.PathValue("repo")]
		if !ok {
			unexpected(w, r)
			return
		}
		respondGitHub(policy)(w, r)
	})
	mux.HandleFunc("/", unexpected)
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

// checkSignedAppJWT は、要求が KMS の署名で終わる GitHub App JWT で認証していることを確かめる。
// KMS Signer が署名した値を、Runtime Entry が渡す構築関数で包み、GitHub Client が送ることを、組み立てた部品の上で確かめるため。
func checkSignedAppJWT(t *testing.T, r *http.Request) {
	t.Helper()
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, "Bearer ") || !strings.HasSuffix(authorization, "."+kmsSignature) {
		t.Errorf("%s %s Authorization = %q, want the GitHub App JWT signed by KMS", r.Method, r.URL.Path, authorization)
	}
}

func respondGitHub(response githubResponse) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-GitHub-Request-Id", githubRequestID)
		w.WriteHeader(response.status)
		_, _ = io.WriteString(w, response.body)
	}
}

// repositoryPolicyFile は、Contents API がファイルの内容を返す 200 の応答で、document を Base64 で符号化して持つ。
func repositoryPolicyFile(document string) githubResponse {
	return githubResponse{
		status: http.StatusOK,
		body:   fmt.Sprintf(`{"type":"file","encoding":"base64","size":%d,"name":"gates.yaml","path":"gates.yaml","content":%q}`, len(document), base64.StdEncoding.EncodeToString([]byte(document))),
	}
}
