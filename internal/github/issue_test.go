package github_test

import (
	"context"
	"encoding/json/v2"
	"io"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/permission"
)

const (
	// issuanceSizeLimit と issuanceTimeout は Lambda Design の GitHub Client と Call Time Budget が定める値である。
	issuanceSizeLimit = 16 * 1024 * 1024
	issuanceTimeout   = 10 * time.Second
)

var allFields = []string{"token", "expires_at", "permissions", "repository_selection", "repositories"}

// 本文の permissions が発行許可の Permissions の組だけを持つことを、複数の権限と読み取り以外の水準で確かめる。
//
//trace:checks AC-ISSUANCE-002 AC-ISSUANCE-003 AC-ISSUANCE-010
func TestIssue_SendsExplicitRepositoriesAndPermissions(t *testing.T) {
	granted := map[string]string{"contents": "write", "pull_requests": "read"}
	var body atomic.Pointer[string]
	stub := newAPIStub(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s := string(b)
		body.Store(&s)
		respondIssuance(marshal(t, recordedIssuance()))(w, r)
	})

	if _, err := stub.client(t).Issue(t.Context(), github.NewAppJWT(appJWTValue), tokenGrant(t, granted)); err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	req := stub.request.Load()
	if want := "/app/installations/" + strconv.Itoa(recordedInstallationID) + "/access_tokens"; req.Method != http.MethodPost || req.URL.Path != want {
		t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, want)
	}
	if got := req.Header.Values("Content-Type"); !slices.Equal(got, []string{"application/json"}) {
		t.Errorf("request header Content-Type = %q, want [\"application/json\"]", got)
	}
	var got struct {
		Repositories []string          `json:"repositories"`
		Permissions  map[string]string `json:"permissions"`
	}
	// 未知のキーを拒否し、発行許可にない値を本文に足していないことも確かめる
	if err := json.Unmarshal([]byte(*body.Load()), &got, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("request body %q is not the issuance request: %v", *body.Load(), err)
	}
	if want := []string{"repo-b", "Example-Repo"}; !slices.Equal(got.Repositories, want) {
		t.Errorf("request repositories = %q, want %q", got.Repositories, want)
	}
	if !maps.Equal(got.Permissions, granted) {
		t.Errorf("request permissions = %v, want %v", got.Permissions, granted)
	}
}

func TestIssue_SendsRequiredHeaders(t *testing.T) {
	sent := sentIssuanceRequest(t)
	wantHeader := map[string]string{
		"Authorization":        "Bearer " + appJWTValue,
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2026-03-10",
		"User-Agent":           "gates",
	}
	for name, want := range wantHeader {
		if got := sent.Header.Values(name); len(got) != 1 || got[0] != want {
			t.Errorf("request header %s = %q, want [%q]", name, got, want)
		}
	}
}

func TestIssue_SendsToGitHubAPIHost(t *testing.T) {
	want := "https://api.github.com/app/installations/" + strconv.Itoa(recordedInstallationID) + "/access_tokens"
	if got := sentIssuanceRequest(t).URL.String(); got != want {
		t.Errorf("request URL = %q, want %q", got, want)
	}
}

func TestIssue_WaitsAtMostIssuanceTimeout(t *testing.T) {
	deadline, ok := sentIssuanceRequest(t).Context().Deadline()
	if !ok {
		t.Fatal("request has no deadline")
	}
	if remaining := time.Until(deadline); remaining > issuanceTimeout || remaining < issuanceTimeout/2 {
		t.Errorf("remaining time until the deadline = %v, want about %v", remaining, issuanceTimeout)
	}
}

