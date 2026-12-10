package appsession

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/revocation"
)

// ポリシー読み取りトークンを発行し、照合し、対象を順に取得し、失効させる。
// 各段階の要求の資格情報と、取得の結果と Repository ID の対応を確かめる。
//
//trace:checks AC-ISSUANCE-011
func TestSession_ReadRepositoryPolicies_ReadsAllTargets(t *testing.T) {
	stub := newGitHubStub(t, policyReadIssuance(t))

	got, outcome, err := readPoliciesFrom(t.Context(), t, stub)

	if err != nil {
		t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
	}
	if outcome != revocation.Succeeded {
		t.Errorf("outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	// 要求の対象の順に、要求の表記で、照合済みの実効対象の Repository ID と、取得した文書を読んだ状態を持つ
	want := []authz.RepositoryPolicyReading{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/repo-b"), mustRepositoryID(t, repositoryIDB), policydocument.ReadRepositoryPolicy(repositorypolicy.Document(documentOf("repo-b")))),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/Example-Repo"), mustRepositoryID(t, repositoryIDA), policydocument.ReadRepositoryPolicy(repositorypolicy.Document(documentOf("Example-Repo")))),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readings = %+v, want %+v", got, want)
	}
	wantAuthorizations := map[string][]string{
		issuancePath:         {"Bearer " + appJWTMarker},
		repositoryPolicyPath: {"Bearer " + tokenMarker, "Bearer " + tokenMarker},
		revocationPath:       {"Bearer " + tokenMarker},
	}
	for pattern, want := range wantAuthorizations {
		if got := stub.received(pattern); !reflect.DeepEqual(got, want) {
			t.Errorf("%s received Authorization %q, want %q", pattern, got, want)
		}
	}
}

// 取得の結果は、Starter に渡した読み方で、ポリシー読み取りトークンの失効を試みた後に状態にする。
func TestSession_ReadRepositoryPolicies_ReadsFetchResultsWithGivenReadingAfterRevocation(t *testing.T) {
	stub := newGitHubStub(t, policyReadIssuance(t))
	var read []repositorypolicy.FetchResult
	var revocationsAtRead []int
	reading := func(fetchResult repositorypolicy.FetchResult) repositorypolicy.State {
		read = append(read, fetchResult)
		revocationsAtRead = append(revocationsAtRead, len(stub.received(revocationPath)))
		// 書式の読み取りが文書から返さない状態にし、渡した読み方の結果であることを見分ける
		return repositorypolicy.PolicyTooLarge()
	}
	starter := NewStarter(&signerStub{}, stub.client(t), reading, func() time.Time { return now })

	got, _, err := startAppSessionOf(t.Context(), t, starter, noProtectedRepositories(t)).ReadRepositoryPolicies(t.Context(), policyReadGrant(t))

	if err != nil {
		t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
	}
	want := []authz.RepositoryPolicyReading{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/repo-b"), mustRepositoryID(t, repositoryIDB), repositorypolicy.PolicyTooLarge()),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/Example-Repo"), mustRepositoryID(t, repositoryIDA), repositorypolicy.PolicyTooLarge()),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readings = %+v, want %+v", got, want)
	}
	wantRead := []repositorypolicy.FetchResult{repositorypolicy.Document(documentOf("repo-b")), repositorypolicy.Document(documentOf("Example-Repo"))}
	if !reflect.DeepEqual(read, wantRead) {
		t.Errorf("read fetch results = %+v, want %+v", read, wantRead)
	}
	if want := []int{1, 1}; !reflect.DeepEqual(revocationsAtRead, want) {
		t.Errorf("revocation requests at each reading = %v, want %v", revocationsAtRead, want)
	}
}

