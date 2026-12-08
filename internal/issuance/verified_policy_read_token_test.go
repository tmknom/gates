package issuance_test

import (
	"testing"

	"github.com/tmknom/gates/internal/issuance"
)

func TestVerifiedPolicyReadToken_TargetsCopiesValue(t *testing.T) {
	verified, reason, denied := issuance.VerifyPolicyReadToken(issuance.NewResult(recordedPolicyReadItems(t)), policyReadGrant(t), allowedOwner(t), noProtectedRepositories(t), now)
	if denied {
		t.Fatalf("VerifyPolicyReadToken denied: %s", reason)
	}
	targets := verified.Targets()
	targets[0] = targets[1]

	if got := verified.Targets()[0].RepositoryID().Int64(); got != repositoryIDB {
		t.Errorf("Targets()[0].RepositoryID() = %d after modifying the returned slice, want %d", got, repositoryIDB)
	}
}
