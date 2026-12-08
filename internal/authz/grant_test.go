package authz_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

//trace:checks AC-ISSUANCE-010
func TestGrant(t *testing.T) {
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	caller := mustNewCaller(t, allowedOwnerID)
	requested := map[string]string{"contents": "write", "issues": "write"}
	req := mustTokenRequest(t, []string{"Example-Org/App", "example-org/lib"}, requested)
	inst := mustNewInstallation(t, allowedOwnerID, false)

	grant, err := authz.Grant(authenticatedTokenRequest(caller, callerClaims, req), authz.NewConfig(owner, mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), inst)
	if err != nil {
		t.Fatalf("Grant() returned error: %v", err)
	}
	if grant.InstallationID().Int64() != installationID {
		t.Errorf("InstallationID() = %d, want %d", grant.InstallationID().Int64(), installationID)
	}
	assertRepositories(t, grant.Repositories(), []string{"Example-Org/App", "example-org/lib"})
	want, err := permission.NewPermissions(requested)
	if err != nil {
		t.Fatalf("NewPermissions returned error: %v", err)
	}
	if !grant.Permissions().Equal(want) {
		t.Error("Permissions() is not equal to the requested permissions")
	}
	// 適用しないデプロイの発行許可は、照合で読んだリポジトリの Repository ID と比べさせない
	if ids, ok := grant.ReadRepositoryIDs(); ok {
		t.Errorf("ReadRepositoryIDs() = %v, true, want no repository ids", ids)
	}
}

// 発行上限が高い水準だけを含む権限名の低い水準の要求で、発行許可の Permissions が上限の水準に上がらないことを確かめる。
//
//trace:checks AC-AUTHZ-009
func TestGrant_KeepsRequestedLevelBelowIssuableLevel(t *testing.T) {
	requested := map[string]string{"issues": "read"}
	req := mustTokenRequest(t, []string{"Example-Org/app"}, requested)

	grant, err := authz.Grant(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if err != nil {
		t.Fatalf("Grant() returned error: %v", err)
	}
	want, err := permission.NewPermissions(requested)
	if err != nil {
		t.Fatalf("NewPermissions returned error: %v", err)
	}
	if !grant.Permissions().Equal(want) {
		t.Error("Permissions() is not equal to the requested permissions")
	}
}

//trace:checks AC-AUTHZ-004 AC-AUTHZ-009
func TestGrant_Denied(t *testing.T) {
	tests := []struct {
		name          string
		callerOwnerID int64
		permissions   map[string]string
		installation  func(t *testing.T) authz.Installation
		want          failure.Kind
		notWant       failure.Kind
		// 監査記録で満たさなかった条件を読み取れることを確かめる
		wantReason string
	}{
		{
			name:          "installation owner id different from allowed owner id is denied as installation unavailable",
			callerOwnerID: allowedOwnerID,
			permissions:   contentsRead,
			installation:  func(t *testing.T) authz.Installation { return mustNewInstallation(t, 2002, false) },
			want:          failure.KindInstallationUnavailable,
			notWant:       failure.KindAuthorizationDenied,
			wantReason:    "installation owner id",
		},
		{
			name:          "suspended installation is denied as installation unavailable",
			callerOwnerID: allowedOwnerID,
			permissions:   contentsRead,
			installation:  func(t *testing.T) authz.Installation { return mustNewInstallation(t, allowedOwnerID, true) },
			want:          failure.KindInstallationUnavailable,
			notWant:       failure.KindAuthorizationDenied,
			wantReason:    "suspended",
		},
		{
			name:          "permission outside issuable permissions with usable installation is denied as authorization denied",
			callerOwnerID: allowedOwnerID,
			permissions:   map[string]string{"deployments": "read"},
			installation:  func(t *testing.T) authz.Installation { return mustNewInstallation(t, allowedOwnerID, false) },
			want:          failure.KindAuthorizationDenied,
			notWant:       failure.KindInstallationUnavailable,
			wantReason:    "issuable permissions",
		},
		{
			name:          "request failing both authorization and installation validity is denied as authorization denied",
			callerOwnerID: 2002,
			permissions:   contentsRead,
			installation:  func(t *testing.T) authz.Installation { return mustNewInstallation(t, 2002, true) },
			want:          failure.KindAuthorizationDenied,
			notWant:       failure.KindInstallationUnavailable,
		},
	}
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	issuablePermissions := mustNewIssuablePermissions(t, issuablePermissionNotations...)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			caller := mustNewCaller(t, tt.callerOwnerID)
			req := mustTokenRequest(t, []string{"Example-Org/app"}, tt.permissions)
			_, err := authz.Grant(authenticatedTokenRequest(caller, callerClaims, req), authz.NewConfig(owner, issuablePermissions, noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), tt.installation(t))
			if !hasKind(err, tt.want) {
				t.Fatalf("Grant() error = %v, want %v", err, tt.want)
			}
			if hasKind(err, tt.notWant) {
				t.Errorf("Grant() error = %v, must not be %v", err, tt.notWant)
			}
			if !strings.Contains(err.Error(), tt.wantReason) {
				t.Errorf("Grant() error = %q, want it to contain %q", err, tt.wantReason)
			}
		})
	}
}