func TestIssue_ReadsRecordedResponse(t *testing.T) {
	got := issueBody(t, marshal(t, recordedIssuance()))

	assertReadFields(t, got)
	if got.GitHubRequestID().String() != requestID {
		t.Errorf("GitHubRequestID() = %q, want %q", got.GitHubRequestID(), requestID)
	}
	if expiresAt, _ := got.ExpiresAt(); !expiresAt.Equal(time.Date(2026, 11, 3, 12, 18, 48, 0, time.UTC)) {
		t.Errorf("ExpiresAt() = %v, want 2026-11-03T12:18:48Z", expiresAt)
	}
	permissions, _ := got.EffectivePermissions()
	if want, _ := permission.NewPermissions(map[string]string{"contents": "read", "metadata": "read"}); !permissions.Equal(want) {
		t.Error("EffectivePermissions() is not {contents:read, metadata:read}")
	}
	if selection, _ := got.RepositorySelection(); selection != issuance.RepositorySelectionSelected {
		t.Errorf("RepositorySelection() = %q, want %q", selection, issuance.RepositorySelectionSelected)
	}
	repositories, _ := got.EffectiveRepositories()
	var gotRepositories []string
	for _, r := range repositories {
		gotRepositories = append(gotRepositories, strconv.FormatInt(r.RepositoryID(), 10)+" "+strconv.FormatInt(r.OwnerID(), 10)+" "+r.FullName().String())
	}
	wantRepositories := []string{"1234567890 583231 octocat/example-repo", "1234567891 583231 octocat/repo-b"}
	if !slices.Equal(gotRepositories, wantRepositories) {
		t.Errorf("EffectiveRepositories() = %v, want %v", gotRepositories, wantRepositories)
	}
}

// single_file を含む要求の発行応答には、調査記録のとおり 3 つのキーが加わる。発行結果に写さないキーで読み取りが失敗しないことを確かめる。
func TestIssue_ReadsResponseWithSingleFileKeys(t *testing.T) {
	body := recordedIssuance()
	body["permissions"] = map[string]any{"single_file": "read", "metadata": "read"}
	body["single_file"] = "README.md"
	body["has_multiple_single_files"] = false
	body["single_file_paths"] = []any{"README.md"}

	assertReadFields(t, issueBody(t, marshal(t, body)))
}

func TestIssue_ReadsEachFieldIndependently(t *testing.T) {
	type change func(body map[string]any)
	set := func(field string, value any) change { return func(body map[string]any) { body[field] = value } }
	drop := func(field string) change { return func(body map[string]any) { delete(body, field) } }
	setRepository := func(key string, value any) change {
		return func(body map[string]any) { body["repositories"].([]any)[1].(map[string]any)[key] = value }
	}
	dropRepository := func(key string) change {
		return func(body map[string]any) { delete(body["repositories"].([]any)[1].(map[string]any), key) }
	}

	tests := []struct {
		name       string
		change     change
		unreadable string
	}{
		{name: "missing token", change: drop("token"), unreadable: "token"},
		{name: "null token", change: set("token", nil), unreadable: "token"},
		{name: "number token", change: set("token", 1), unreadable: "token"},
		{name: "empty token", change: set("token", ""), unreadable: "token"},
		{name: "missing expires_at", change: drop("expires_at"), unreadable: "expires_at"},
		{name: "null expires_at", change: set("expires_at", nil), unreadable: "expires_at"},
		{name: "non time expires_at", change: set("expires_at", "2026-11-03 12:18:48"), unreadable: "expires_at"},
		{name: "missing permissions", change: drop("permissions"), unreadable: "permissions"},
		{name: "null permissions", change: set("permissions", nil), unreadable: "permissions"},
		{name: "array permissions", change: set("permissions", []any{"contents"}), unreadable: "permissions"},
		{name: "empty permissions", change: set("permissions", map[string]any{}), unreadable: "permissions"},
		// Request and Response の権限名と水準の文字種に合わない権限名
		{name: "malformed permission name", change: set("permissions", map[string]any{"Contents": "read"}), unreadable: "permissions"},
		{name: "missing repository_selection", change: drop("repository_selection"), unreadable: "repository_selection"},
		{name: "null repository_selection", change: set("repository_selection", nil), unreadable: "repository_selection"},
		{name: "number repository_selection", change: set("repository_selection", 1), unreadable: "repository_selection"},
		{name: "missing repositories", change: drop("repositories"), unreadable: "repositories"},
		{name: "null repositories", change: set("repositories", nil), unreadable: "repositories"},
		{name: "object repositories", change: set("repositories", map[string]any{}), unreadable: "repositories"},
		{name: "null repository", change: func(body map[string]any) { body["repositories"].([]any)[1] = nil }, unreadable: "repositories"},
		{name: "missing repository id", change: dropRepository("id"), unreadable: "repositories"},
		{name: "string repository id", change: setRepository("id", "1234567891"), unreadable: "repositories"},
		{name: "missing owner", change: dropRepository("owner"), unreadable: "repositories"},
		{name: "null owner", change: setRepository("owner", nil), unreadable: "repositories"},
		{name: "missing owner id", change: setRepository("owner", map[string]any{"login": "octocat"}), unreadable: "repositories"},
		{name: "missing full_name", change: dropRepository("full_name"), unreadable: "repositories"},
		{name: "full_name with two slashes", change: setRepository("full_name", "octocat/repo/b"), unreadable: "repositories"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" leaves only "+tt.unreadable+" unread", func(t *testing.T) {
			body := recordedIssuance()
			tt.change(body)

			assertReadFields(t, issueBody(t, marshal(t, body)), tt.unreadable)
		})
	}
}

