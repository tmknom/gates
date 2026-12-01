package protected

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/stringclaims"
)

// authorizeDocument は、条件の異なる許可 Caller を持つ保護対象、許可 Caller のない保護対象、別の許可 Caller だけを持つ保護対象、
// 必須の組のほかの条件を満たさない許可 Caller だけを持つ保護対象を並べる。
const authorizeDocument = `repositories:
  - repository:
      id: "200"
      name: platform-infra
    policy:
      - claims:
          repository_id: "100"
          repository: tmknom/deploy-tools
        permissions:
          contents: write
          pull_requests: read
          repository_projects: admin
      - claims:
          repository_id: "100"
          repository: tmknom/deploy-tools
          ref: refs/heads/main
        permissions:
          issues: write
      - claims:
          repository_id: "300"
          repository: tmknom/release-tools
        permissions:
          contents: read
  - repository:
      id: "201"
      name: audit-records
    policy: []
  - repository:
      id: "202"
      name: shared-config
    policy:
      - claims:
          repository_id: "300"
          repository: tmknom/release-tools
        permissions:
          contents: read
  - repository:
      id: "203"
      name: release-only
    policy:
      - claims:
          repository_id: "100"
          repository: tmknom/deploy-tools
          ref: refs/heads/release
        permissions:
          contents: read
`

// deployTools、releaseTools、otherCaller は、判定の基準にする Claims Set の Claim である。ケースは、ここから 1 か所だけ変える。
var (
	deployTools  = map[string]string{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": "refs/heads/main"}
	releaseTools = map[string]string{"repository_id": "300", "repository": "tmknom/release-tools", "ref": "refs/heads/main"}
	otherCaller  = map[string]string{"repository_id": "999", "repository": "tmknom/other", "ref": "refs/heads/main"}
)

//trace:checks AC-AUTHZ-011 AC-AUTHZ-018
func TestRepositories_Authorize(t *testing.T) {
	const (
		platform = "example-org/platform-infra"
		audit    = "example-org/audit-records"
		shared   = "example-org/shared-config"
		release  = "example-org/release-only"
		app      = "example-org/app"
	)
	tests := []struct {
		name         string
		document     string
		claims       map[string]string
		overrides    map[string]string
		repositories []string
		levels       map[string]string
		wantErr      error
		wantMessage  string
	}{
		{name: "list without protected repositories accepts any request", document: "repositories: []\n", claims: otherCaller, repositories: []string{platform}, levels: map[string]string{"contents": "write"}},
		{name: "request without protected repositories is accepted", claims: otherCaller, repositories: []string{app}, levels: map[string]string{"contents": "write"}},
		{name: "same level as the permission limit is accepted", claims: deployTools, repositories: []string{platform}, levels: map[string]string{"contents": "write", "pull_requests": "read"}},
		{name: "protected and unprotected targets allowed for the caller are accepted", claims: deployTools, repositories: []string{app, platform}, levels: map[string]string{"contents": "read"}},
		{name: "two protected repositories allowing the caller are accepted", claims: releaseTools, repositories: []string{platform, shared}, levels: map[string]string{"contents": "read"}},
		{
			name: "higher level than the permission limits is denied", claims: deployTools, repositories: []string{platform}, levels: map[string]string{"pull_requests": "write"},
			wantErr: errExceedsPermissionLimit, wantMessage: "repositories[0] matches protected repositories[0]: allowed callers match all claim conditions, but permissions are not within the union of their permission limits",
		},
		{
			name: "caller meeting only the required claims is denied", claims: deployTools, repositories: []string{release}, levels: map[string]string{"contents": "read"},
			wantErr: errOtherConditionsUnmet, wantMessage: "repositories[0] matches protected repositories[3]: an allowed caller matches the repository id and full name, but none matches all claim conditions",
		},
		{
			name: "repository_id only match shows the position of the allowed caller", claims: releaseTools, overrides: map[string]string{"repository": "tmknom/renamed-tools"}, repositories: []string{platform}, levels: map[string]string{"contents": "read"},
			wantErr: errRepositoryIDOnly, wantMessage: "repositories[0] matches protected repositories[0]: policy[2] matches the repository id but not the repository full name",
		},
		{
			name: "repository only match shows the position of the allowed caller", claims: releaseTools, overrides: map[string]string{"repository_id": "999"}, repositories: []string{platform}, levels: map[string]string{"contents": "read"},
			wantErr: errRepositoryOnly, wantMessage: "repositories[0] matches protected repositories[0]: policy[2] matches the repository full name but not the repository id",
		},
		{
			name: "caller matching no allowed caller is denied", claims: otherCaller, repositories: []string{platform}, levels: map[string]string{"contents": "read"},
			wantErr: errNeitherMatches, wantMessage: "repositories[0] matches protected repositories[0]: no allowed caller matches the repository id or the repository full name",
		},
		{
			name: "protected repository without allowed callers is denied", claims: deployTools, repositories: []string{audit}, levels: map[string]string{"contents": "read"},
			wantErr: errNoAllowedCallers, wantMessage: "repositories[0] matches protected repositories[1]: no allowed callers are listed",
		},
		{
			name: "protected target mixed with unprotected targets is denied as a whole", claims: otherCaller, repositories: []string{app, platform}, levels: map[string]string{"contents": "read"},
			wantErr: errNeitherMatches, wantMessage: "repositories[1] matches protected repositories[0]: no allowed caller matches the repository id or the repository full name",
		},
		{
			name: "only one of two protected repositories allowing the caller is denied", claims: deployTools, repositories: []string{platform, shared}, levels: map[string]string{"contents": "read"},
			wantErr: errNeitherMatches, wantMessage: "repositories[1] matches protected repositories[2]: no allowed caller matches the repository id or the repository full name",
		},
		{
			name: "target name differing only in case matches the protected repository", claims: otherCaller, repositories: []string{"example-org/PLATFORM-INFRA"}, levels: map[string]string{"contents": "read"},
			wantErr: errNeitherMatches, wantMessage: "repositories[0] matches protected repositories[0]: no allowed caller matches the repository id or the repository full name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := tt.document
			if document == "" {
				document = authorizeDocument
			}
			claims := maps.Clone(tt.claims)
			maps.Copy(claims, tt.overrides)
			requested := make([]repository.FullName, 0, len(tt.repositories))
			for _, s := range tt.repositories {
				requested = append(requested, mustParseFullName(t, s))
			}
			err := mustParse(t, document).Authorize(stringclaims.New(claims), requested, mustNewPermissions(t, tt.levels))
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("Authorize returned error: %v", err)
				}
				return
			}
			if !errors.Is(err, tt.wantErr) || err.Error() != tt.wantMessage {
				t.Errorf("Authorize error = %v, want %q wrapping %v", err, tt.wantMessage, tt.wantErr)
			}
		})
	}
}

