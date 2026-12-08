package issuance_test

import (
	"encoding/json/v2"
	"strconv"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/stringclaims"
)

const (
	allowedOwnerID   = 583231
	allowedOwnerName = "allowed-owner"
	otherOwnerID     = 9876543
	installationID   = 12345678
	requestID        = "ABCD:1234:5678:9ABC:DEF0"
	// labeledRequestID は、拒否の理由の GitHub の request ID を、相関 ID と見分けるラベル付きで表す
	labeledRequestID = `github request id "` + requestID + `"`
	repositoryIDA    = 1234567890
	repositoryIDB    = 1234567891

	// tokenMarker は、トークンが出力に漏れていないことを確かめる目印である。
	tokenMarker = "ghs_token-marker" //nolint:gosec // 資格情報ではなく、漏れを探すための目印である
)

// requestedRepositories は、許可の対象である。大文字小文字だけが異なる実効対象を受理することを確かめるため、大文字を含める。
var requestedRepositories = []string{allowedOwnerName + "/repo-b", allowedOwnerName + "/Example-Repo"}

// contentsRead は、調査記録の発行応答を得た要求の Permissions である。
var contentsRead = map[string]string{"contents": "read"}

var (
	// expiresAt は、調査記録の発行応答の有効期限である。
	expiresAt = time.Date(2026, 11, 3, 12, 18, 48, 0, time.UTC)
	// now は、expiresAt の 1 時間前である。
	now = expiresAt.Add(-time.Hour)
)

// recordedItems は、調査記録の発行応答を読み取った発行結果の項目を、ケースごとに書き換えられる形で返す。
// 実効対象は要求と異なる順序で、一方は要求と大文字小文字だけが異なる表記にする。
func recordedItems(t *testing.T) issuance.Items {
	t.Helper()
	return issuance.Items{
		GitHubRequestID:       failure.NewGitHubRequestID(requestID),
		Token:                 issuance.NewItem(issuance.NewInstallationAccessToken(tokenMarker), true),
		ExpiresAt:             issuance.NewItem(expiresAt, true),
		EffectivePermissions:  issuance.NewItem(mustNewPermissions(t, map[string]string{"contents": "read", "metadata": "read"}), true),
		RepositorySelection:   issuance.NewItem(issuance.RepositorySelectionSelected, true),
		EffectiveRepositories: issuance.NewItem(recordedEffectiveRepositories(t), true),
	}
}

// recordedPolicyReadItems は、ポリシー読み取りトークンの発行応答を読み取った発行結果の項目を、ケースごとに書き換えられる形で返す。
// トークン文字列はポリシー読み取りトークンとしてだけ読み、利用者に返すトークンとしては読まない。
func recordedPolicyReadItems(t *testing.T) issuance.Items {
	t.Helper()
	items := recordedItems(t)
	items.Token = issuance.Item[issuance.InstallationAccessToken]{}
	items.PolicyReadToken = issuance.NewItem[issuance.PolicyReadToken](policyReadTokenStub{name: "recorded"}, true)
	items.EffectivePermissions = issuance.NewItem(mustNewPermissions(t, map[string]string{"single_file": "read", "metadata": "read"}), true)
	items.ReadableFilePaths = issuance.NewItem([]string{"gates.yaml"}, true)
	return items
}

// policyReadTokenStub は、ポリシー読み取りトークンの代わりである。型は GitHub Client にあり、照合は値を読まずに運ぶだけのため、運んだ値を見分ける名前だけを持つ。
type policyReadTokenStub struct {
	name string
}

func (policyReadTokenStub) MarkPolicyReadToken() {}

func recordedEffectiveRepositories(t *testing.T) []issuance.EffectiveRepository {
	t.Helper()
	return []issuance.EffectiveRepository{
		effectiveRepository(t, repositoryIDA, allowedOwnerID, allowedOwnerName+"/example-repo"),
		effectiveRepository(t, repositoryIDB, allowedOwnerID, allowedOwnerName+"/repo-b"),
	}
}

