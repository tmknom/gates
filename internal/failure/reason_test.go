package failure_test

import (
	"errors"
	"net/url"
	"testing"

	"github.com/tmknom/gates/internal/failure"
)

func TestNewReason(t *testing.T) {
	// 期待値は、監査記録の reason に書く文言の形（Lambda Design の「応答とエラー文言に出す情報」）から取る
	tests := []struct {
		name   string
		reason failure.Reason
		want   string
	}{
		{
			name:   "condition without values is written as is",
			reason: failure.NewReason(failure.NewCondition("permissions are not within allowed permissions")),
			want:   "permissions are not within allowed permissions",
		},
		{
			name:   "positions are written in the condition",
			reason: failure.NewReason(failure.NewCondition("repositories[%d] duplicates repositories[%d]"), failure.Position(2), failure.Position(0)),
			want:   "repositories[2] duplicates repositories[0]",
		},
		{
			name:   "status and github request id are written in the condition",
			reason: failure.NewReason(failure.NewCondition("revocation returned status %d, github request id %q"), failure.Status(500), failure.NewGitHubRequestID("C0DE:1")),
			want:   `revocation returned status 500, github request id "C0DE:1"`,
		},
		{
			name:   "kms error code, status, and request id are written in the condition",
			reason: failure.NewReason(failure.NewCondition("kms sign failed: code %q, status %d, request id %q"), failure.NewKMSErrorCode(""), failure.Status(400), failure.NewKMSRequestID("req-1")),
			want:   `kms sign failed: code "", status 400, request id "req-1"`,
		},
		{
			name: "revocation request failure is written with the message of the HTTP client",
			reason: failure.NewReason(failure.NewCondition("revocation request failed: %s"),
				failure.NewRevocationRequestFailure(&url.Error{Op: "Delete", URL: "https://api.github.com/installation/token", Err: errors.New("context deadline exceeded")})),
			want: `revocation request failed: Delete "https://api.github.com/installation/token": context deadline exceeded`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.reason.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReason_Prefixed(t *testing.T) {
	reason := failure.NewReason(failure.NewCondition("repository policy is not found")).
		Prefixed(failure.NewCondition("repositories[%d]"), failure.Position(1)).
		Prefixed(failure.NewCondition("outer"))

	if got, want := reason.String(), "outer: repositories[1]: repository policy is not found"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestReason_WithGitHubRequestID(t *testing.T) {
	reason := failure.NewReason(failure.NewCondition("repositories[%d] id is a duplicate"), failure.Position(1)).
		WithGitHubRequestID(failure.NewGitHubRequestID("C0DE:1"))

	if got, want := reason.String(), `repositories[1] id is a duplicate, github request id "C0DE:1"`; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestReason_IsZero(t *testing.T) {
	if !(failure.Reason{}).IsZero() {
		t.Error("IsZero() = false for the zero value")
	}
	if failure.NewReason(failure.NewCondition("condition")).IsZero() {
		t.Error("IsZero() = true for a reason made by NewReason")
	}
}
