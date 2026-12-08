package tokenissuer

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

// gitHubStub は GitHub API の代わりに応答する TLS サーバーで、受け取った要求の Authorization を経路ごとに記録する。
type gitHubStub struct {
	server *httptest.Server
	mu     sync.Mutex
	// authorizationHeaders は、経路ごとに受け取った Authorization ヘッダーを受け取った順に持つ
	authorizationHeaders map[string][]string
	// requests は、すべての経路が受け取った要求を、受け取った順に経路と Authorization の組で持つ
	requests []string
	// revocationContexts は、GitHub Client が失効の要求に付けた ctx を、送ろうとした順に持つ。サーバーに届かなかった要求も含む
	revocationContexts []context.Context
}

const (
	// revocationRequestID は、失効の応答の GitHub の request ID で、発行応答の request ID と見分ける。
	revocationRequestID = "REVO:1234:5678:9ABC:DEF0"

	installationPath = "GET /users/" + allowedOwnerName + "/installation"
	issuancePath     = "POST /app/installations/12345678/access_tokens"
	revocationPath   = "DELETE /installation/token"
	// repositoryPolicyPath は、リポジトリポリシーの取得の経路で、どの対象の取得も受け取る
	repositoryPolicyPath = "GET /repos/{owner}/{repo}/contents/gates.yaml"
)

// documentMarker は、リポジトリポリシーの文書の内容がエラー文言に漏れていないことを確かめる目印である。
const documentMarker = "document-marker"

// newGitHubStub は、Installation の取得、発行、失効、リポジトリポリシーの取得の経路に、記録した応答を返すハンドラを置く。handlers は経路ごとにハンドラを差し替える。
func newGitHubStub(t *testing.T, handlers map[string]http.HandlerFunc) *gitHubStub {
	t.Helper()
	routes := map[string]http.HandlerFunc{
		installationPath: respond(http.StatusOK, requestID, marshal(t, map[string]any{"id": installationID, "account": map[string]any{"id": allowedOwnerID}, "suspended_at": nil})),
		issuancePath:     respond(http.StatusCreated, requestID, marshal(t, recordedIssuance())),
		revocationPath:   respond(http.StatusNoContent, revocationRequestID, ""),
		repositoryPolicyPath: func(w http.ResponseWriter, r *http.Request) {
			respond(http.StatusOK, requestID, repositoryPolicyFile(t, r.PathValue("repo")))(w, r)
		},
	}
	maps.Copy(routes, handlers)
	stub := &gitHubStub{authorizationHeaders: map[string][]string{}}
	mux := http.NewServeMux()
	for pattern, handler := range routes {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			stub.mu.Lock()
			stub.authorizationHeaders[pattern] = append(stub.authorizationHeaders[pattern], r.Header.Get("Authorization"))
			stub.requests = append(stub.requests, pattern+" "+r.Header.Get("Authorization"))
			stub.mu.Unlock()
			handler(w, r)
		})
	}
	stub.server = httptest.NewUnstartedServer(mux)
	// 応答を待つハンドラで、サーバーのログがテストの出力に混ざらないようにする
	stub.server.Config.ErrorLog = log.New(io.Discard, "", 0)
	stub.server.StartTLS()
	t.Cleanup(stub.server.Close)
	return stub
}

// roundTripperFunc は、GitHub Client の要求を、サーバーへ送る前に観測するための Transport である。
type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(request *http.Request) (*http.Response, error) { return f(request) }

func (s *gitHubStub) client(t *testing.T) *github.Client {
	t.Helper()
	apiHost, err := url.Parse(s.server.URL)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	base := s.server.Client().Transport
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method == http.MethodDelete {
			s.mu.Lock()
			s.revocationContexts = append(s.revocationContexts, request.Context())
			s.mu.Unlock()
		}
		return base.RoundTrip(request)
	})
	return github.NewClient(github.WithAPIHost(apiHost), github.WithTransport(transport))
}

// revocationContext は、GitHub Client が最初の失効の要求に付けた ctx を返す。
func (s *gitHubStub) revocationContext(t *testing.T) context.Context {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.revocationContexts) == 0 {
		t.Fatal("GitHub Client did not try to send a revocation request")
	}
	return s.revocationContexts[0]
}