// Grant も保護対象の条件を判定し直すこと（INV-011）を、有効な Installation で確かめる。
//
//trace:checks AC-AUTHZ-011
func TestGrant_DeniedByProtectedRepositories(t *testing.T) {
	req := mustTokenRequest(t, []string{"Example-Org/vault"}, contentsRead)
	_, err := authz.Grant(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), testProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, allowedOwnerID, false))
	if !hasKind(err, failure.KindAuthorizationDenied) {
		t.Fatalf("Grant() error = %v, want %v", err, failure.KindAuthorizationDenied)
	}
	if !strings.Contains(err.Error(), "protected repositories") {
		t.Errorf("Grant() error = %q, want it to contain %q", err, "protected repositories")
	}
}

func TestGrant_ErrorDoesNotContainValues(t *testing.T) {
	const installationOwnerID = 987654321
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	caller := mustNewCaller(t, allowedOwnerID)
	req := mustTokenRequest(t, []string{"Example-Org/app"}, contentsRead)
	_, err := authz.Grant(authenticatedTokenRequest(caller, callerClaims, req), authz.NewConfig(owner, mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), mustNewInstallation(t, installationOwnerID, false))
	if err == nil {
		t.Fatal("Grant() returned no error")
	}
	for _, s := range []string{strconv.Itoa(installationID), strconv.Itoa(installationOwnerID), strconv.Itoa(allowedOwnerID)} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("error %q contains value %q", err, s)
		}
	}
}

// 適用するデプロイで、リポジトリポリシーの条件を判定しない発行許可を確定させない（INV-011）。
//
//trace:checks AC-AUTHZ-017
func TestGrant_RepositoryPolicyEnforcementMismatchIsInternalFailure(t *testing.T) {
	tests := []struct {
		name        string
		enforcement authz.RepositoryPolicyEnforcement
		wantReason  string
	}{
		{
			name:        "request under repository policy enforcement is an internal failure",
			enforcement: authz.RepositoryPolicyEnforced,
			wantReason:  "internal failure: token grant requires repository policies under repository policy enforcement",
		},
	}
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	issuablePermissions := mustNewIssuablePermissions(t, issuablePermissionNotations...)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := mustTokenRequest(t, []string{"Example-Org/app"}, contentsRead)
			grant, err := authz.Grant(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(owner, issuablePermissions, noProtectedRepositories(t), tt.enforcement), mustNewInstallation(t, allowedOwnerID, false))
			if !hasKind(err, failure.KindInternalFailure) {
				t.Fatalf("Grant() error = %v, want %v", err, failure.KindInternalFailure)
			}
			if err.Error() != tt.wantReason {
				t.Errorf("Grant() error = %q, want %q", err, tt.wantReason)
			}
			if !grant.IsZero() {
				t.Error("Grant() returned a non-zero TokenGrant with an error")
			}
		})
	}
}

// policyAllowedPermissions は、テストのリポジトリポリシーの許可 Caller の権限の上限である。
// 発行上限より高い水準（pull_requests:write）を含み、発行上限が含む組（issues:write）を含まない。
var policyAllowedPermissions = map[string]string{"contents": "write", "pull_requests": "write"}