func effectiveRepository(t *testing.T, id, ownerID int64, fullName string) issuance.EffectiveRepository {
	t.Helper()
	return issuance.NewEffectiveRepository(id, ownerID, mustParseFullName(t, fullName))
}

// effectiveRepositories は、実効対象の項目を、読み取れた repositories で置き換える。
func effectiveRepositories(repositories ...issuance.EffectiveRepository) issuance.Item[[]issuance.EffectiveRepository] {
	return issuance.NewItem(repositories, true)
}

// permissionsItem は、実効権限の項目を、読み取れた levels で置き換える。
func permissionsItem(t *testing.T, levels map[string]string) issuance.Item[permission.Permissions] {
	t.Helper()
	return issuance.NewItem(mustNewPermissions(t, levels), true)
}

// tokenGrant は、TokenGrant を authz の確定関数でしか作れないため、記録した Installation で Grant を通す。
func tokenGrant(t *testing.T, permissions map[string]string) authz.TokenGrant {
	t.Helper()
	inputs := newGrantInputs(t, requestedRepositories, permissions)
	tokenGrant, err := authz.Grant(inputs.request, authz.NewConfig(allowedOwner(t), inputs.issuablePermissions, noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced), installation(t))
	if err != nil {
		t.Fatalf("Grant returned error: %v", err)
	}
	return tokenGrant
}

// enforcedTokenGrant は、requestedRepositories の各対象のリポジトリポリシーを、対象の順に readIDs の Repository ID のリポジトリで読んだとする発行許可を作る。
// リポジトリポリシーは Caller に contents:read を許す。
func enforcedTokenGrant(t *testing.T, readIDs ...int64) authz.TokenGrant {
	t.Helper()
	state := repositorypolicy.ValidPolicy(repositorypolicy.New(allowingCallers(t)))
	readings := make([]authz.RepositoryPolicyReading, len(requestedRepositories))
	for j, name := range requestedRepositories {
		readings[j] = authz.NewRepositoryPolicyReading(mustParseFullName(t, name), mustRepositoryID(t, readIDs[j]), state)
	}
	inputs := newGrantInputs(t, requestedRepositories, contentsRead)
	tokenGrant, err := authz.GrantWithRepositoryPolicies(inputs.request, authz.NewConfig(allowedOwner(t), inputs.issuablePermissions, noProtectedRepositories(t), authz.RepositoryPolicyEnforced), installation(t), readings)
	if err != nil {
		t.Fatalf("GrantWithRepositoryPolicies returned error: %v", err)
	}
	return tokenGrant
}

// allowingCallers は、newGrantInputs の Caller に contents:read を許す許可 Caller の集合である。
func allowingCallers(t *testing.T) allowedcaller.Set {
	t.Helper()
	condition, invalid := allowedcaller.NewClaimCondition([]allowedcaller.ClaimConditionPair{
		{Name: "repository_id", Value: strconv.Itoa(repositoryIDA)},
		{Name: "repository", Value: allowedOwnerName + "/example-repo"},
	})
	if invalid != nil {
		t.Fatalf("NewClaimCondition returned %+v", invalid)
	}
	limit, err := permission.NewLimit([]permission.LimitEntry{{Name: "contents", Level: "read"}})
	if err != nil {
		t.Fatalf("NewLimit returned error: %v", err)
	}
	set, duplicates := allowedcaller.NewSet([]allowedcaller.AllowedCaller{allowedcaller.NewAllowedCaller(condition, limit)})
	if duplicates != nil {
		t.Fatalf("NewSet returned %+v", duplicates)
	}
	return set
}

// policyReadGrant は、PolicyReadGrant を GrantPolicyRead でしか作れないため、記録した Installation で GrantPolicyRead を通す。
func policyReadGrant(t *testing.T) authz.PolicyReadGrant {
	t.Helper()
	inputs := newGrantInputs(t, requestedRepositories, contentsRead)
	grant, err := authz.GrantPolicyRead(inputs.request, authz.NewConfig(allowedOwner(t), inputs.issuablePermissions, noProtectedRepositories(t), authz.RepositoryPolicyEnforced), installation(t))
	if err != nil {
		t.Fatalf("GrantPolicyRead returned error: %v", err)
	}
	return grant
}

