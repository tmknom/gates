package handler

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/tmknom/gates/internal/authn"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/errorcode"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/signer"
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

// 失敗の値と種別の sentinel error の両方に当たる失敗は、internal_error に写す。
func TestClassify_FailureWithSentinelErrorMapsToInternalError(t *testing.T) {
	err := fmt.Errorf("%w: %w", github.ErrTransientFailure, failure.AuthorizationDenied(reason))

	if got := classify(err).code; got != errorcode.InternalError {
		t.Errorf("classify().code = %+v, want %+v", got, errorcode.InternalError)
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

//trace:checks AC-OPS-003 AC-AUTHN-005 AC-OPS-008
func TestClassify_SentinelError(t *testing.T) {
	// 期待値は Request and Response の「Failure」の表の失敗の種別とエラーコードの対応から取る
	tests := []struct {
		name    string
		failure error
		want    errorcode.Code
	}{
		{name: "authentication failure maps to invalid_id_token", failure: authn.ErrAuthenticationFailure, want: errorcode.InvalidIDToken},
		{name: "authn transient failure maps to identity_verification_unavailable", failure: authn.ErrTransientFailure, want: errorcode.IdentityVerificationUnavailable},
		{name: "authn internal failure maps to internal_error", failure: authn.ErrInternalFailure, want: errorcode.InternalError},
		{name: "authorization denied maps to authorization_denied", failure: authz.ErrAuthorizationDenied, want: errorcode.AuthorizationDenied},
		{name: "installation unavailable maps to installation_unavailable", failure: authz.ErrInstallationUnavailable, want: errorcode.InstallationUnavailable},
		{name: "signer transient failure maps to signing_unavailable", failure: signer.ErrTransientFailure, want: errorcode.SigningUnavailable},
		{name: "signer internal failure maps to internal_error", failure: signer.ErrInternalFailure, want: errorcode.InternalError},
		{name: "github transient failure maps to github_api_unavailable", failure: github.ErrTransientFailure, want: errorcode.GitHubAPIUnavailable},
		{name: "github issuance rejected maps to github_issuance_rejected", failure: github.ErrIssuanceRejected, want: errorcode.GitHubIssuanceRejected},
		{name: "github internal failure maps to internal_error", failure: github.ErrInternalFailure, want: errorcode.InternalError},
		{name: "verification failure maps to issuance_verification_failed", failure: tokenissuer.ErrVerificationFailure, want: errorcode.IssuanceVerificationFailed},
		{name: "failure of no failure kind maps to internal_error", failure: errors.New("unexpected"), want: errorcode.InternalError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 部品は段階の名前や満たさなかった条件を足して包んで返す
			if got := classify(fmt.Errorf("stage: %w: condition", tt.failure)).code; got != tt.want {
				t.Errorf("classify().code = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestClassify_FailureOfMultipleKindsMapsToInternalError(t *testing.T) {
	err := errors.Join(authz.ErrInstallationUnavailable, github.ErrTransientFailure)

	if got := classify(err).code; got != errorcode.InternalError {
		t.Errorf("classify().code = %+v, want %+v", got, errorcode.InternalError)
	}
}

// 照合失敗は、失効の失敗が一時的な障害であっても、照合失敗のまま写る。
func TestClassify_VerificationFailureWithFailedRevocationMapsToIssuanceVerificationFailed(t *testing.T) {
	issuance := recordedIssuance()
	issuance["repository_selection"] = "all"
	_, err := issueInstallationAccessToken(t, issuance, http.StatusServiceUnavailable)
	failure, ok := errors.AsType[*tokenissuer.VerificationFailure](err)
	if !ok || failure.RevocationOutcome() != revocation.Failed {
		t.Fatalf("IssueInstallationAccessToken error = %v, want *tokenissuer.VerificationFailure with failed revocation", err)
	}

	if got := classify(err).code; got != errorcode.IssuanceVerificationFailed {
		t.Errorf("classify().code = %+v, want %+v", got, errorcode.IssuanceVerificationFailed)
	}
}
