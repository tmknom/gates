package authz_test

import (
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/authz"
)

func TestTokenGrant_IsZero(t *testing.T) {
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	caller := mustNewCaller(t, allowedOwnerID)
	req := mustTokenRequest(t, []string{"Example-Org/app"}, contentsRead)
	grant, err := authz.Grant(authenticatedTokenRequest(caller, callerClaims, req), authz.NewConfig(owner, mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("Grant() returned error: %v", err)
	}

	if grant.IsZero() {
		t.Error("IsZero() = true for the TokenGrant created by Grant")
	}
	if !(authz.TokenGrant{}).IsZero() {
		t.Error("IsZero() = false for the zero TokenGrant")
	}
}

func TestTokenGrant_RepositoriesCannotBeModifiedByCaller(t *testing.T) {
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	caller := mustNewCaller(t, allowedOwnerID)
	req := mustTokenRequest(t, []string{"Example-Org/app", "Example-Org/lib"}, contentsRead)
	grant, err := authz.Grant(authenticatedTokenRequest(caller, callerClaims, req), authz.NewConfig(owner, mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("Grant() returned error: %v", err)
	}
	got := grant.Repositories()
	got[0] = got[1]
	assertRepositories(t, grant.Repositories(), []string{"Example-Org/app", "Example-Org/lib"})
}

func TestTokenGrant_ReadRepositoryIDsCannotBeModifiedByCaller(t *testing.T) {
	allowing := repositoryPolicyAllowing(t, callerRepositoryID, callerRepository, contentsRead)
	repositories := []string{"Example-Org/app", "Example-Org/lib"}
	grant, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, mustTokenRequest(t, repositories, contentsRead)), testConfig(t, authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), readingsOf(t, repositories, repeatPolicyState(2, allowing)))
	if err != nil {
		t.Fatalf("GrantWithRepositoryPolicies() returned error: %v", err)
	}
	got, _ := grant.ReadRepositoryIDs()
	got[0] = got[1]
	ids, _ := grant.ReadRepositoryIDs()
	if got, want := repositoryIDValues(ids), []int64{7001, 7002}; !slices.Equal(got, want) {
		t.Errorf("ReadRepositoryIDs() = %v, want %v", got, want)
	}
}
