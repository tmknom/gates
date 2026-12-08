package issuance_test

import (
	"testing"
	"time"

	"github.com/tmknom/gates/internal/issuance"
)

func TestNewItem_UnreadItemHasNoValue(t *testing.T) {
	result := issuance.NewResult(issuance.Items{ExpiresAt: issuance.NewItem(expiresAt, false)})

	got, read := result.ExpiresAt()

	if read {
		t.Error("ExpiresAt() was read")
	}
	if !got.Equal(time.Time{}) {
		t.Errorf("ExpiresAt() = %v, want the zero value", got)
	}
}

func TestResult_EffectiveRepositoriesCannotBeModifiedByCaller(t *testing.T) {
	repositories := recordedEffectiveRepositories(t)
	result := issuance.NewResult(issuance.Items{EffectiveRepositories: issuance.NewItem(repositories, true)})

	repositories[0] = repositories[1]
	got, _ := result.EffectiveRepositories()
	got[0] = got[1]

	if again, _ := result.EffectiveRepositories(); again[0].RepositoryID() != repositoryIDA {
		t.Errorf("EffectiveRepositories()[0].RepositoryID() = %d after modifying the passed and returned slices, want %d", again[0].RepositoryID(), repositoryIDA)
	}
}

func TestResult_ReadableFilePathsCannotBeModifiedByCaller(t *testing.T) {
	paths := []string{"gates.yaml"}
	result := issuance.NewResult(issuance.Items{ReadableFilePaths: issuance.NewItem(paths, true)})

	paths[0] = "README.md"
	got, _ := result.ReadableFilePaths()
	got[0] = "README.md"

	if again, _ := result.ReadableFilePaths(); again[0] != "gates.yaml" {
		t.Errorf("ReadableFilePaths()[0] = %q after modifying the passed and returned slices, want gates.yaml", again[0])
	}
}