func TestIssue_UninterpretableBodyHasNoToken(t *testing.T) {
	tests := []struct {
		name string
		body func(t *testing.T) string
	}{
		{name: "non JSON body", body: func(*testing.T) string { return `<html>{"token":"` + tokenMarker + `"}` }},
		{name: "array body", body: func(t *testing.T) string { return "[" + marshal(t, recordedIssuance()) + "]" }},
		{name: "duplicate token", body: func(t *testing.T) string {
			return `{"token":"ghs_other",` + strings.TrimPrefix(marshal(t, recordedIssuance()), "{")
		}},
		// encoding/json/v2 は、発行結果に写さないフィールドの中の重複も本文全体の誤りにする
		{name: "duplicate name inside an unread field", body: func(t *testing.T) string {
			return `{"other":{"a":1,"a":2},` + strings.TrimPrefix(marshal(t, recordedIssuance()), "{")
		}},
		{name: "invalid UTF-8 inside an unread field", body: func(t *testing.T) string {
			return `{"other":"\ud800",` + strings.TrimPrefix(marshal(t, recordedIssuance()), "{")
		}},
		{name: "body over the limit", body: func(t *testing.T) string {
			return padded(marshal(t, recordedIssuance()), issuanceSizeLimit+1)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" reads no field but keeps the request id", func(t *testing.T) {
			got := issueBody(t, tt.body(t))

			assertReadFields(t, got, allFields...)
			if got.GitHubRequestID().String() != requestID {
				t.Errorf("GitHubRequestID() = %q, want %q", got.GitHubRequestID(), requestID)
			}
		})
	}
}

func TestIssue_BodyAtTheLimitIsRead(t *testing.T) {
	assertReadFields(t, issueBody(t, padded(marshal(t, recordedIssuance()), issuanceSizeLimit)))
}

//trace:checks AC-AUTHZ-003 AC-AUTHZ-006 AC-AUTHZ-008 AC-OPS-003 AC-OPS-008
func TestIssue_StatusFailure(t *testing.T) {
	tests := []struct {
		name   string
		status int
		header map[string]string
		want   failure.Kind
	}{
		{name: "status 422", status: 422, want: failure.KindGitHubIssuanceRejected},
		{name: "status 200", status: 200, want: failure.KindInstallationUnavailable},
		{name: "status 401", status: 401, want: failure.KindInstallationUnavailable},
		{name: "status 404", status: 404, want: failure.KindInstallationUnavailable},
		{name: "status 403 without rate limit headers", status: 403, want: failure.KindInstallationUnavailable},
		{name: "status 403 with exhausted rate limit", status: 403, header: map[string]string{"X-Ratelimit-Remaining": "0"}, want: failure.KindTransientFailure},
		{name: "status 429", status: 429, want: failure.KindTransientFailure},
		{name: "status 500", status: 500, want: failure.KindTransientFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns "+kindNotations[tt.want], func(t *testing.T) {
			// 201 以外の応答の本文にトークンがあっても読まない
			handler := func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-GitHub-Request-Id", requestID)
				for name, value := range tt.header {
					w.Header().Set(name, value)
				}
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, `{"token":"`+tokenMarker+`","message":"`+responseMarker+`"}`)
			}

			got, err := issue(t, newAPIStub(t, handler).client(t))

			assertIssueFailed(t, got, err, tt.want)
			if want := kindNotations[tt.want] + ": status " + strconv.Itoa(tt.status) + ", " + labeledRequestID; err.Error() != want {
				t.Errorf("error message = %q, want %q", err.Error(), want)
			}
		})
	}
}

