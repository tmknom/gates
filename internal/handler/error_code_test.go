package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

var reason = failure.NewReason(failure.NewCondition("condition"))

//trace:checks AC-OPS-003 AC-AUTHN-005 AC-OPS-008
func TestClassify_Failure(t *testing.T) {
	// 期待値は Request and Response の「Failure」の表の失敗の種別とエラーコードの対応から取る
	tests := []struct {
		name string
		err  failure.Failure
		want errorcode.Code
	}{
		{name: "invalid request maps to invalid_request", err: failure.InvalidRequest(reason), want: errorcode.InvalidRequest},
		{name: "authentication failure maps to invalid_id_token", err: failure.AuthenticationFailure(reason), want: errorcode.InvalidIDToken},
		{name: "authorization denied maps to authorization_denied", err: failure.AuthorizationDenied(reason), want: errorcode.AuthorizationDenied},
		{name: "installation unavailable maps to installation_unavailable", err: failure.InstallationUnavailable(reason), want: errorcode.InstallationUnavailable},
		{name: "github issuance rejected maps to github_issuance_rejected", err: failure.GitHubIssuanceRejected(reason), want: errorcode.GitHubIssuanceRejected},
		{name: "verification failure maps to issuance_verification_failed", err: failure.VerificationFailure(reason), want: errorcode.IssuanceVerificationFailed},
		{name: "transient failure of the issuer maps to identity_verification_unavailable", err: failure.TransientFailure(failure.Issuer, reason), want: errorcode.IdentityVerificationUnavailable},
		{name: "transient failure of kms maps to signing_unavailable", err: failure.TransientFailure(failure.KMS, reason), want: errorcode.SigningUnavailable},
		{name: "transient failure of the github api maps to github_api_unavailable", err: failure.TransientFailure(failure.GitHubAPI, reason), want: errorcode.GitHubAPIUnavailable},
		{name: "internal failure maps to internal_error", err: failure.InternalFailure(reason), want: errorcode.InternalError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.err).code; got != tt.want {
				t.Errorf("classify().code = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// 失敗の値を持たないエラーは、どの種別にも当たらない失敗として internal_error に写す。
func TestClassify_ErrorWithoutFailureMapsToInternalError(t *testing.T) {
	got := classify(fmt.Errorf("stage: %w", errors.New("transient failure")))

	if got.code != errorcode.InternalError {
		t.Errorf("classify().code = %+v, want %+v", got.code, errorcode.InternalError)
	}
	if len(got.failures) != 0 {
		t.Errorf("classify().failures = %v, want none", got.failures)
	}
}

func TestClassify_MultipleFailuresMapToInternalError(t *testing.T) {
	err := errors.Join(failure.InstallationUnavailable(reason), failure.TransientFailure(failure.GitHubAPI, reason))

	if got := classify(err).code; got != errorcode.InternalError {
		t.Errorf("classify().code = %+v, want %+v", got, errorcode.InternalError)
	}
}

func TestClassify_ZeroFailurePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("classify did not panic for the zero value of failure.Failure")
		}
	}()
	classify(failure.Failure{})
}

// 照合失敗は、失効の失敗が一時的な障害であっても、照合失敗のまま写る。
func TestClassify_VerificationFailureWithFailedRevocationMapsToIssuanceVerificationFailed(t *testing.T) {
	issuance := recordedIssuance()
	issuance["repository_selection"] = "all"
	_, err := issueInstallationAccessToken(t, issuance, http.StatusServiceUnavailable)
	verification, ok := errors.AsType[*tokenissuer.VerificationFailure](err)
	if !ok || verification.RevocationOutcome() != revocation.Failed {
		t.Fatalf("IssueInstallationAccessToken error = %v, want *tokenissuer.VerificationFailure with failed revocation", err)
	}

	if got := classify(err).code; got != errorcode.IssuanceVerificationFailed {
		t.Errorf("classify().code = %+v, want %+v", got, errorcode.IssuanceVerificationFailed)
	}
}
