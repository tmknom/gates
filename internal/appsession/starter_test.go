package appsession

import (
	"errors"
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/protected"
)

//trace:checks AC-QUALITY-001
func TestStarter_Start_SignFailureStartsNoSession(t *testing.T) {
	want := errors.New("kms sign failed")
	stub := newGitHubStub(t, nil)

	session, err := newTestStarter(t, &signerStub{err: want}, stub).Start(t.Context(), allowedOwner(t), noProtectedRepositories(t))

	if err != want { //nolint:errorlint // 包まずに返すことを確かめるため、包んだ失敗を等しいとしない
		t.Errorf("Start error = %v, want %v", err, want)
	}
	if session != nil {
		t.Errorf("Start returned session %v with error, want nil", session)
	}
}

func TestStarter_Start_ZeroValuePanics(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		allowedOwner          authz.AllowedOwner
		protectedRepositories protected.Repositories
	}{
		{name: "zero allowed owner panics", allowedOwner: authz.AllowedOwner{}, protectedRepositories: noProtectedRepositories(t)},
		{name: "zero protected repositories panics", allowedOwner: allowedOwner(t), protectedRepositories: protected.Repositories{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			signer := &signerStub{}
			defer func() {
				if recover() == nil {
					t.Error("Start did not panic")
				}
				if signer.calls != 0 {
					t.Errorf("Sign calls = %d, want 0", signer.calls)
				}
			}()

			_, _ = newTestStarter(t, signer, newGitHubStub(t, nil)).Start(t.Context(), tc.allowedOwner, tc.protectedRepositories)
		})
	}
}
