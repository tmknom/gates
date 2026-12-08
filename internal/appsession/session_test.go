package appsession

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/revocation"
)

// 操作は進行の順序によらず呼べ、どの順で呼んでも、セッションの作成で 1 回だけ作った GitHub App JWT を使う。
func TestSession_OperationsInAnyOrderUseAppJWTSignedOnce(t *testing.T) {
	signer := &signerStub{}
	stub := newGitHubStub(t, enforcedRoutes(t))
	session := startAppSessionOf(t.Context(), t, newTestStarter(t, signer, stub), noProtectedRepositories(t))

	// 進行の順序（Installation の解決、リポジトリポリシーの読み取り、発行と照合）の逆に呼ぶ
	if _, err := session.IssueAndVerify(t.Context(), tokenGrant(t)); err != nil {
		t.Fatalf("IssueAndVerify returned error: %v", err)
	}
	_, outcome, err := session.ReadRepositoryPolicies(t.Context(), policyReadGrant(t))
	if err != nil {
		t.Fatalf("ReadRepositoryPolicies returned error: %v", err)
	}
	if _, err := session.ResolveInstallation(t.Context()); err != nil {
		t.Fatalf("ResolveInstallation returned error: %v", err)
	}

	if signer.calls != 1 {
		t.Errorf("Sign calls = %d, want 1", signer.calls)
	}
	// 発行の経路は、利用者に返すトークンとポリシー読み取りトークンの発行の 2 回を受け取る
	wantAuthorizations := map[string][]string{
		installationPath:     {"Bearer " + appJWTMarker},
		issuancePath:         {"Bearer " + appJWTMarker, "Bearer " + appJWTMarker},
		repositoryPolicyPath: {"Bearer " + policyReadTokenMarker, "Bearer " + policyReadTokenMarker},
	}
	for pattern, want := range wantAuthorizations {
		if got := stub.received(pattern); !reflect.DeepEqual(got, want) {
			t.Errorf("%s received Authorization %q, want %q", pattern, got, want)
		}
	}
	// リポジトリポリシーの読み取りは、操作の中でポリシー読み取りトークンの失効を試み、利用者に返すトークンは失効させない
	if outcome != revocation.Succeeded {
		t.Errorf("policy read revocation outcome = %v, want %v", outcome, revocation.Succeeded)
	}
	if got := stub.received(revocationPath); !reflect.DeepEqual(got, []string{"Bearer " + policyReadTokenMarker}) {
		t.Errorf("revocation received Authorization %q, want [%q]", got, "Bearer "+policyReadTokenMarker)
	}
}

// Start を経ていないセッションの操作は、GitHub API に要求を送らずに止まる。
func TestSession_ZeroValueStopsOperations(t *testing.T) {
	for _, tc := range []struct {
		name      string
		operation func(*Session)
	}{
		{name: "ResolveInstallation panics", operation: func(s *Session) { _, _ = s.ResolveInstallation(t.Context()) }},
		{name: "ReadRepositoryPolicies panics", operation: func(s *Session) { _, _, _ = s.ReadRepositoryPolicies(t.Context(), policyReadGrant(t)) }},
		{name: "IssueAndVerify panics", operation: func(s *Session) { _, _ = s.IssueAndVerify(t.Context(), tokenGrant(t)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("operation did not panic")
				}
			}()

			tc.operation(&Session{})
		})
	}
}

func TestSession_ResolveInstallation_NamesStageInError(t *testing.T) {
	stub := newGitHubStub(t, map[string]http.HandlerFunc{installationPath: respond(http.StatusNotFound, requestID, responseMarker)})

	_, err := startTestAppSession(t, stub).ResolveInstallation(t.Context())

	if !hasKind(err, failure.KindInstallationUnavailable) {
		t.Fatalf("ResolveInstallation error = %v, want %v", err, "installation unavailable")
	}
	if want := "resolve installation: installation unavailable: status 404, " + labeledRequestID; err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
	assertHidesValues(t, err)
}