// リポジトリポリシーがないことは取得の失敗ではなく、残りの対象の取得を続ける。
func TestSession_ReadRepositoryPolicies_ContinuesAfterNotFound(t *testing.T) {
	handlers := policyReadIssuance(t)
	handlers[repositoryPolicyPath] = func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("repo") == "repo-b" {
			respond(http.StatusNotFound, requestID, responseMarker)(w, r)
			return
		}
		respond(http.StatusOK, requestID, repositoryPolicyFile(t, r.PathValue("repo")))(w, r)
	}

	got, _, err := readPoliciesFrom(t.Context(), t, newGitHubStub(t, handlers))

	if err != nil {
		t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
	}
	want := []authz.RepositoryPolicyReading{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/repo-b"), mustRepositoryID(t, repositoryIDB), repositorypolicy.PolicyNotFound()),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/Example-Repo"), mustRepositoryID(t, repositoryIDA), policydocument.ReadRepositoryPolicy(repositorypolicy.Document(documentOf("Example-Repo")))),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("readings = %+v, want %+v", got, want)
	}
}

// 発行 API の失敗はトークン文字列を持たないため、失効を試みず、取得もしない。
//
//trace:checks AC-QUALITY-001
func TestSession_ReadRepositoryPolicies_IssuanceFailureDoesNotRevoke(t *testing.T) {
	tests := []struct {
		status int
		want   failure.Kind
		reason string
	}{
		{status: http.StatusUnprocessableEntity, want: failure.KindGitHubIssuanceRejected, reason: "issue policy read token: github issuance rejected: status 422, " + labeledRequestID},
		{status: http.StatusInternalServerError, want: failure.KindTransientFailure, reason: "issue policy read token: transient failure: status 500, " + labeledRequestID},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("status %d returns %s", tt.status, tt.reason), func(t *testing.T) {
			body := `{"token":"` + tokenMarker + `","message":"` + responseMarker + `"}`
			stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: respond(tt.status, requestID, body)})

			got, outcome, err := readPoliciesFrom(t.Context(), t, stub)

			if !hasKind(err, tt.want) {
				t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, tt.want)
			}
			if err.Error() != tt.reason {
				t.Errorf("error message = %q, want %q", err.Error(), tt.reason)
			}
			if outcome != revocation.NotAttempted {
				t.Errorf("outcome = %v, want %v", outcome, revocation.NotAttempted)
			}
			if got != nil {
				t.Errorf("readings = %+v, want nil", got)
			}
			assertNoRequests(t, stub, repositoryPolicyPath, revocationPath)
			assertHidesValues(t, err)
		})
	}
}

// 照合を通らないポリシー読み取りトークンでは取得せず、失効を試みる。
// 照合失敗は利用者に返すトークンの照合失敗と同じ種別で、発行と照合の操作と同じく *VerificationFailure で返す。
//
//trace:checks AC-ISSUANCE-011
func TestSession_ReadRepositoryPolicies_VerificationFailureRevokesWithoutFetching(t *testing.T) {
	response := recordedPolicyReadIssuance()
	response["single_file_paths"] = []any{"README.md"}
	stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: respond(http.StatusCreated, requestID, marshal(t, response))})

	got, outcome, err := readPoliciesFrom(t.Context(), t, stub)

	if !hasKind(err, failure.KindVerificationFailure) {
		t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, "verification failure")
	}
	// 利用者に返すトークンを発行していないため、その失効を試みなかったことを持つ
	verification, ok := errors.AsType[*VerificationFailure](err)
	if !ok {
		t.Fatalf("ReadRepositoryPolicies error = %v, want *VerificationFailure", err)
	}
	if verification.RevocationOutcome() != revocation.NotAttempted {
		t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), revocation.NotAttempted)
	}
	if want := "issue policy read token: verification failure: single_file_paths are not only the repository policy path, " + labeledRequestID; err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
	if outcome != revocation.Succeeded {
		t.Errorf("outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	if got != nil {
		t.Errorf("readings = %+v, want nil", got)
	}
	assertNoRequests(t, stub, repositoryPolicyPath)
	if got := stub.received(revocationPath); !reflect.DeepEqual(got, []string{"Bearer " + tokenMarker}) {
		t.Errorf("revocation received Authorization %q, want [%q]", got, "Bearer "+tokenMarker)
	}
	assertHidesValues(t, err)
}