//trace:checks AC-AUTHZ-014
func TestGrantWithRepositoryPolicies(t *testing.T) {
	requested := map[string]string{"contents": "write"}
	req := mustTokenRequest(t, []string{"Example-Org/App", "example-org/lib"}, requested)
	allowing := repositoryPolicyAllowing(t, callerRepositoryID, callerRepository, policyAllowedPermissions)
	readings := []authz.RepositoryPolicyReading{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, "Example-Org/App"), mustRepositoryID(t, 7001), allowing),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, "example-org/lib"), mustRepositoryID(t, 7002), allowing),
	}

	grant, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), readings)
	if err != nil {
		t.Fatalf("GrantWithRepositoryPolicies() returned error: %v", err)
	}
	if grant.InstallationID().Int64() != installationID {
		t.Errorf("InstallationID() = %d, want %d", grant.InstallationID().Int64(), installationID)
	}
	assertRepositories(t, grant.Repositories(), []string{"Example-Org/App", "example-org/lib"})
	want, err := permission.NewPermissions(requested)
	if err != nil {
		t.Fatalf("NewPermissions returned error: %v", err)
	}
	if !grant.Permissions().Equal(want) {
		t.Error("Permissions() is not equal to the requested permissions")
	}
	// 対象の順に、各対象のリポジトリポリシーを読んだリポジトリの Repository ID を持つ
	ids, ok := grant.ReadRepositoryIDs()
	if !ok {
		t.Fatal("ReadRepositoryIDs() returned no repository ids")
	}
	if got, want := repositoryIDValues(ids), []int64{7001, 7002}; !slices.Equal(got, want) {
		t.Errorf("ReadRepositoryIDs() = %v, want %v", got, want)
	}
}

// Caller の自分のリポジトリも、ほかの対象と同じくリポジトリポリシーで判定し、許されれば発行する。
//
//trace:checks AC-AUTHZ-014
func TestGrantWithRepositoryPolicies_CallerOwnRepository(t *testing.T) {
	req := mustTokenRequest(t, []string{callerRepository}, contentsRead)
	allowing := repositoryPolicyAllowing(t, callerRepositoryID, callerRepository, policyAllowedPermissions)

	grant, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), readingsOf(t, []string{callerRepository}, []repositorypolicy.State{allowing}))
	if err != nil {
		t.Fatalf("GrantWithRepositoryPolicies() returned error: %v", err)
	}
	assertRepositories(t, grant.Repositories(), []string{callerRepository})
}