// 理由の文言は Claim の条件の名前と値を含めない（AC-AUTHZ-018）
//
//trace:checks AC-AUTHZ-018
func TestRepositories_Authorize_ReasonDoesNotContainClaims(t *testing.T) {
	const document = `repositories:
  - repository:
      id: "200"
      name: platform-infra
    policy:
      - claims:
          repository_id: "100"
          repository: secret/deploy-tools
          secret_claim: secret_value
        permissions:
          contents: read
      - claims:
          repository_id: "101"
          repository: secret/other-tools
        permissions:
          contents: read
`
	tests := []struct {
		name   string
		claims map[string]string
	}{
		{name: "other conditions unmet", claims: map[string]string{"repository_id": "100", "repository": "secret/deploy-tools"}},
		{name: "repository_id only match", claims: map[string]string{"repository_id": "100", "repository": "secret/renamed"}},
		{name: "repository only match", claims: map[string]string{"repository_id": "999", "repository": "secret/deploy-tools"}},
		{name: "neither matches", claims: map[string]string{"repository_id": "999", "repository": "secret/renamed"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requested := []repository.FullName{mustParseFullName(t, "example-org/platform-infra")}
			err := mustParse(t, document).Authorize(stringclaims.New(tt.claims), requested, mustNewPermissions(t, map[string]string{"contents": "read"}))
			if err == nil {
				t.Fatal("Authorize returned no error")
			}
			for _, s := range []string{"secret", "repository_id", "100", "999"} {
				if strings.Contains(err.Error(), s) {
					t.Errorf("Authorize error %q contains %q", err, s)
				}
			}
		})
	}
}

func TestRepositories_AuthorizeZeroValue(t *testing.T) {
	err := Repositories{}.Authorize(stringclaims.New(otherCaller), []repository.FullName{mustParseFullName(t, "example-org/app")}, mustNewPermissions(t, map[string]string{"contents": "read"}))
	if !errors.Is(err, errUninitialized) {
		t.Errorf("Authorize error = %v, want %v", err, errUninitialized)
	}
}