func TestSession_IssueAndVerify_ReturnsReturnableIssuanceResult(t *testing.T) {
	stub := newGitHubStub(t, nil)

	got, err := startTestAppSession(t, stub).IssueAndVerify(t.Context(), tokenGrant(t))

	if err != nil {
		t.Fatalf("IssueAndVerify returned error: %v", err)
	}
	if want := time.Date(2026, 11, 3, 12, 18, 48, 0, time.UTC); !got.ExpiresAt().Equal(want) {
		t.Errorf("ExpiresAt() = %v, want %v", got.ExpiresAt(), want)
	}
	if got := stub.received(issuancePath); !reflect.DeepEqual(got, []string{"Bearer " + appJWTMarker}) {
		t.Errorf("issuance received Authorization %q, want [%q]", got, "Bearer "+appJWTMarker)
	}
	assertNoRequests(t, stub, revocationPath)
}

//trace:checks AC-ISSUANCE-004
func TestSession_IssueAndVerify_RevokesTokenAfterVerificationFailure(t *testing.T) {
	tests := []struct {
		name       string
		revocation http.HandlerFunc
		want       revocation.Outcome
		// reason は、照合失敗の文言である。失効を試みて失敗した場合だけ、失効の失敗の理由が添えられる
		reason string
	}{
		{
			name:       "revocation with 204 is read as succeeded",
			revocation: respond(http.StatusNoContent, revocationRequestID, ""),
			want:       revocation.Succeeded,
			reason:     "verification failure: repository_selection is not selected, " + labeledRequestID,
		},
		{
			name:       "revocation with 500 is read as failed",
			revocation: respond(http.StatusInternalServerError, revocationRequestID, responseMarker),
			want:       revocation.Failed,
			reason:     "verification failure: repository_selection is not selected, " + labeledRequestID + `; revocation returned status 500, github request id "` + revocationRequestID + `"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handlers := unverifiedIssuance(t)
			handlers[revocationPath] = tt.revocation
			stub := newGitHubStub(t, handlers)

			got, err := startTestAppSession(t, stub).IssueAndVerify(t.Context(), tokenGrant(t))

			if !hasKind(err, failure.KindVerificationFailure) {
				t.Fatalf("IssueAndVerify error = %v, want %v", err, "verification failure")
			}
			verification, ok := errors.AsType[*VerificationFailure](err)
			if !ok {
				t.Fatalf("IssueAndVerify error = %v, want *VerificationFailure", err)
			}
			if verification.RevocationOutcome() != tt.want {
				t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), tt.want)
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Error("IssueAndVerify returned non-zero ReturnableResult with error")
			}
			if got := stub.received(revocationPath); !reflect.DeepEqual(got, []string{"Bearer " + tokenMarker}) {
				t.Errorf("revocation received Authorization %q, want [%q]", got, "Bearer "+tokenMarker)
			}
			if err.Error() != tt.reason {
				t.Errorf("error message = %q, want %q", err.Error(), tt.reason)
			}
			assertHidesValues(t, err)
		})
	}
}

//trace:checks AC-ISSUANCE-004 AC-OPS-008
func TestSession_IssueAndVerify_DoesNotRevokeWithoutToken(t *testing.T) {
	tests := []struct {
		name     string
		issuance http.HandlerFunc
		want     failure.Kind
	}{
		{name: "issuance result without token string returns verification failure", issuance: respond(http.StatusCreated, requestID, "not json "+responseMarker), want: failure.KindVerificationFailure},
		{name: "status 422 returns github issuance rejected", issuance: respond(http.StatusUnprocessableEntity, requestID, `{"token":"`+tokenMarker+`","message":"`+responseMarker+`"}`), want: failure.KindGitHubIssuanceRejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: tt.issuance})

			_, err := startTestAppSession(t, stub).IssueAndVerify(t.Context(), tokenGrant(t))

			if !hasKind(err, tt.want) {
				t.Fatalf("IssueAndVerify error = %v, want %v", err, tt.want)
			}
			// 照合失敗は失効を試みなかったことを持ち、ほかの種別は失効の結果を持たない
			verification, ok := errors.AsType[*VerificationFailure](err)
			if want := tt.want == failure.KindVerificationFailure; ok != want {
				t.Errorf("IssueAndVerify error is *VerificationFailure = %v, want %v", ok, want)
			}
			if ok && verification.RevocationOutcome() != revocation.NotAttempted {
				t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), revocation.NotAttempted)
			}
			assertNoRequests(t, stub, revocationPath)
			assertHidesValues(t, err)
		})
	}
}

func TestSession_IssueAndVerify_NamesStageInError(t *testing.T) {
	stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: respond(http.StatusNotFound, requestID, "")})

	_, err := startTestAppSession(t, stub).IssueAndVerify(t.Context(), tokenGrant(t))

	if want := "issue: installation unavailable: status 404, " + labeledRequestID; err == nil || err.Error() != want {
		t.Errorf("IssueAndVerify error = %v, want %q", err, want)
	}
}

// 関数の残り時間は要求の ctx の期限から読み、失効は応答を書くための 1 秒を残して打ち切る（Lambda Design の Call Time Budget）。
func TestSession_IssueAndVerify_RevocationEndsOneSecondBeforeRequestDeadline(t *testing.T) {
	stub := newGitHubStub(t, unverifiedIssuance(t))
	session := startTestAppSession(t, stub)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	requestDeadline, _ := ctx.Deadline()

	_, err := session.IssueAndVerify(ctx, tokenGrant(t))

	if !hasKind(err, failure.KindVerificationFailure) {
		t.Fatalf("IssueAndVerify error = %v, want %v", err, "verification failure")
	}
	got, ok := stub.revocationContext(t).Deadline()
	if want := requestDeadline.Add(-time.Second); !ok || !got.Equal(want) {
		t.Errorf("revocation request deadline = %v (set %v), want %v", got, ok, want)
	}
}

// 発行の要求を送った後に要求の ctx の期限が来ると、応答を受け取れずトークン文字列がないため失効を試みない。
//
//trace:checks AC-ISSUANCE-006
func TestSession_IssueAndVerify_DoesNotRevokeAfterIssuanceDeadline(t *testing.T) {
	waitForCancel := func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}
	stub := newGitHubStub(t, map[string]http.HandlerFunc{issuancePath: waitForCancel})
	session := startTestAppSession(t, stub)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()

	_, err := session.IssueAndVerify(ctx, tokenGrant(t))

	if !hasKind(err, failure.KindTransientFailure) {
		t.Fatalf("IssueAndVerify error = %v, want %v", err, "transient failure")
	}
	if _, ok := errors.AsType[*VerificationFailure](err); ok {
		t.Errorf("IssueAndVerify error = %v, want no *VerificationFailure", err)
	}
	assertNoRequests(t, stub, revocationPath)
}

// 保護対象との食い違いも、ほかの照合失敗と同じ経路で失効を試みることを確かめる。失効の結果の読み方は、ほかの照合失敗のテストで確かめる
//
//trace:checks AC-AUTHZ-012 AC-ISSUANCE-004
func TestSession_IssueAndVerify_RevokesTokenAfterProtectedRepositoryMismatch(t *testing.T) {
	stub := newGitHubStub(t, nil)
	session := startAppSessionOf(t.Context(), t, newTestStarter(t, &signerStub{}, stub), protectedRepositoriesOf(t, strconv.Itoa(repositoryIDB), "old-name"))

	got, err := session.IssueAndVerify(t.Context(), tokenGrant(t))

	verification, ok := errors.AsType[*VerificationFailure](err)
	if !ok {
		t.Fatalf("IssueAndVerify error = %v, want *VerificationFailure", err)
	}
	if verification.RevocationOutcome() != revocation.Succeeded {
		t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), revocation.Succeeded)
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Error("IssueAndVerify returned non-zero ReturnableResult with error")
	}
	if want := "verification failure: repositories[1]: protected repositories[0] matches the repository id but not the repository name, " + labeledRequestID; err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
}

// tokenGrant は、記録した Installation で、requestedRepositories に contents:read を許す発行許可を確定する。
func tokenGrant(t *testing.T) authz.TokenGrant {
	t.Helper()
	tokenGrant, err := grant(t, resolvedInstallation(t), contentsRead)
	if err != nil {
		t.Fatalf("Grant returned error: %v", err)
	}
	return tokenGrant
}