func TestSession_ReadRepositoryPolicies_UnreadableTokenIsNotRevoked(t *testing.T) {
	stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: respond(http.StatusCreated, requestID, "not json "+responseMarker)})

	_, outcome, err := readPoliciesFrom(t.Context(), t, stub)

	if !hasKind(err, failure.KindVerificationFailure) {
		t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, "verification failure")
	}
	if outcome != revocation.NotAttempted {
		t.Errorf("outcome = %v, want %v", outcome, revocation.NotAttempted)
	}
	assertNoRequests(t, stub, repositoryPolicyPath, revocationPath)
}

// 取得の失敗は、残りの対象を取得せずに失効を試みてから、取得の失敗の種別で返す。
//
//trace:checks AC-QUALITY-001 AC-ISSUANCE-011
func TestSession_ReadRepositoryPolicies_FetchFailureStopsAndRevokes(t *testing.T) {
	tests := []struct {
		name     string
		response http.HandlerFunc
		want     failure.Kind
		reason   string
	}{
		{name: "status 500 returns transient failure", response: respond(http.StatusInternalServerError, requestID, responseMarker), want: failure.KindTransientFailure, reason: "fetch repository policy: repositories[0]: transient failure: status 500, " + labeledRequestID},
		{name: "status 403 without rate limit returns internal failure", response: respond(http.StatusForbidden, requestID, responseMarker), want: failure.KindInternalFailure, reason: "fetch repository policy: repositories[0]: internal failure: status 403, " + labeledRequestID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlers := policyReadIssuance(t)
			handlers[repositoryPolicyPath] = tt.response
			stub := newGitHubStub(t, handlers)

			got, outcome, err := readPoliciesFrom(t.Context(), t, stub)

			if !hasKind(err, tt.want) {
				t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, tt.want)
			}
			if err.Error() != tt.reason {
				t.Errorf("error message = %q, want %q", err.Error(), tt.reason)
			}
			if outcome != revocation.Succeeded {
				t.Errorf("outcome = %v, want %v", outcome, revocation.Succeeded)
			}
			if got != nil {
				t.Errorf("readings = %+v, want nil", got)
			}
			if n := len(stub.received(repositoryPolicyPath)); n != 1 {
				t.Errorf("repository policy fetch received %d requests, want 1", n)
			}
			if n := len(stub.received(revocationPath)); n != 1 {
				t.Errorf("revocation received %d requests, want 1", n)
			}
			assertHidesValues(t, err)
		})
	}
}

// 失効の失敗は取得の結果を変えず、失効の結果だけが失敗になる。段階が失敗で終わるときは、失効の失敗の理由を文言に添える。
func TestSession_ReadRepositoryPolicies_RevocationFailure(t *testing.T) {
	t.Run("after all targets are read the readings are returned with failed", func(t *testing.T) {
		handlers := policyReadIssuance(t)
		handlers[revocationPath] = respond(http.StatusInternalServerError, revocationRequestID, responseMarker)

		got, outcome, err := readPoliciesFrom(t.Context(), t, newGitHubStub(t, handlers))

		if err != nil {
			t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
		}
		if outcome != revocation.Failed {
			t.Errorf("outcome = %v, want %v", outcome, revocation.Failed)
		}
		if len(got) != 2 {
			t.Errorf("readings = %d, want 2", len(got))
		}
	})
	t.Run("after a fetch failure the reason is added to the fetch failure", func(t *testing.T) {
		handlers := policyReadIssuance(t)
		handlers[repositoryPolicyPath] = respond(http.StatusInternalServerError, requestID, responseMarker)
		handlers[revocationPath] = respond(http.StatusInternalServerError, revocationRequestID, responseMarker)

		_, outcome, err := readPoliciesFrom(t.Context(), t, newGitHubStub(t, handlers))

		if !hasKind(err, failure.KindTransientFailure) {
			t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, "transient failure")
		}
		if outcome != revocation.Failed {
			t.Errorf("outcome = %v, want %v", outcome, revocation.Failed)
		}
		if want := "fetch repository policy: repositories[0]: transient failure: status 500, " + labeledRequestID + `; revocation returned status 500, github request id "` + revocationRequestID + `"`; err.Error() != want {
			t.Errorf("error message = %q, want %q", err.Error(), want)
		}
		assertHidesValues(t, err)
	})
}

