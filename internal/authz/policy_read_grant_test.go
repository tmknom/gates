package authz_test

import (
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
)

func TestGrantPolicyRead(t *testing.T) {
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	req := mustTokenRequest(t, []string{"Example-Org/App", "example-org/lib"}, map[string]string{"contents": "write", "issues": "write"})

	grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(owner, mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("GrantPolicyRead() returned error: %v", err)
	}
	if grant.InstallationID().Int64() != installationID {
		t.Errorf("InstallationID() = %d, want %d", grant.InstallationID().Int64(), installationID)
	}
	assertRepositories(t, grant.Repositories(), []string{"Example-Org/App", "example-org/lib"})
	// 要求の Permissions によらず、ポリシー読み取り許可の Permissions は single_file:read だけである
	if !grant.Permissions().Equal(permission.PolicyRead()) {
		t.Error("Permissions() is not single_file:read only")
	}
}

func TestGrantPolicyRead_Denied(t *testing.T) {
	tests := []struct {
		name          string
		callerOwnerID int64
		repository    string
		permissions   map[string]string
		protected     bool
		inst          func(t *testing.T) authz.Installation
		want          failure.Kind
		wantReason    string
	}{
		{
			name:          "installation owner id different from allowed owner id is denied as installation unavailable",
			callerOwnerID: allowedOwnerID,
			repository:    "Example-Org/app",
			permissions:   contentsRead,
			inst:          func(t *testing.T) authz.Installation { return mustNewInstallation(t, 2002, false) },
			want:          failure.KindInstallationUnavailable,
			wantReason:    "installation owner id",
		},
		{
			name:          "suspended installation is denied as installation unavailable",
			callerOwnerID: allowedOwnerID,
			repository:    "Example-Org/app",
			permissions:   contentsRead,
			inst:          func(t *testing.T) authz.Installation { return mustNewInstallation(t, allowedOwnerID, true) },
			want:          failure.KindInstallationUnavailable,
			wantReason:    "suspended",
		},
		{
			name:          "permission outside issuable permissions is denied as authorization denied",
			callerOwnerID: allowedOwnerID,
			repository:    "Example-Org/app",
			permissions:   map[string]string{"deployments": "read"},
			inst:          func(t *testing.T) authz.Installation { return mustNewInstallation(t, allowedOwnerID, false) },
			want:          failure.KindAuthorizationDenied,
			wantReason:    "issuable permissions",
		},
		{
			name:          "protected repository without allowed caller is denied as authorization denied",
			callerOwnerID: allowedOwnerID,
			repository:    "Example-Org/vault",
			permissions:   contentsRead,
			protected:     true,
			inst:          func(t *testing.T) authz.Installation { return mustNewInstallation(t, allowedOwnerID, false) },
			want:          failure.KindAuthorizationDenied,
			wantReason:    "protected repositories",
		},
	}
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	issuablePermissions := mustNewIssuablePermissions(t, issuablePermissionNotations...)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			protectedRepositories := noProtectedRepositories(t)
			if tt.protected {
				protectedRepositories = testProtectedRepositories(t)
			}
			req := mustTokenRequest(t, []string{tt.repository}, tt.permissions)
			grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, tt.callerOwnerID), callerClaims, req), authz.NewConfig(owner, issuablePermissions, protectedRepositories, authz.RepositoryPolicyEnforced), tt.inst(t))
			if !hasKind(err, tt.want) {
				t.Fatalf("GrantPolicyRead() error = %v, want %v", err, tt.want)
			}
			if !strings.Contains(err.Error(), tt.wantReason) {
				t.Errorf("GrantPolicyRead() error = %q, want it to contain %q", err, tt.wantReason)
			}
			if !grant.IsZero() {
				t.Error("GrantPolicyRead() returned a non-zero PolicyReadGrant with an error")
			}
		})
	}
}

// ポリシー読み取り許可は、リポジトリポリシーを適用するデプロイでだけ確定する（INV-020）。
//
//trace:checks AC-AUTHZ-017
func TestGrantPolicyRead_WithoutRepositoryPolicyEnforcementIsInternalFailure(t *testing.T) {
	tests := []struct {
		name      string
		suspended bool
	}{
		{name: "request without repository policy enforcement is an internal failure"},
		{name: "request without repository policy enforcement to a suspended installation is an internal failure by the enforcement", suspended: true},
	}
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	issuablePermissions := mustNewIssuablePermissions(t, issuablePermissionNotations...)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := mustTokenRequest(t, repositoriesOf(1), contentsRead)
			grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(owner, issuablePermissions, noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, allowedOwnerID, tt.suspended))
			if !hasKind(err, failure.KindInternalFailure) {
				t.Fatalf("GrantPolicyRead() error = %v, want %v", err, failure.KindInternalFailure)
			}
			if want := "internal failure: policy read grant requires repository policy enforcement"; err.Error() != want {
				t.Errorf("GrantPolicyRead() error = %q, want %q", err, want)
			}
			if !grant.IsZero() {
				t.Error("GrantPolicyRead() returned a non-zero PolicyReadGrant with an error")
			}
		})
	}
}

//trace:checks AC-AUTHZ-017
func TestGrantPolicyRead_DeniedByRepositoryCountLimit(t *testing.T) {
	req := mustTokenRequest(t, repositoriesOf(11), contentsRead)
	grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if !hasKind(err, failure.KindAuthorizationDenied) {
		t.Fatalf("GrantPolicyRead() error = %v, want %v", err, failure.KindAuthorizationDenied)
	}
	if want := "authorization denied: repositories count exceeds the limit under repository policy enforcement"; err.Error() != want {
		t.Errorf("GrantPolicyRead() error = %q, want %q", err, want)
	}
	if !grant.IsZero() {
		t.Error("GrantPolicyRead() returned a non-zero PolicyReadGrant with an error")
	}
}

func TestPolicyReadGrant_IsZero(t *testing.T) {
	grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, mustTokenRequest(t, []string{"Example-Org/app"}, contentsRead)), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("GrantPolicyRead() returned error: %v", err)
	}
	if grant.IsZero() {
		t.Error("IsZero() = true for the PolicyReadGrant created by GrantPolicyRead")
	}
	if !(authz.PolicyReadGrant{}).IsZero() {
		t.Error("IsZero() = false for the zero PolicyReadGrant")
	}
}

func TestPolicyReadGrant_RepositoriesCannotBeModifiedByCaller(t *testing.T) {
	grant, err := authz.GrantPolicyRead(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, mustTokenRequest(t, []string{"Example-Org/app", "Example-Org/lib"}, contentsRead)), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("GrantPolicyRead() returned error: %v", err)
	}
	got := grant.Repositories()
	got[0] = got[1]
	assertRepositories(t, grant.Repositories(), []string{"Example-Org/app", "Example-Org/lib"})
}
