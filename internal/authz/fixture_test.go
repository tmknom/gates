package authz_test

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/stringclaims"
)

const (
	allowedOwnerID   = 1001
	allowedOwnerName = "Example-Org"
)

const installationID = 5005

// callerRepositoryID は、mustNewCaller が作る Caller のリポジトリの ID である。
// callerRepository は、そのリポジトリの完全名である。どちらも callerClaims の値で、この Caller の要求は testProtectedRepositories の許可 Caller に当たる。
const (
	callerRepositoryID = 3003
	callerRepository   = allowedOwnerName + "/deploy-tools"
)

// callerClaims は、mustNewCaller が作る Caller を確定した JWT の文字列の Claim の集合である。
var callerClaims = callerClaimsWith(nil)

var contentsRead = map[string]string{"contents": "read"}

// issuablePermissionNotations は、テストの発行上限である。同じ権限名の複数の水準（`contents`）、高い水準だけを含む権限名（`issues:write`）、
// 低い水準だけを含む権限名（`pull_requests:read`）、付随権限の組を含む。
var issuablePermissionNotations = []string{"contents:read", "contents:write", "issues:write", "pull_requests:read", "metadata:read"}

func mustNewAllowedOwner(t *testing.T, id int64, name string) authz.AllowedOwner {
	t.Helper()
	o, err := authz.NewAllowedOwner(id, name, authz.OwnerTypeOrganization)
	if err != nil {
		t.Fatalf("NewAllowedOwner returned error: %v", err)
	}
	return o
}

func mustNewIssuablePermissions(t *testing.T, notations ...string) permission.IssuablePermissions {
	t.Helper()
	issuablePermissions, err := permission.NewIssuablePermissions(notations)
	if err != nil {
		t.Fatalf("NewIssuablePermissions(%v) returned error: %v", notations, err)
	}
	return issuablePermissions
}

func mustNewCaller(t *testing.T, ownerID int64) caller.Caller {
	t.Helper()
	c, _, ok := caller.NewCaller(ownerID, callerRepositoryID, 4004, 1, caller.WorkflowTriggerAttributes{})
	if !ok {
		t.Fatal("NewCaller returned not ok")
	}
	return c
}

// authenticatedTokenRequest は、Caller、文字列の Claim の集合、発行要求から認証済みの発行要求を作る。
// 認証済みの Caller は OIDC Verifier だけが作るが、テストは Claim の集合だけを変えて許可 Caller との一致を変えるため、組を直接作る。
func authenticatedTokenRequest(c caller.Caller, claims stringclaims.StringClaims, req request.TokenRequest) authz.AuthenticatedTokenRequest {
	return authz.NewAuthenticatedTokenRequest(caller.NewAuthenticated(c, claims), req)
}

// testConfig は、許可オーナー、テストの発行上限、保護対象のない一覧と、enforcement からなる認可の固定設定を作る。
func testConfig(t *testing.T, enforcement authz.RepositoryPolicyEnforcement) authz.Config {
	t.Helper()
	return authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), enforcement)
}

// callerClaimsWith は、callerClaims の Claim を overrides で上書きした文字列の Claim の集合を作る。許可 Caller との一致を変えるため。
func callerClaimsWith(overrides map[string]string) stringclaims.StringClaims {
	claims := map[string]string{"repository_id": strconv.Itoa(callerRepositoryID), "repository": callerRepository, "ref": "refs/heads/main"}
	maps.Copy(claims, overrides)
	return stringclaims.New(claims)
}

// testProtectedRepositories は、テストの保護対象の一覧である。
// 許可 Caller のある保護対象 app と、許可 Caller のない保護対象 vault を持つ。
// 許可 Caller の権限の上限は、発行上限より高い水準（pull_requests:write）を含み、発行上限が含む組（issues:write）を含まない。
func testProtectedRepositories(t *testing.T) protected.Repositories {
	t.Helper()
	return mustNewProtectedRepositories(t,
		protected.NewRepository(mustRepositoryID(t, 200), "app", mustNewAllowedCallers(t, callerRepositoryID, callerRepository, map[string]string{"contents": "write", "pull_requests": "write"})),
		protected.NewRepository(mustRepositoryID(t, 201), "vault", allowedcaller.Set{}),
	)
}

// noProtectedRepositories は、保護対象のない一覧である。保護対象の条件の外の規則を確かめるテストが使う。
func noProtectedRepositories(t *testing.T) protected.Repositories {
	t.Helper()
	return mustNewProtectedRepositories(t)
}

