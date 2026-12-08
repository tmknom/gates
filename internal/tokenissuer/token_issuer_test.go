package tokenissuer

import (
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/revocation"
)

// grantRecorder は、リポジトリポリシーを適用しないデプロイで Lambda Handler が渡す Authorization の代わりに、Grant が受け取った Installation を記録して grant を通す。
// 適用しないデプロイでは使わない操作が呼ばれたら、テストを失敗させる。
type grantRecorder struct {
	t       *testing.T
	err     error
	granted []authz.Installation
}

//trace:checks AC-AUTHZ-017
func TestTokenIssuer_IssueInstallationAccessToken_ReturnsReturnableIssuanceResult(t *testing.T) {
	signer := &signerStub{}
	stub := newGitHubStub(t, nil)
	recorder := &grantRecorder{t: t}

	got, outcome, err := newTestTokenIssuer(t, signer, stub).IssueInstallationAccessToken(t.Context(), recorder)

	if err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}
	if want := time.Date(2026, 11, 3, 12, 18, 48, 0, time.UTC); !got.ExpiresAt().Equal(want) {
		t.Errorf("ExpiresAt() = %v, want %v", got.ExpiresAt(), want)
	}
	if signer.calls != 1 {
		t.Errorf("Sign calls = %d, want 1", signer.calls)
	}
	// Installation の解決と発行は、要求ごとに 1 回だけ作った GitHub App JWT を使う
	for _, pattern := range []string{installationPath, issuancePath} {
		if got := stub.received(pattern); !reflect.DeepEqual(got, []string{"Bearer " + appJWTMarker}) {
			t.Errorf("%s received Authorization %q, want [%q]", pattern, got, "Bearer "+appJWTMarker)
		}
	}
	if got := stub.received(revocationPath); len(got) != 0 {
		t.Errorf("revocation received %d requests, want 0", len(got))
	}
	// ポリシー読み取りトークンの発行 API を呼ばないため、その失効の結果を持たず、リポジトリポリシーも取得しない
	if !outcome.IsZero() {
		t.Errorf("policy read revocation outcome = %v, want the zero value", outcome)
	}
	if got := stub.received(repositoryPolicyPath); len(got) != 0 {
		t.Errorf("repository policy fetch received %d requests, want 0", len(got))
	}
}

func TestTokenIssuer_IssueInstallationAccessToken_PassesResolvedInstallationToGrant(t *testing.T) {
	recorder := &grantRecorder{t: t}

	if _, _, err := newTestTokenIssuer(t, &signerStub{}, newGitHubStub(t, nil)).IssueInstallationAccessToken(t.Context(), recorder); err != nil {
		t.Fatalf("IssueInstallationAccessToken returned error: %v", err)
	}

	if want := resolvedInstallation(t); !reflect.DeepEqual(recorder.granted, []authz.Installation{want}) {
		t.Errorf("grant received %+v, want [%+v]", recorder.granted, want)
	}
}

func TestTokenIssuer_IssueInstallationAccessToken_ReturnsGrantFailureWithoutIssuance(t *testing.T) {
	reason := failure.NewReason(failure.NewCondition("condition"))
	for _, want := range []failure.Failure{failure.AuthorizationDenied(reason), failure.InstallationUnavailable(reason)} {
		t.Run(want.Error()+" is returned as is", func(t *testing.T) {
			stub := newGitHubStub(t, nil)

			got, _, err := newTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), &grantRecorder{t: t, err: want})

			if err != want { //nolint:errorlint // 包まずに返すことを確かめるため、包んだ失敗を等しいとしない
				t.Errorf("IssueInstallationAccessToken error = %v, want %v", err, want)
			}
			if !reflect.ValueOf(got).IsZero() {
				t.Error("IssueInstallationAccessToken returned non-zero ReturnableIssuanceResult with error")
			}
			if n := len(stub.received(issuancePath)); n != 0 {
				t.Errorf("issuance received %d requests, want 0", n)
			}
		})
	}
}