// 拒否の理由の区別と文言は repositorypolicy が検証する。ここでは、対象の位置を添えた拒否、読み取り結果の件数と順序、条件の順序を確かめる。
//
//trace:checks AC-AUTHZ-014 AC-AUTHZ-015 AC-AUTHZ-016
func TestGrantWithRepositoryPolicies_Denied(t *testing.T) {
	allowing := repositoryPolicyAllowing(t, callerRepositoryID, callerRepository, policyAllowedPermissions)
	notMatching := repositoryPolicyAllowing(t, 9009, "Example-Org/other-tools", policyAllowedPermissions)
	tests := []struct {
		name         string
		repositories []string
		permissions  map[string]string
		protected    bool
		enforcement  authz.RepositoryPolicyEnforcement
		suspended    bool
		policyStates []repositorypolicy.State
		// readRepositories は、読み取り結果の対象の完全名である。空なら repositories と同じにする
		readRepositories []string
		want             failure.Kind
		notWant          failure.Kind
		wantReason       string
	}{
		{
			name:         "second repository whose policy has no matching allowed caller is denied with its position",
			repositories: []string{"Example-Org/app", "Example-Org/lib"}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{allowing, notMatching},
			wantReason:   "authorization denied: repositories[1]: repository policy has no allowed caller",
		},
		{
			name:         "first and second repositories whose policies deny are denied by the first",
			repositories: []string{"Example-Org/app", "Example-Org/lib"}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{repositorypolicy.PolicyNotFound(), repositorypolicy.PolicyNotFile()},
			wantReason:   "authorization denied: repositories[0]: repository policy is not found",
		},
		{
			name:         "zero repository policy state is an internal failure as not initialized",
			repositories: []string{"Example-Org/app"}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{{}},
			want:         failure.KindInternalFailure,
			notWant:      failure.KindAuthorizationDenied,
			wantReason:   "internal failure: repositories[0]: repository policy state is not initialized",
		},
		{
			name:         "one fewer repository policy reading than repositories is an internal failure",
			repositories: []string{"Example-Org/app", "Example-Org/lib"}, permissions: contentsRead,
			enforcement:      authz.RepositoryPolicyEnforced,
			policyStates:     []repositorypolicy.State{allowing},
			readRepositories: []string{"Example-Org/app"},
			want:             failure.KindInternalFailure,
			notWant:          failure.KindAuthorizationDenied,
			wantReason:       "internal failure: repository policy readings count does not match repositories",
		},
		{
			name:         "one more repository policy reading than repositories is an internal failure",
			repositories: []string{"Example-Org/app"}, permissions: contentsRead,
			enforcement:      authz.RepositoryPolicyEnforced,
			policyStates:     []repositorypolicy.State{allowing, allowing},
			readRepositories: []string{"Example-Org/app", "Example-Org/lib"},
			want:             failure.KindInternalFailure,
			notWant:          failure.KindAuthorizationDenied,
			wantReason:       "internal failure: repository policy readings count does not match repositories",
		},
		{
			name:         "repository policy readings in another order than repositories are an internal failure",
			repositories: []string{"Example-Org/app", "Example-Org/lib"}, permissions: contentsRead,
			enforcement:      authz.RepositoryPolicyEnforced,
			policyStates:     []repositorypolicy.State{allowing, allowing},
			readRepositories: []string{"Example-Org/lib", "Example-Org/app"},
			want:             failure.KindInternalFailure,
			notWant:          failure.KindAuthorizationDenied,
			wantReason:       "internal failure: repository policy readings are not in the order of repositories",
		},
		{
			name:         "caller own repository whose policy does not allow the caller is denied",
			repositories: []string{callerRepository}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{notMatching},
			wantReason:   "authorization denied: repositories[0]: repository policy has no allowed caller",
		},
		{
			name:         "protected repository allowed by protected repositories but not by its policy is denied by the policy",
			repositories: []string{"Example-Org/app"}, permissions: map[string]string{"contents": "write"},
			protected:    true,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{notMatching},
			wantReason:   "authorization denied: repositories[0]: repository policy has no allowed caller",
		},
		{
			name:         "protected repository allowed by its policy but not by protected repositories is denied by protected repositories",
			repositories: []string{"Example-Org/vault"}, permissions: contentsRead,
			protected:    true,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{allowing},
			wantReason:   "matches protected repositories[",
		},
		{
			name:         "permission within issuable permissions but outside the permission limit of the policy is denied by the policy",
			repositories: []string{"Example-Org/app"}, permissions: map[string]string{"issues": "write"},
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{allowing},
			wantReason:   "authorization denied: repositories[0]: repository policy has allowed callers matching all claim conditions, but permissions are not within",
		},
		{
			name:         "permission within the permission limit of the policy but outside issuable permissions is denied by issuable permissions",
			repositories: []string{"Example-Org/app"}, permissions: map[string]string{"pull_requests": "write"},
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{allowing},
			wantReason:   "authorization denied: permissions are not within issuable permissions",
		},
		{
			name:         "request failing the owner name and its policy is denied by the owner name",
			repositories: []string{"other-org/app"}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{notMatching},
			wantReason:   "repositories[0] owner name",
		},
		{
			name:         "suspended installation with a denying policy is denied as installation unavailable",
			repositories: []string{"Example-Org/app"}, permissions: contentsRead,
			suspended:    true,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: []repositorypolicy.State{notMatching},
			want:         failure.KindInstallationUnavailable,
			notWant:      failure.KindAuthorizationDenied,
			wantReason:   "suspended",
		},
		{
			name:         "suspended installation with fewer repository policy readings is denied as installation unavailable",
			repositories: []string{"Example-Org/app", "Example-Org/lib"}, permissions: contentsRead,
			suspended:        true,
			enforcement:      authz.RepositoryPolicyEnforced,
			policyStates:     []repositorypolicy.State{allowing},
			readRepositories: []string{"Example-Org/app"},
			want:             failure.KindInstallationUnavailable,
			notWant:          failure.KindAuthorizationDenied,
			wantReason:       "suspended",
		},
		{
			name:         "request without repository policy enforcement is an internal failure",
			repositories: []string{"Example-Org/app"}, permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyNotEnforced,
			policyStates: []repositorypolicy.State{allowing},
			want:         failure.KindInternalFailure,
			notWant:      failure.KindAuthorizationDenied,
			wantReason:   "internal failure: repository policies are not used without repository policy enforcement",
		},
		{
			name:         "11 repositories allowed by their policies are denied by the count limit",
			repositories: repositoriesOf(11), permissions: contentsRead,
			enforcement:  authz.RepositoryPolicyEnforced,
			policyStates: repeatPolicyState(11, allowing),
			wantReason:   "authorization denied: repositories count exceeds the limit under repository policy enforcement",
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
			want, notWant := tt.want, tt.notWant
			if want == 0 {
				want, notWant = failure.KindAuthorizationDenied, failure.KindInstallationUnavailable
			}
			readRepositories := tt.readRepositories
			if readRepositories == nil {
				readRepositories = tt.repositories
			}
			req := mustTokenRequest(t, tt.repositories, tt.permissions)
			grant, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), authz.NewConfig(owner, issuablePermissions, protectedRepositories, tt.enforcement), mustNewInstallation(t, allowedOwnerID, tt.suspended), readingsOf(t, readRepositories, tt.policyStates))
			if !hasKind(err, want) {
				t.Fatalf("GrantWithRepositoryPolicies() error = %v, want %v", err, want)
			}
			if hasKind(err, notWant) {
				t.Errorf("GrantWithRepositoryPolicies() error = %v, must not be %v", err, notWant)
			}
			if !strings.Contains(err.Error(), tt.wantReason) {
				t.Errorf("GrantWithRepositoryPolicies() error = %q, want it to contain %q", err, tt.wantReason)
			}
			if !grant.IsZero() {
				t.Error("GrantWithRepositoryPolicies() returned a non-zero TokenGrant with an error")
			}
		})
	}
}