func mustNewProtectedRepositories(t *testing.T, repositories ...protected.Repository) protected.Repositories {
	t.Helper()
	r, invalid := protected.NewRepositories(repositories)
	if invalid != nil {
		t.Fatalf("NewRepositories returned %+v", invalid)
	}
	return r
}

// mustNewAllowedCallers は、repository_id と repository の Claim の条件だけを持つ許可 Caller を 1 つ持つ集合を作る。
func mustNewAllowedCallers(t *testing.T, repositoryID int64, repository string, levels map[string]string) allowedcaller.Set {
	t.Helper()
	condition, invalid := allowedcaller.NewClaimCondition([]allowedcaller.ClaimConditionPair{{Name: "repository_id", Value: strconv.FormatInt(repositoryID, 10)}, {Name: "repository", Value: repository}})
	if invalid != nil {
		t.Fatalf("NewClaimCondition returned %+v", invalid)
	}
	entries := make([]permission.LimitEntry, 0, len(levels))
	for name, level := range levels {
		entries = append(entries, permission.LimitEntry{Name: name, Level: level})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		t.Fatalf("NewLimit(%v) returned error: %v", levels, err)
	}
	set, duplicate := allowedcaller.NewSet([]allowedcaller.AllowedCaller{allowedcaller.NewAllowedCaller(condition, limit)})
	if duplicate != nil {
		t.Fatalf("NewSet returned duplicates %v", duplicate.Indexes)
	}
	return set
}

func mustRepositoryID(t *testing.T, value int64) githubid.RepositoryID {
	t.Helper()
	id, err := githubid.NewRepositoryID(value)
	if err != nil {
		t.Fatalf("NewRepositoryID(%d) returned error: %v", value, err)
	}
	return id
}

// mustTokenRequest は、TokenRequest を Validate でしか作れないため、Payload を組み立てて形式検証を通す。
func mustTokenRequest(t *testing.T, repositories []string, permissions map[string]string) request.TokenRequest {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"version":      1,
		"id_token":     "header.payload.signature",
		"repositories": repositories,
		"permissions":  permissions,
	})
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}
	_, req, err := request.Validate(b)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	return req
}

func mustNewInstallation(t *testing.T, installationOwnerID int64, suspended bool) authz.Installation {
	t.Helper()
	inst, unmet, ok := authz.NewInstallation(installationID, installationOwnerID, suspended)
	if !ok {
		t.Fatalf("NewInstallation returned %v", unmet)
	}
	return inst
}

// readingsOf は、各対象の完全名と状態から、リポジトリポリシーの読み取り結果を対象の順に作る。
// 読んだリポジトリの Repository ID は、位置 i の対象を 7001+i とする。
func readingsOf(t *testing.T, repositories []string, states []repositorypolicy.State) []authz.RepositoryPolicyReading {
	t.Helper()
	if len(repositories) != len(states) {
		t.Fatalf("readingsOf got %d repositories and %d states", len(repositories), len(states))
	}
	readings := make([]authz.RepositoryPolicyReading, len(states))
	for i, state := range states {
		readings[i] = authz.NewRepositoryPolicyReading(mustParseFullName(t, repositories[i]), mustRepositoryID(t, int64(7001+i)), state)
	}
	return readings
}

func mustParseFullName(t *testing.T, s string) repository.FullName {
	t.Helper()
	f, err := repository.ParseFullName(s)
	if err != nil {
		t.Fatalf("ParseFullName(%q) returned error: %v", s, err)
	}
	return f
}

// repositoryIDValues は、Repository ID の列を値の列にする。期待する値と slices.Equal で比べるため。
func repositoryIDValues(ids []githubid.RepositoryID) []int64 {
	values := make([]int64, len(ids))
	for i, id := range ids {
		values[i] = id.Int64()
	}
	return values
}

// repositoriesOf は、許可オーナーの n 件の対象の完全名を作る。対象の件数の上限の前後を確かめるため。
func repositoriesOf(n int) []string {
	repositories := make([]string, n)
	for i := range repositories {
		repositories[i] = fmt.Sprintf("Example-Org/repo%d", i)
	}
	return repositories
}

func assertRepositories(t *testing.T, got []repository.FullName, want []string) {
	t.Helper()
	// FullName.Equal は大文字小文字を区別しないため、要求どおりの表記が保たれたかは String() の列で比べる
	names := make([]string, len(got))
	for i, f := range got {
		names[i] = f.String()
	}
	if !slices.Equal(names, want) {
		t.Errorf("Repositories() = %v, want %v", names, want)
	}
}

// hasKind は、err が kind の種別の失敗の値かを返す。
func hasKind(err error, kind failure.Kind) bool {
	f, ok := errors.AsType[failure.Failure](err)
	return ok && f.Kind() == kind
}
