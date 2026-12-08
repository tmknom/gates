package protected

import (
	"testing"

	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
)

//trace:checks AC-AUTHZ-012
func TestRepositories_Verify(t *testing.T) {
	tests := []struct {
		name        string
		noProtected bool
		id          int64
		fullName    string
		// wantReason は、拒否の理由の表記である。空なら拒否しない
		wantReason string
	}{
		{name: "list without protected repositories accepts any repository", noProtected: true, id: 200, fullName: "example-org/platform-infra"},
		{name: "repository matching neither the name nor the id is accepted", id: 999, fullName: "example-org/app"},
		{name: "repository matching both the name and the id is accepted", id: 200, fullName: "example-org/platform-infra"},
		{name: "name differing only in case with the same id is accepted", id: 200, fullName: "example-org/Platform-Infra"},
		{
			name: "repository matching only the name is rejected", id: 999, fullName: "example-org/platform-infra",
			wantReason: "protected repositories[0] matches the repository name but not the repository id",
		},
		{
			name: "name differing only in case with another id is rejected", id: 999, fullName: "example-org/PLATFORM-INFRA",
			wantReason: "protected repositories[0] matches the repository name but not the repository id",
		},
		{
			name: "repository matching only the id is rejected", id: 201, fullName: "example-org/renamed-records",
			wantReason: "protected repositories[1] matches the repository id but not the repository name",
		},
		{
			name: "name of one protected repository and id of another are rejected", id: 201, fullName: "example-org/platform-infra",
			wantReason: "protected repositories[0] matches the repository name but not the repository id",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repositories := validRepositories(t)
			if tt.noProtected {
				repositories = mustNewRepositories(t)
			}
			reason, denied := repositories.Verify(mustRepositoryID(t, tt.id), mustParseFullName(t, tt.fullName))
			if want := tt.wantReason != ""; denied != want {
				t.Fatalf("Verify denied = %t (reason %q), want %t", denied, reason, want)
			}
			if reason.String() != tt.wantReason {
				t.Errorf("Verify reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}

func TestRepositories_VerifyIncompleteEffectiveRepository(t *testing.T) {
	const want = "effective repository id and full name must be set"
	r := validRepositories(t)
	t.Run("zero repository id is rejected", func(t *testing.T) {
		if reason, denied := r.Verify(githubid.RepositoryID{}, mustParseFullName(t, "example-org/app")); !denied || reason.String() != want {
			t.Errorf("Verify = (%q, %t), want (%q, true)", reason, denied, want)
		}
	})
	t.Run("zero full name is rejected", func(t *testing.T) {
		if reason, denied := r.Verify(mustRepositoryID(t, 999), repository.FullName{}); !denied || reason.String() != want {
			t.Errorf("Verify = (%q, %t), want (%q, true)", reason, denied, want)
		}
	})
}

func TestRepositories_VerifyZeroValue(t *testing.T) {
	reason, denied := Repositories{}.Verify(mustRepositoryID(t, 1), mustParseFullName(t, "example-org/app"))
	if want := "protected repositories are not initialized"; !denied || reason.String() != want {
		t.Errorf("Verify = (%q, %t), want (%q, true)", reason, denied, want)
	}
}