func installation(t *testing.T) authz.Installation {
	t.Helper()
	installation, unmet, ok := authz.NewInstallation(installationID, allowedOwnerID, false)
	if !ok {
		t.Fatalf("NewInstallation returned %v", unmet)
	}
	return installation
}

// grantInputs は、発行許可とポリシー読み取り許可の確定に渡す認証済みの発行要求と、発行上限である。
type grantInputs struct {
	request             authz.AuthenticatedTokenRequest
	issuablePermissions permission.IssuablePermissions
}

// newGrantInputs は、repositories を対象とする要求の値をそろえる。Caller は example-repo である。
// 発行上限は、認可を判定しても通るよう、要求の Permissions と同じ組にする。
func newGrantInputs(t *testing.T, repositories []string, permissions map[string]string) grantInputs {
	t.Helper()
	c, err := caller.NewCaller(allowedOwnerID, repositoryIDA, 4004, 1, caller.WorkflowTriggerAttributes{})
	if err != nil {
		t.Fatalf("NewCaller returned error: %v", err)
	}
	payload, err := json.Marshal(map[string]any{
		"version":      1,
		"id_token":     "header.payload.signature",
		"repositories": repositories,
		"permissions":  permissions,
	})
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	_, req, err := request.Validate(payload)
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	notations := make([]string, 0, len(permissions))
	for name, level := range permissions {
		notations = append(notations, name+":"+level)
	}
	issuablePermissions, err := permission.NewIssuablePermissions(notations)
	if err != nil {
		t.Fatalf("NewIssuablePermissions returned error: %v", err)
	}
	claims := stringclaims.New(map[string]string{"repository_id": strconv.Itoa(repositoryIDA), "repository": allowedOwnerName + "/example-repo"})
	return grantInputs{request: authz.NewAuthenticatedTokenRequest(caller.NewAuthenticated(c, claims), req), issuablePermissions: issuablePermissions}
}

func allowedOwner(t *testing.T) authz.AllowedOwner {
	t.Helper()
	owner, err := authz.NewAllowedOwner(allowedOwnerID, allowedOwnerName, authz.OwnerTypeUser)
	if err != nil {
		t.Fatalf("NewAllowedOwner returned error: %v", err)
	}
	return owner
}

// noProtectedRepositories は、保護対象のない一覧である。保護対象との対応の外の規則を確かめるテストが使う。
func noProtectedRepositories(t *testing.T) protected.Repositories {
	t.Helper()
	return protectedRepositories(t)
}

// protectedRepositoryOf は、許可 Caller のない保護対象の一覧を作る。発行後の照合は許可 Caller を見ないため。
func protectedRepositoryOf(t *testing.T, id int64, name string) protected.Repositories {
	t.Helper()
	noCallers, duplicates := allowedcaller.NewSet(nil)
	if duplicates != nil {
		t.Fatalf("NewSet returned %+v", duplicates)
	}
	return protectedRepositories(t, protected.NewRepository(mustRepositoryID(t, id), name, noCallers))
}

func protectedRepositories(t *testing.T, repositories ...protected.Repository) protected.Repositories {
	t.Helper()
	list, invalid := protected.NewRepositories(repositories)
	if invalid != nil {
		t.Fatalf("NewRepositories returned %+v", invalid)
	}
	return list
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions returned error: %v", err)
	}
	return p
}

func mustParseFullName(t *testing.T, s string) repository.FullName {
	t.Helper()
	fullName, err := repository.ParseFullName(s)
	if err != nil {
		t.Fatalf("ParseFullName returned error: %v", err)
	}
	return fullName
}

func mustRepositoryID(t *testing.T, id int64) githubid.RepositoryID {
	t.Helper()
	repositoryID, err := githubid.NewRepositoryID(id)
	if err != nil {
		t.Fatalf("NewRepositoryID returned error: %v", err)
	}
	return repositoryID
}