// 要求の ctx が取得の途中で中断されても、失効は要求の ctx の中断を引き継がずに試みる。
func TestSession_ReadRepositoryPolicies_RevokesAfterRequestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	handlers := policyReadIssuance(t)
	handlers[repositoryPolicyPath] = func(_ http.ResponseWriter, r *http.Request) {
		cancel()
		<-r.Context().Done()
	}
	stub := newGitHubStub(t, handlers)

	_, outcome, err := readPoliciesFrom(ctx, t, stub)

	if !hasKind(err, failure.KindTransientFailure) {
		t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, "transient failure")
	}
	if outcome != revocation.Succeeded {
		t.Errorf("outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	if n := len(stub.received(revocationPath)); n != 1 {
		t.Errorf("revocation received %d requests, want 1", n)
	}
}

// 失効は、要求の ctx の期限から応答を書くための 1 秒を除いた時刻で打ち切る。
func TestSession_ReadRepositoryPolicies_RevocationEndsOneSecondBeforeRequestDeadline(t *testing.T) {
	stub := newGitHubStub(t, policyReadIssuance(t))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	requestDeadline, _ := ctx.Deadline()

	if _, _, err := readPoliciesFrom(ctx, t, stub); err != nil {
		t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
	}

	got, ok := stub.revocationContext(t).Deadline()
	if want := requestDeadline.Add(-time.Second); !ok || !got.Equal(want) {
		t.Errorf("revocation request deadline = %v (set %v), want %v", got, ok, want)
	}
}

// panic で段階を抜ける場合も、抜ける前に失効を試みる。
//
//trace:checks AC-ISSUANCE-011
func TestSession_ReadRepositoryPolicies_RevokesWhenFetchPanics(t *testing.T) {
	stub := newGitHubStub(t, policyReadIssuance(t))
	apiHost, err := url.Parse(stub.server.URL)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	base := stub.server.Client().Transport
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		if request.Method == http.MethodGet && strings.Contains(request.URL.Path, "/contents/") {
			// 取得の途中で起き得る panic は、ゼロ値を前提の処理に渡した場合だけのため（Lambda Design の「Failure Handling」）、その経路で panic させる
			nonzero.Require(authz.PolicyReadGrant{})
		}
		return base.RoundTrip(request)
	})
	starter := NewStarter(&signerStub{}, github.NewClient(github.WithAPIHost(apiHost), github.WithTransport(transport)), policydocument.ReadRepositoryPolicy, func() time.Time { return now })
	defer func() {
		if recover() == nil {
			t.Error("ReadRepositoryPolicies did not panic")
		}
		if n := len(stub.received(revocationPath)); n != 1 {
			t.Errorf("revocation received %d requests, want 1", n)
		}
	}()

	_, _, _ = startAppSessionOf(t.Context(), t, starter, noProtectedRepositories(t)).ReadRepositoryPolicies(t.Context(), policyReadGrant(t))
}