//trace:checks AC-QUALITY-001
func TestTokenIssuer_IssueInstallationAccessToken_SignFailureCallsNoGitHubAPI(t *testing.T) {
	want := errors.New("kms sign failed")
	stub := newGitHubStub(t, nil)
	recorder := &grantRecorder{t: t}

	_, _, err := newTestTokenIssuer(t, &signerStub{err: want}, stub).IssueInstallationAccessToken(t.Context(), recorder)

	if !errors.Is(err, want) {
		t.Fatalf("IssueInstallationAccessToken error = %v, want %v", err, want)
	}
	for _, pattern := range []string{installationPath, issuancePath, revocationPath} {
		if n := len(stub.received(pattern)); n != 0 {
			t.Errorf("%s received %d requests, want 0", pattern, n)
		}
	}
	if len(recorder.granted) != 0 {
		t.Errorf("grant was called %d times, want 0", len(recorder.granted))
	}
}

func TestTokenIssuer_IssueInstallationAccessToken_ResolutionFailureCallsNeitherGrantNorIssuance(t *testing.T) {
	stub := newGitHubStub(t, map[string]http.HandlerFunc{installationPath: respond(http.StatusNotFound, requestID, responseMarker)})
	recorder := &grantRecorder{t: t}

	_, _, err := newTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), recorder)

	if !hasKind(err, failure.KindInstallationUnavailable) {
		t.Fatalf("IssueInstallationAccessToken error = %v, want %v", err, "installation unavailable")
	}
	if len(recorder.granted) != 0 {
		t.Errorf("grant was called %d times, want 0", len(recorder.granted))
	}
	if n := len(stub.received(issuancePath)); n != 0 {
		t.Errorf("issuance received %d requests, want 0", n)
	}
	assertHidesValues(t, err)
}

// 発行と照合の操作が返した照合失敗を、利用者に返すトークンの失効の結果とともに、そのまま返す。
func TestTokenIssuer_IssueInstallationAccessToken_ReturnsVerificationFailureOfIssuance(t *testing.T) {
	stub := newGitHubStub(t, unverifiedIssuance(t))

	got, _, err := newTestTokenIssuer(t, &signerStub{}, stub).IssueInstallationAccessToken(t.Context(), &grantRecorder{t: t})

	verification, ok := errors.AsType[*VerificationFailure](err)
	if !ok {
		t.Fatalf("IssueInstallationAccessToken error = %v, want *VerificationFailure", err)
	}
	if verification.RevocationOutcome() != revocation.Succeeded {
		t.Errorf("RevocationOutcome() = %v, want %v", verification.RevocationOutcome(), revocation.Succeeded)
	}
	if !reflect.ValueOf(got).IsZero() {
		t.Error("IssueInstallationAccessToken returned non-zero ReturnableResult with error")
	}
	if want := "verification failure: repository_selection is not selected, " + labeledRequestID; err.Error() != want {
		t.Errorf("error message = %q, want %q", err.Error(), want)
	}
	assertHidesValues(t, err)
}

//trace:checks AC-AUTHZ-017
func TestNewTokenIssuer_ZeroAuthorizationConfigPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("NewTokenIssuer did not panic for the zero authorization config")
		}
	}()

	_ = NewTokenIssuer(&signerStub{}, github.NewClient(), authz.Config{}, func() time.Time { return now })
}

// unexpectedGrantCall は、テストが呼ばれないと定めた許可の確定が返す失敗である。
var unexpectedGrantCall = failure.AuthorizationDenied(failure.NewReason(failure.NewCondition("unexpected grant call")))

func (g *grantRecorder) Grant(installation authz.Installation) (authz.TokenGrant, error) {
	g.granted = append(g.granted, installation)
	if g.err != nil {
		return authz.TokenGrant{}, g.err
	}
	return grant(g.t, installation, contentsRead)
}

func (g *grantRecorder) GrantPolicyRead(authz.Installation) (authz.PolicyReadGrant, error) {
	g.t.Error("GrantPolicyRead was called without repository policy enforcement")
	return authz.PolicyReadGrant{}, unexpectedGrantCall
}

func (g *grantRecorder) GrantWithRepositoryPolicies(authz.Installation, []authz.RepositoryPolicyReading) (authz.TokenGrant, error) {
	g.t.Error("GrantWithRepositoryPolicies was called without repository policy enforcement")
	return authz.TokenGrant{}, unexpectedGrantCall
}
