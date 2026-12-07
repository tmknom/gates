package failure_test

import (
	"testing"

	"github.com/tmknom/gates/internal/failure"
)

var condition = failure.NewReason(failure.NewCondition("condition"))

func TestFailure_KindAndError(t *testing.T) {
	// 種別の表記は、監査記録の reason の文言で種別ごとに先頭に現れる語である
	tests := []struct {
		name    string
		failure failure.Failure
		want    failure.Kind
		wantErr string
	}{
		{name: "invalid request", failure: failure.InvalidRequest(condition), want: failure.KindInvalidRequest, wantErr: "invalid request: condition"},
		{name: "authentication failure", failure: failure.AuthenticationFailure(condition), want: failure.KindAuthenticationFailure, wantErr: "authentication failure: condition"},
		{name: "authorization denied", failure: failure.AuthorizationDenied(condition), want: failure.KindAuthorizationDenied, wantErr: "authorization denied: condition"},
		{name: "installation unavailable", failure: failure.InstallationUnavailable(condition), want: failure.KindInstallationUnavailable, wantErr: "installation unavailable: condition"},
		{name: "github issuance rejected", failure: failure.GitHubIssuanceRejected(condition), want: failure.KindGitHubIssuanceRejected, wantErr: "github issuance rejected: condition"},
		{name: "verification failure", failure: failure.VerificationFailure(condition), want: failure.KindVerificationFailure, wantErr: "verification failure: condition"},
		{name: "transient failure", failure: failure.TransientFailure(failure.GitHubAPI, condition), want: failure.KindTransientFailure, wantErr: "transient failure: condition"},
		{name: "internal failure", failure: failure.InternalFailure(condition), want: failure.KindInternalFailure, wantErr: "internal failure: condition"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.failure.Kind(); got != tt.want {
				t.Errorf("Kind() = %v, want %v", got, tt.want)
			}
			if got := tt.failure.Error(); got != tt.wantErr {
				t.Errorf("Error() = %q, want %q", got, tt.wantErr)
			}
		})
	}
}

func TestTransientFailure_Dependency(t *testing.T) {
	for _, dependency := range []failure.Dependency{failure.Issuer, failure.KMS, failure.GitHubAPI} {
		if got := failure.TransientFailure(dependency, condition).Dependency(); got != dependency {
			t.Errorf("Dependency() = %v, want %v", got, dependency)
		}
	}
}

func TestFailure_Prefixed(t *testing.T) {
	// 段階の名前と位置は、種別の表記より前に置く（Lambda Design の「応答とエラー文言に出す情報」）
	f := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("request failed"))).
		Prefixed(failure.NewCondition("repositories[%d]"), failure.Position(1)).
		Prefixed(failure.NewCondition("fetch repository policy"))

	if got, want := f.Error(), "fetch repository policy: repositories[1]: transient failure: request failed"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if got := f.Kind(); got != failure.KindTransientFailure {
		t.Errorf("Kind() = %v, want %v", got, failure.KindTransientFailure)
	}
}

func TestFailure_WithRevocationFailure(t *testing.T) {
	revocation := failure.NewReason(failure.NewCondition("revocation returned status %d, github request id %q"), failure.Status(500), failure.NewGitHubRequestID("C0DE:1"))
	f := failure.VerificationFailure(condition).
		Prefixed(failure.NewCondition("issue policy read token")).
		WithRevocationFailure(revocation)

	if got, want := f.Error(), `issue policy read token: verification failure: condition; revocation returned status 500, github request id "C0DE:1"`; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestFailure_IsZero(t *testing.T) {
	tests := []struct {
		name    string
		failure failure.Failure
		want    bool
	}{
		{name: "zero value is zero", failure: failure.Failure{}, want: true},
		{name: "failure with a zero reason is zero", failure: failure.AuthorizationDenied(failure.Reason{}), want: true},
		{name: "transient failure without a dependency is zero", failure: failure.TransientFailure(failure.Dependency(0), condition), want: true},
		{name: "failure made by a constructor is not zero", failure: failure.AuthorizationDenied(condition), want: false},
		{name: "transient failure with a dependency is not zero", failure: failure.TransientFailure(failure.KMS, condition), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.failure.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}
