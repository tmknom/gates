package protected

import (
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/githubid"
)

func TestNewRepositories(t *testing.T) {
	tests := []struct {
		name         string
		repositories []Repository
	}{
		{name: "empty list is created", repositories: nil},
		{name: "distinct ids and names are created", repositories: []Repository{
			NewRepository(mustRepositoryID(t, 200), "platform-infra", allowedcaller.Set{}),
			NewRepository(mustRepositoryID(t, 201), "audit-records", allowedcaller.Set{}),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, invalid := NewRepositories(tt.repositories)
			if invalid != nil {
				t.Fatalf("NewRepositories returned %+v", invalid)
			}
			if got.IsZero() {
				t.Error("IsZero() = true for a created list, want false")
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestNewRepositories_Invalid(t *testing.T) {
	platform := NewRepository(mustRepositoryID(t, 200), "platform-infra", allowedcaller.Set{})
	tests := []struct {
		name         string
		repositories []Repository
		want         InvalidRepositories
	}{
		{
			name:         "duplicate id is reported at the later position",
			repositories: []Repository{platform, NewRepository(mustRepositoryID(t, 201), "audit-records", allowedcaller.Set{}), NewRepository(mustRepositoryID(t, 200), "shared-config", allowedcaller.Set{})},
			want:         InvalidRepositories{DuplicateIDIndexes: []int{2}},
		},
		{
			name:         "name differing only in case is a duplicate",
			repositories: []Repository{platform, NewRepository(mustRepositoryID(t, 201), "Platform-Infra", allowedcaller.Set{})},
			want:         InvalidRepositories{DuplicateNameIndexes: []int{1}},
		},
		{
			name:         "zero id is invalid and is not compared with other ids",
			repositories: []Repository{NewRepository(githubid.RepositoryID{}, "platform-infra", allowedcaller.Set{}), NewRepository(githubid.RepositoryID{}, "audit-records", allowedcaller.Set{})},
			want:         InvalidRepositories{InvalidValueIndexes: []int{0, 1}},
		},
		{
			name:         "empty name is invalid and is not compared with other names",
			repositories: []Repository{NewRepository(mustRepositoryID(t, 200), "", allowedcaller.Set{}), NewRepository(mustRepositoryID(t, 201), "", allowedcaller.Set{})},
			want:         InvalidRepositories{InvalidValueIndexes: []int{0, 1}},
		},
		{
			name:         "name with the owner is invalid",
			repositories: []Repository{platform, NewRepository(mustRepositoryID(t, 201), "Example-Org/platform-infra", allowedcaller.Set{})},
			want:         InvalidRepositories{InvalidValueIndexes: []int{1}},
		},
		{
			name:         "repository with an invalid name is still compared by its id",
			repositories: []Repository{NewRepository(mustRepositoryID(t, 200), "", allowedcaller.Set{}), platform},
			want:         InvalidRepositories{InvalidValueIndexes: []int{0}, DuplicateIDIndexes: []int{1}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, invalid := NewRepositories(tt.repositories)
			if invalid == nil {
				t.Fatal("NewRepositories returned no invalid repositories")
			}
			if !slices.Equal(invalid.InvalidValueIndexes, tt.want.InvalidValueIndexes) || !slices.Equal(invalid.DuplicateIDIndexes, tt.want.DuplicateIDIndexes) || !slices.Equal(invalid.DuplicateNameIndexes, tt.want.DuplicateNameIndexes) {
				t.Errorf("NewRepositories = %+v, want %+v", *invalid, tt.want)
			}
			if !got.IsZero() {
				t.Error("IsZero() = false for a rejected list, want true")
			}
		})
	}
}