//trace:checks AC-QUALITY-001 AC-ISSUANCE-006
func TestIssue_CommunicationFailureReturnsTransientFailure(t *testing.T) {
	closeConnection := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("Hijack returned error: %v", err)
			return
		}
		_ = conn.Close()
	}
	partialBody := `{"token":"` + tokenMarker + `","message":"` + responseMarker
	truncateBody := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, partialBody)
	}
	// net/http のサーバーは、要求の本文を読み切るまで切断を検知せず、r.Context() を終わらせない
	waitForCancel := func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}
	// 発行 API が 201 とトークンまでを返した後、本文の残りを返さないまま期限が来る
	waitForCancelInBody := func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, partialBody)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}

	// 応答のヘッダーに request ID がないため、本文を読めない失敗は空の request ID を書く
	const (
		requestFailed    = "transient failure: request failed"
		bodyCannotBeRead = `transient failure: response body cannot be read, github request id ""`
	)
	tests := []struct {
		name    string
		handler http.HandlerFunc
		reason  string
	}{
		{name: "connection closed before the response", handler: closeConnection, reason: requestFailed},
		{name: "connection closed while reading the body", handler: truncateBody, reason: bodyCannotBeRead},
		{name: "deadline exceeded after the request is sent", handler: waitForCancel, reason: requestFailed},
		{name: "deadline exceeded while reading the body", handler: waitForCancelInBody, reason: bodyCannotBeRead},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns transient failure", func(t *testing.T) {
			client := newAPIStub(t, tt.handler).client(t)
			ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
			defer cancel()

			got, err := client.Issue(ctx, github.NewAppJWT(appJWTValue), tokenGrant(t, contentsRead))

			assertIssueFailed(t, got, err, failure.KindTransientFailure)
			if err.Error() != tt.reason {
				t.Errorf("error message = %q, want %q", err.Error(), tt.reason)
			}
		})
	}
}

func TestIssue_DoesNotFollowRedirect(t *testing.T) {
	const redirectPath = "/redirected"
	body := marshal(t, recordedIssuance())
	// 転送先は同じサーバーにあり、従えば発行応答を取得できる
	var redirected atomic.Int32
	stub := newAPIStub(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == redirectPath {
			redirected.Add(1)
			respondIssuance(body)(w, r)
			return
		}
		w.Header().Set("X-GitHub-Request-Id", requestID)
		http.Redirect(w, r, redirectPath, http.StatusTemporaryRedirect)
	})

	got, err := issue(t, stub.client(t))

	assertIssueFailed(t, got, err, failure.KindInstallationUnavailable)
	if n := redirected.Load(); n != 0 {
		t.Errorf("redirect target received %d requests, want 0", n)
	}
}

func TestIssue_ZeroTokenGrantPanicsWithoutRequest(t *testing.T) {
	stub := newAPIStub(t, respondIssuance(marshal(t, recordedIssuance())))
	client := stub.client(t)
	defer func() {
		if recover() == nil {
			t.Error("Issue did not panic for the zero TokenGrant")
		}
		if stub.request.Load() != nil {
			t.Error("Issue sent a request for the zero TokenGrant")
		}
	}()

	_, _ = client.Issue(t.Context(), github.NewAppJWT(appJWTValue), authz.TokenGrant{})
}

// assertReadFields は、unreadable に挙げた項目だけを読み取れなかったことを確かめる。
func assertReadFields(t *testing.T, result issuance.Result, unreadable ...string) {
	t.Helper()
	for field, read := range readFields(result) {
		if want := !slices.Contains(unreadable, field); read != want {
			t.Errorf("field %s read = %t, want %t", field, read, want)
		}
	}
}