// received は、経路が受け取った要求の Authorization を返す。
func (s *gitHubStub) received(pattern string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.authorizationHeaders[pattern]
}

// receivedInOrder は、すべての経路が受け取った要求を、受け取った順に経路と Authorization の組で返す。
func (s *gitHubStub) receivedInOrder() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func assertNoRequests(t *testing.T, stub *gitHubStub, patterns ...string) {
	t.Helper()
	for _, pattern := range patterns {
		if n := len(stub.received(pattern)); n != 0 {
			t.Errorf("%s received %d requests, want 0", pattern, n)
		}
	}
}

func respond(status int, gitHubRequestID, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-GitHub-Request-Id", gitHubRequestID)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// repositoryPolicyFile は、記録した Contents API のファイルの応答の形で、repo の文書を返す本文である。
func repositoryPolicyFile(t *testing.T, repo string) string {
	t.Helper()
	return repositoryPolicyFileOf(t, documentOf(repo))
}

// repositoryPolicyFileOf は、記録した Contents API のファイルの応答の形で、document を返す本文である。
func repositoryPolicyFileOf(t *testing.T, document string) string {
	t.Helper()
	return marshal(t, map[string]any{
		"type":     "file",
		"encoding": "base64",
		"size":     len(document),
		"name":     "gates.yaml",
		"path":     "gates.yaml",
		"content":  base64.StdEncoding.EncodeToString([]byte(document)),
	})
}

// documentOf は、どの対象の文書かを見分けられるリポジトリポリシーの文書である。
func documentOf(repo string) string {
	return "version: v1alpha1\npolicy: []\n# " + documentMarker + " " + repo + "\n"
}

// allowingDocumentOf は、Caller（example-repo）の contents:read を許す、どの対象の文書かを見分けられるリポジトリポリシーの文書である。
func allowingDocumentOf(repo string) string {
	return fmt.Sprintf("version: v1alpha1\npolicy:\n  - claims:\n      repository_id: \"%d\"\n      repository: %s/example-repo\n    permissions:\n      contents: read\n# %s %s\n", repositoryIDA, allowedOwnerName, documentMarker, repo)
}

// issuanceByKind は、発行の経路で、要求の本文が single_file の権限を含めば policyRead を、含まなければ token を呼ぶハンドラである。
// リポジトリポリシーを適用するデプロイでは、ポリシー読み取りトークンと利用者に返すトークンの発行が同じ経路に届くため、本文で見分ける。
func issuanceByKind(policyRead, token http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if bytes.Contains(body, []byte(`"single_file"`)) {
			policyRead(w, r)
			return
		}
		token(w, r)
	}
}

// unverifiedIssuance は、トークン文字列を持ち、repository_selection が all のため照合に失敗する発行応答を返す経路である。
func unverifiedIssuance(t *testing.T) map[string]http.HandlerFunc {
	t.Helper()
	response := recordedIssuance()
	response["repository_selection"] = "all"
	return map[string]http.HandlerFunc{issuancePath: respond(http.StatusCreated, requestID, marshal(t, response))}
}

// enforcedRoutes は、リポジトリポリシーを適用するデプロイの発行処理が成功する経路である。
// 発行の経路は、ポリシー読み取りトークンと利用者に返すトークンの発行応答を出し分け、取得の経路は、Caller を許す対象ごとの文書を返す。
func enforcedRoutes(t *testing.T) map[string]http.HandlerFunc {
	t.Helper()
	return map[string]http.HandlerFunc{
		issuancePath: issuanceByKind(respond(http.StatusCreated, requestID, marshal(t, policyReadIssuanceWithMarker())), respond(http.StatusCreated, requestID, marshal(t, recordedIssuance()))),
		repositoryPolicyPath: func(w http.ResponseWriter, r *http.Request) {
			respond(http.StatusOK, requestID, repositoryPolicyFileOf(t, allowingDocumentOf(r.PathValue("repo"))))(w, r)
		},
	}
}

// policyReadIssuanceWithMarker は、トークンを利用者に返すトークンと見分けられる目印にした、ポリシー読み取りトークンの発行応答の形である。
func policyReadIssuanceWithMarker() map[string]any {
	response := recordedPolicyReadIssuance()
	response["token"] = policyReadTokenMarker
	return response
}