func TestGrantWithRepositoryPolicies_ErrorDoesNotContainValues(t *testing.T) {
	const (
		secretCallerID        = 7654321
		secretCallerName      = "secret-caller"
		secretAllowedCallerID = 1234567
		secretAllowedCaller   = "secret-allowed"
		secretTarget          = "Example-Org/secret-target" //nolint:gosec // 資格情報ではなく、漏れを探すための目印である
	)
	tests := []struct {
		name        string
		policyState repositorypolicy.State
	}{
		{name: "policy without matching allowed caller does not reveal the policy and the claims", policyState: repositoryPolicyAllowing(t, secretAllowedCallerID, "Example-Org/"+secretAllowedCaller, contentsRead)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := mustTokenRequest(t, []string{secretTarget}, contentsRead)
			claims := callerClaimsWith(map[string]string{"repository_id": strconv.Itoa(secretCallerID), "repository": "Example-Org/" + secretCallerName})
			_, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), claims, req), authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), readingsOf(t, []string{secretTarget}, []repositorypolicy.State{tt.policyState}))
			if err == nil {
				t.Fatal("GrantWithRepositoryPolicies() returned no error")
			}
			for _, s := range []string{strconv.Itoa(secretCallerID), secretCallerName, strconv.Itoa(secretAllowedCallerID), secretAllowedCaller, "secret-target", allowedOwnerName} {
				if strings.Contains(err.Error(), s) {
					t.Errorf("error %q contains value %q", err, s)
				}
			}
		})
	}
}

// 読んだリポジトリの Repository ID を持たない読み取り結果は、構築関数を経ていない呼び出し側の誤りで、照合で比べる相手にならないため、状態によらず内部障害で拒否する。
func TestGrantWithRepositoryPolicies_ReadingOfZeroRepositoryIDIsInternalFailure(t *testing.T) {
	allowing := repositoryPolicyAllowing(t, callerRepositoryID, callerRepository, policyAllowedPermissions)
	reading := authz.NewRepositoryPolicyReading(mustParseFullName(t, "Example-Org/app"), githubid.RepositoryID{}, allowing)
	req := mustTokenRequest(t, []string{"Example-Org/app"}, contentsRead)

	grant, err := authz.GrantWithRepositoryPolicies(authenticatedTokenRequest(mustNewCaller(t, allowedOwnerID), callerClaims, req), testConfig(t, authz.RepositoryPolicyEnforced), mustNewInstallation(t, allowedOwnerID, false), []authz.RepositoryPolicyReading{reading})
	if !hasKind(err, failure.KindInternalFailure) {
		t.Fatalf("GrantWithRepositoryPolicies() error = %v, want %v", err, failure.KindInternalFailure)
	}
	if want := "internal failure: repository policy reading is not initialized"; err.Error() != want {
		t.Errorf("GrantWithRepositoryPolicies() error = %q, want %q", err, want)
	}
	if !grant.IsZero() {
		t.Error("GrantWithRepositoryPolicies() returned a non-zero TokenGrant with an error")
	}
}

// repositoryPolicyAllowing は、repository_id と repository の Claim の条件だけを持つ許可 Caller を 1 つ持つ、有効なリポジトリポリシーの状態を作る。
func repositoryPolicyAllowing(t *testing.T, repositoryID int64, repository string, permissions map[string]string) repositorypolicy.State {
	t.Helper()
	return repositorypolicy.ValidPolicy(repositorypolicy.New(mustNewAllowedCallers(t, repositoryID, repository, permissions)))
}

// repeatPolicyState は、n 件の対象のすべてに同じリポジトリポリシーの状態を並べる。
func repeatPolicyState(n int, state repositorypolicy.State) []repositorypolicy.State {
	states := make([]repositorypolicy.State, n)
	for i := range states {
		states[i] = state
	}
	return states
}