// readFields は、発行結果の項目ごとに、応答から読み取れたかを返す。
func readFields(result issuance.Result) map[string]bool {
	_, token := result.Token()
	_, expiresAt := result.ExpiresAt()
	_, permissions := result.EffectivePermissions()
	_, selection := result.RepositorySelection()
	_, repositories := result.EffectiveRepositories()
	return map[string]bool{
		"token":                token,
		"expires_at":           expiresAt,
		"permissions":          permissions,
		"repository_selection": selection,
		"repositories":         repositories,
	}
}

// sentIssuanceRequest は、既定の API Host のまま Issue を呼び、外へ送らずに受け取った要求を返す。
func sentIssuanceRequest(t *testing.T) *http.Request {
	t.Helper()
	var sent *http.Request
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		sent = request
		return &http.Response{
			StatusCode: http.StatusCreated,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(marshal(t, recordedIssuance()))),
		}, nil
	})
	if _, err := issue(t, github.NewClient(github.WithTransport(transport))); err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}
	return sent
}

// assertIssueFailed は失敗の種別と、発行結果にトークンがなく、エラー文言に GitHub App JWT、トークン、応答本文が入らないことを確かめる。
func assertIssueFailed(t *testing.T, got issuance.Result, err error, want failure.Kind) {
	t.Helper()
	if !hasKind(err, want) {
		t.Fatalf("Issue error = %v, want %s", err, kindNotations[want])
	}
	assertReadFields(t, got, allFields...)
	for _, value := range []string{appJWTValue, tokenMarker, responseMarker} {
		if strings.Contains(err.Error(), value) {
			t.Errorf("error message %q contains %q", err.Error(), value)
		}
	}
}

// ポリシー読み取りトークンの要求本文が、ポリシー読み取り許可の対象と single_file:read だけを持つことを確かめる。
//
//trace:checks AC-ISSUANCE-011
func TestIssuePolicyReadToken_SendsRepositoriesAndSingleFileRead(t *testing.T) {
	var body atomic.Pointer[string]
	stub := newAPIStub(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s := string(b)
		body.Store(&s)
		respondIssuance(marshal(t, recordedPolicyReadIssuance()))(w, r)
	})

	if _, err := issuePolicyReadToken(t, stub.client(t)); err != nil {
		t.Fatalf("IssuePolicyReadToken returned error: %v", err)
	}

	req := stub.request.Load()
	if want := "/app/installations/" + strconv.Itoa(recordedInstallationID) + "/access_tokens"; req.Method != http.MethodPost || req.URL.Path != want {
		t.Errorf("request = %s %s, want POST %s", req.Method, req.URL.Path, want)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer "+appJWTValue {
		t.Errorf("request header Authorization = %q, want the GitHub App JWT", got)
	}
	if want := `{"repositories":["repo-b","Example-Repo"],"permissions":{"single_file":"read"}}`; *body.Load() != want {
		t.Errorf("request body = %s, want %s", *body.Load(), want)
	}
}

func TestIssuePolicyReadToken_ReadsRecordedResponse(t *testing.T) {
	got := issuePolicyReadTokenBody(t, marshal(t, recordedPolicyReadIssuance()))

	// 利用者に返すトークンとしては読まない
	assertReadFields(t, got, "token")
	if _, ok := got.PolicyReadToken(); !ok {
		t.Error("PolicyReadToken() was not read")
	}
	paths, ok := got.ReadableFilePaths()
	if !ok || !slices.Equal(paths, []string{"gates.yaml"}) {
		t.Errorf("ReadableFilePaths() = %q, %t, want [gates.yaml], true", paths, ok)
	}
	if got.GitHubRequestID().String() != requestID {
		t.Errorf("GitHubRequestID() = %q, want %q", got.GitHubRequestID(), requestID)
	}
}

func TestIssue_DoesNotReadPolicyReadTokenOrReadableFilePaths(t *testing.T) {
	got := issueBody(t, marshal(t, recordedPolicyReadIssuance()))

	assertReadFields(t, got)
	if _, ok := got.PolicyReadToken(); ok {
		t.Error("PolicyReadToken() was read from the issuance for the token returned to the user")
	}
	if _, ok := got.ReadableFilePaths(); ok {
		t.Error("ReadableFilePaths() was read from the issuance for the token returned to the user")
	}
}