// 取得の合計の予算は最初の取得から 15 秒で、使い切ったら残りの対象を取得せずに一時的な障害にする。
// 各取得は 4 秒かかるため、4 件目は 3 秒で打ち切られ、5 件目は送らない。
func TestSession_ReadRepositoryPolicies_StopsWhenFetchBudgetIsExhausted(t *testing.T) {
	names := []string{"repo-0", "repo-1", "repo-2", "repo-3", "repo-4"}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var fetchDeadlines []time.Time
		var revoked int
		transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
			switch request.Method {
			case http.MethodPost:
				return fakeResponse(http.StatusCreated, marshal(t, policyReadIssuanceOf(names))), nil
			case http.MethodDelete:
				revoked++
				return fakeResponse(http.StatusNoContent, ""), nil
			}
			deadline, _ := request.Context().Deadline()
			fetchDeadlines = append(fetchDeadlines, deadline)
			select {
			case <-time.After(4 * time.Second):
				return fakeResponse(http.StatusOK, repositoryPolicyFile(t, "repo")), nil
			case <-request.Context().Done():
				return nil, request.Context().Err()
			}
		})
		repositories := make([]string, 0, len(names))
		for _, name := range names {
			repositories = append(repositories, allowedOwnerName+"/"+name)
		}
		starter := NewStarter(&signerStub{}, github.NewClient(github.WithTransport(transport)), policydocument.ReadRepositoryPolicy, func() time.Time { return now })

		_, _, err := startAppSessionOf(t.Context(), t, starter, noProtectedRepositories(t)).ReadRepositoryPolicies(t.Context(), policyReadGrantOf(t, repositories))

		if !hasKind(err, failure.KindTransientFailure) {
			t.Fatalf("ReadRepositoryPolicies error = %v, want %v", err, "transient failure")
		}
		if want := "fetch repository policy: repositories[3]: transient failure: request failed"; err.Error() != want {
			t.Errorf("error message = %q, want %q", err.Error(), want)
		}
		want := []time.Time{start.Add(5 * time.Second), start.Add(9 * time.Second), start.Add(13 * time.Second), start.Add(15 * time.Second)}
		if !reflect.DeepEqual(fetchDeadlines, want) {
			t.Errorf("fetch deadlines = %v, want %v", fetchDeadlines, want)
		}
		if revoked != 1 {
			t.Errorf("revocation requests = %d, want 1", revoked)
		}
	})
}

// 段階の戻り値は資格情報を持たず、エラー文言は文書の内容を含まない。
//
//trace:checks AC-QUALITY-002 AC-ISSUANCE-011
func TestSession_ReadRepositoryPolicies_DoesNotExposeTokenOrDocument(t *testing.T) {
	got, _, _ := readPoliciesFrom(t.Context(), t, newGitHubStub(t, policyReadIssuance(t)))
	if output := fmt.Sprintf("%+v %#v", got, got); strings.Contains(output, tokenMarker) {
		t.Errorf("readings output %q contains the policy read token", output)
	}

	handlers := policyReadIssuance(t)
	handlers[repositoryPolicyPath] = func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("repo") == "repo-b" {
			respond(http.StatusOK, requestID, repositoryPolicyFile(t, "repo-b"))(w, r)
			return
		}
		respond(http.StatusInternalServerError, requestID, documentMarker)(w, r)
	}
	_, _, err := readPoliciesFrom(t.Context(), t, newGitHubStub(t, handlers))
	if err == nil {
		t.Fatal("ReadRepositoryPolicies returned no error")
	}
	for _, value := range []string{tokenMarker, documentMarker, appJWTMarker} {
		if strings.Contains(err.Error(), value) {
			t.Errorf("error message %q contains %q", err, value)
		}
	}
}

// readPoliciesFrom は、stub に向けた App セッションで、requestedRepositories を対象とするリポジトリポリシーの読み取りを呼ぶ。
func readPoliciesFrom(ctx context.Context, t *testing.T, stub *gitHubStub) ([]authz.RepositoryPolicyReading, revocation.Outcome, error) {
	t.Helper()
	return startAppSessionOf(ctx, t, newTestStarter(t, &signerStub{}, stub), noProtectedRepositories(t)).ReadRepositoryPolicies(ctx, policyReadGrant(t))
}

// policyReadIssuance は、発行の経路がポリシー読み取りトークンの発行応答を返すハンドラである。
func policyReadIssuance(t *testing.T) map[string]http.HandlerFunc {
	t.Helper()
	return map[string]http.HandlerFunc{issuancePath: respond(http.StatusCreated, requestID, marshal(t, recordedPolicyReadIssuance()))}
}

// policyReadIssuanceOf は、names のリポジトリを実効対象とする、照合を通るポリシー読み取りトークンの発行応答を返す。
func policyReadIssuanceOf(names []string) map[string]any {
	response := recordedPolicyReadIssuance()
	repositories := make([]any, 0, len(names))
	for i, name := range names {
		repositories = append(repositories, effectiveRepository(int64(2000000000+i), allowedOwnerID, allowedOwnerName+"/"+name))
	}
	response["repositories"] = repositories
	return response
}

func fakeResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}