func TestIssuePolicyReadToken_ReadableFilePaths(t *testing.T) {
	tests := []struct {
		name     string
		paths    any
		drop     bool
		want     []string
		wantRead bool
	}{
		{name: "two paths are read", paths: []any{"gates.yaml", "README.md"}, want: []string{"gates.yaml", "README.md"}, wantRead: true},
		{name: "empty array is read", paths: []any{}, want: []string{}, wantRead: true},
		{name: "missing key is unreadable", drop: true},
		{name: "null is unreadable", paths: nil},
		{name: "string is unreadable", paths: "gates.yaml"},
		{name: "array with a number is unreadable", paths: []any{"gates.yaml", 1}},
		{name: "array with null is unreadable", paths: []any{"gates.yaml", nil}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := recordedPolicyReadIssuance()
			body["single_file_paths"] = tt.paths
			if tt.drop {
				delete(body, "single_file_paths")
			}

			got := issuePolicyReadTokenBody(t, marshal(t, body))

			paths, ok := got.ReadableFilePaths()
			if ok != tt.wantRead || !slices.Equal(paths, tt.want) {
				t.Errorf("ReadableFilePaths() = %q, %t, want %q, %t", paths, ok, tt.want, tt.wantRead)
			}
			// 読めるファイルのパスを読めなくても、トークンは読み取る
			if _, ok := got.PolicyReadToken(); !ok {
				t.Error("PolicyReadToken() was not read")
			}
		})
	}
}

// 空文字列は失効 API の認証に使えないため、利用者に返すトークンと同じくポリシー読み取りトークンとしても読まない。
func TestIssuePolicyReadToken_EmptyTokenIsUnreadable(t *testing.T) {
	body := recordedPolicyReadIssuance()
	body["token"] = ""

	if _, ok := issuePolicyReadTokenBody(t, marshal(t, body)).PolicyReadToken(); ok {
		t.Error("PolicyReadToken() was read from an empty token")
	}
}

func TestIssuePolicyReadToken_UninterpretableBodyHasNoToken(t *testing.T) {
	body := marshal(t, recordedPolicyReadIssuance())
	got := issuePolicyReadTokenBody(t, body[:len(body)-1])

	if _, ok := got.PolicyReadToken(); ok {
		t.Error("PolicyReadToken() was read from a body that is not JSON")
	}
	if _, ok := got.ReadableFilePaths(); ok {
		t.Error("ReadableFilePaths() was read from a body that is not JSON")
	}
}

// ポリシー読み取りトークンの発行の失敗は、利用者に返すトークンの発行と同じ分類になる。
//
//trace:checks AC-QUALITY-001
func TestIssuePolicyReadToken_StatusFailure(t *testing.T) {
	tests := []struct {
		status int
		want   failure.Kind
	}{
		{status: 422, want: failure.KindGitHubIssuanceRejected},
		{status: 401, want: failure.KindInstallationUnavailable},
		{status: 500, want: failure.KindTransientFailure},
	}
	for _, tt := range tests {
		t.Run("status "+strconv.Itoa(tt.status)+" returns "+kindNotations[tt.want], func(t *testing.T) {
			handler := func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-GitHub-Request-Id", requestID)
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, `{"token":"`+tokenMarker+`","message":"`+responseMarker+`"}`)
			}

			got, err := issuePolicyReadToken(t, newAPIStub(t, handler).client(t))

			assertIssueFailed(t, got, err, tt.want)
			if _, ok := got.PolicyReadToken(); ok {
				t.Error("PolicyReadToken() was read from a failed response")
			}
		})
	}
}

func TestIssuePolicyReadToken_ZeroPolicyReadGrantPanicsWithoutRequest(t *testing.T) {
	stub := newAPIStub(t, respondIssuance(marshal(t, recordedPolicyReadIssuance())))
	client := stub.client(t)
	defer func() {
		if recover() == nil {
			t.Error("IssuePolicyReadToken did not panic for the zero PolicyReadGrant")
		}
		if stub.request.Load() != nil {
			t.Error("IssuePolicyReadToken sent a request for the zero PolicyReadGrant")
		}
	}()

	_, _ = client.IssuePolicyReadToken(t.Context(), github.NewAppJWT(appJWTValue), authz.PolicyReadGrant{})
}
