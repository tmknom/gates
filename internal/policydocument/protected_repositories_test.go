package policydocument

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/strictyaml"
	"github.com/tmknom/gates/internal/stringclaims"
)

// validProtectedDocument は、YAML Formats の書式の例と同じ形の、受理される保護対象の一覧である。
// 拒否のテストは、この文書の 1 か所だけを replaceOnce で変えて作る。
const validProtectedDocument = `repositories:
  # 共通基盤
  - repository:
      id: "200"
      name: platform-infra
    policy:
      - claims:
          repository_id: "100"
          repository: tmknom/deploy-tools
          ref: refs/heads/main
        permissions:
          contents: write
          pull_requests: read
  # どの Caller にも許可しない
  - repository:
      id: "201"
      name: audit-records
    policy: []
`

func TestReadProtectedRepositories(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "document with comments is parsed", document: validProtectedDocument},
		{name: "empty repositories are parsed", document: "repositories: []\n"},
		{name: "document end marker is accepted", document: "---\nrepositories: []\n...\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadProtectedRepositories(tt.document)
			if err != nil {
				t.Fatalf("ReadProtectedRepositories returned error: %v", err)
			}
			if got.IsZero() {
				t.Error("IsZero() = true for a parsed list, want false")
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestReadProtectedRepositories_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "invalid UTF-8 stops before decoding", document: "\uFEFFrepositories: \xff\n", want: "must be valid UTF-8"},
		{name: "text and structure conditions are reported together", document: "\uFEFFrepositories: []\nversion: \"1\"\n", want: "must not contain a byte order mark; document has an unknown key"},
		{name: "text condition is reported with a syntax error", document: "a: !x [\n", want: "line 1: must not have an explicit tag; line 1: is not valid YAML"},
		{name: "document count and structure conditions are reported together", document: "repositories: {}\n---\n", want: "must be a single document; repositories must be a sequence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ReadProtectedRepositories(tt.document)
			want := "invalid protected repositories: " + tt.want
			if !errors.Is(err, ErrInvalidProtectedRepositories) || err.Error() != want {
				t.Errorf("ReadProtectedRepositories error = %v, want %q", err, want)
			}
			if !got.IsZero() {
				t.Error("IsZero() = false for a rejected document, want true")
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestReadProtectedRepositories_ErrorDoesNotContainInput(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "syntax error", document: "repositories: [secret_value\n"},
		{name: "unknown keys", document: "repositories: []\nsecret_key: secret_value\n"},
		{name: "malformed ids", document: "repositories:\n  - {repository: {id: \"secret_value\", name: a}, policy: []}\n  - {repository: {id: \"92233720368547758079\", name: b}, policy: []}\n"},
		{name: "malformed and duplicate names", document: "repositories:\n  - {repository: {id: \"1\", name: secret/value}, policy: []}\n  - {repository: {id: \"2\", name: secret_value}, policy: []}\n  - {repository: {id: \"3\", name: SECRET_VALUE}, policy: []}\n"},
		{name: "claims missing a required claim and duplicate claims", document: replaceOnce(t, replaceOnce(t, validProtectedDocument, "ref: refs/heads/main", "secret_claim: secret_value"), "policy: []", "policy: [{claims: {secret_claim: secret_value}, permissions: {contents: read}}, {claims: {repository_id: \"9\", repository: secret/value}, permissions: {contents: read}}, {claims: {repository: secret/value, repository_id: \"9\"}, permissions: {contents: read}}]")},
		{name: "permissions outside allowed permissions", document: replaceOnce(t, validProtectedDocument, "pull_requests: read", "secret_value: secret_level")},
		{name: "comments and keys in a rejected document", document: "# secret_value\nrepositories: {secret_key: secret_value}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadProtectedRepositories(tt.document)
			if err == nil {
				t.Fatal("ReadProtectedRepositories returned no error")
			}
			if msg := err.Error(); strings.Contains(strings.ToLower(msg), "secret") || strings.Contains(msg, "9223372036854775807") || strings.Contains(msg, "yaml:") {
				t.Errorf("error message %q contains the input or the library message", msg)
			}
		})
	}
}

func TestReadProtectedDocument(t *testing.T) {
	got, conditions := readProtected(t, validProtectedDocument)
	if len(conditions) != 0 {
		t.Fatalf("conditions = %q, want none", conditions)
	}
	for _, r := range []struct {
		id       int64
		fullName string
	}{{id: 200, fullName: "example-org/platform-infra"}, {id: 201, fullName: "example-org/audit-records"}} {
		if reason, denied := got.Verify(mustRepositoryID(t, r.id), mustParseFullName(t, r.fullName)); denied {
			t.Errorf("Verify(%d, %q) denied: %q", r.id, r.fullName, reason)
		}
	}
	if reason, denied := got.Verify(mustRepositoryID(t, 999), mustParseFullName(t, "example-org/platform-infra")); !denied {
		t.Errorf("Verify of another id with the name of repositories[0] was not denied (reason %q)", reason)
	}
	claims := stringclaims.New(map[string]string{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": "refs/heads/main"})
	platform := []repository.FullName{mustParseFullName(t, "example-org/platform-infra")}
	if reason, denied := got.Authorize(claims, platform, mustNewPermissions(t, map[string]string{"contents": "write", "pull_requests": "read"})); denied {
		t.Errorf("Authorize for platform-infra denied: %q", reason)
	}
	audit := []repository.FullName{mustParseFullName(t, "example-org/audit-records")}
	if reason, _ := got.Authorize(claims, audit, mustNewPermissions(t, map[string]string{"contents": "read"})); reason.String() != "repositories[0] matches protected repositories[1]: no allowed callers are listed" {
		t.Errorf("Authorize for audit-records reason = %q, want no allowed callers of repositories[1]", reason)
	}
}

func TestReadProtectedDocument_Accepted(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "empty repositories are accepted", document: "repositories: []\n"},
		{name: "flow style is accepted", document: `{repositories: [{repository: {id: "1", name: a}, policy: [{claims: {repository_id: "2", repository: o/b}, permissions: {contents: read}}]}]}`},
		{name: "quoted names and permissions are accepted", document: replaceOnce(t, replaceOnce(t, validProtectedDocument, "name: platform-infra", `name: "platform-infra"`), "contents: write", `'contents': "write"`)},
		{name: "double-quoted digits are a string name", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", `name: "123"`)},
		{name: "single-quoted boolean is a string name", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", `name: 'true'`)},
		{name: "single-quoted id is accepted", document: replaceOnce(t, validProtectedDocument, `id: "200"`, `id: '200'`)},
		{name: "escaped id is read after unescaping", document: replaceOnce(t, validProtectedDocument, `id: "200"`, `id: "\x32\x30\x30"`)},
		{name: "names that YAML 1.1 reads as booleans are strings", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", "name: yes")},
		{name: "names that the YAML library reads as non-strings are strings", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", "name: 2001-12-14")},
		{name: "literal block scalar name is a string", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", "name: |-\n        123")},
		{name: "folded block scalar name is a string", document: replaceOnce(t, validProtectedDocument, "name: platform-infra", "name: >-\n        true")},
		{name: "same claims in another protected repository are accepted", document: replaceOnce(t, validProtectedDocument, "policy: []", "policy: [{claims: {repository_id: \"100\", repository: tmknom/deploy-tools, ref: refs/heads/main}, permissions: {contents: read}}]")},
		{name: "protected repository allowing itself is accepted", document: replaceOnce(t, validProtectedDocument, "policy: []", "policy: [{claims: {repository_id: \"201\", repository: tmknom/audit-records}, permissions: {contents: read}}]")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := readProtected(t, tt.document); len(conditions) != 0 {
				t.Errorf("conditions = %q, want none", conditions)
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestReadProtectedDocument_Invalid(t *testing.T) {
	const (
		repository = "repositories[0].repository"
		caller     = "repositories[0].policy[0]"
		claims     = "repositories[0].policy[0].claims"
		limit      = "repositories[0].policy[0].permissions"
		idFormat   = " must be a positive decimal integer without a sign or leading zeros that fits in int64"
		nameChars  = " must consist of ASCII letters, digits, '-', '_', or '.'"
		notAllowed = ": invalid permission limit: entries[0] is not in allowed permissions"
	)
	tests := []struct {
		name     string
		old, new string
		want     []string
	}{
		// 文書
		{name: "sequence document is not a mapping", old: validProtectedDocument, new: "- a\n", want: []string{"document must be a mapping"}},
		{name: "scalar document is not a mapping", old: validProtectedDocument, new: "repositories\n", want: []string{"document must be a mapping"}},
		{name: "unknown top-level version key", old: "repositories:\n", new: "version: v1alpha1\nrepositories:\n", want: []string{"document has an unknown key"}},
		{name: "missing repositories", old: validProtectedDocument, new: "{}\n", want: []string{"repositories is required"}},
		{name: "duplicate repositories key", old: "repositories:\n", new: "repositories: []\nrepositories:\n", want: []string{"repositories is a duplicate key"}},
		{name: "duplicate repositories key differing only in quotes", old: "repositories:\n", new: "repositories: []\n\"repositories\":\n", want: []string{"repositories is a duplicate key"}},
		{name: "repositories mapping is not a sequence", old: validProtectedDocument, new: "repositories: {}\n", want: []string{"repositories must be a sequence"}},
		{name: "repositories scalar is not a sequence", old: validProtectedDocument, new: "repositories: a\n", want: []string{"repositories must be a sequence"}},
		{name: "null repositories is not a sequence", old: validProtectedDocument, new: "repositories: ~\n", want: []string{"repositories must be a sequence"}},
		{name: "empty repositories value is not a sequence", old: validProtectedDocument, new: "repositories:\n", want: []string{"repositories must be a sequence"}},
		// 保護対象
		{name: "scalar protected repository is not a mapping", old: validProtectedDocument, new: "repositories: [a]\n", want: []string{"repositories[0] must be a mapping"}},
		{name: "sequence protected repository is not a mapping", old: validProtectedDocument, new: "repositories: [[]]\n", want: []string{"repositories[0] must be a mapping"}},
		{
			name: "protected repository of the format with callers", old: validProtectedDocument, new: "repositories:\n  - id: \"200\"\n    name: platform-infra\n    callers: []\n",
			want: []string{"repositories[0] has an unknown key", "repositories[0].repository is required", "repositories[0].policy is required"},
		},
		{name: "unknown key in protected repository", old: "    policy: []\n", new: "    policy: []\n    owner: example\n", want: []string{"repositories[1] has an unknown key"}},
		{name: "missing repository", old: "  - repository:\n      id: \"201\"\n      name: audit-records\n    policy: []\n", new: "  - policy: []\n", want: []string{"repositories[1].repository is required"}},
		{name: "missing policy", old: "    policy: []\n", new: "", want: []string{"repositories[1].policy is required"}},
		{name: "scalar repository is not a mapping", old: "  - repository:\n      id: \"201\"\n      name: audit-records\n", new: "  - repository: audit-records\n", want: []string{"repositories[1].repository must be a mapping"}},
		{name: "sequence repository is not a mapping", old: "  - repository:\n      id: \"201\"\n      name: audit-records\n", new: "  - repository: [audit-records]\n", want: []string{"repositories[1].repository must be a mapping"}},
		{name: "unknown key in repository", old: "      name: platform-infra\n", new: "      name: platform-infra\n      owner: example\n", want: []string{repository + " has an unknown key"}},
		{name: "missing id", old: "      id: \"200\"\n", new: "", want: []string{repository + ".id is required"}},
		{name: "missing name", old: "      name: platform-infra\n", new: "", want: []string{repository + ".name is required"}},
		{name: "duplicate name key", old: "      name: platform-infra\n", new: "      name: platform-infra\n      name: other\n", want: []string{repository + ".name is a duplicate key"}},
		{name: "duplicate name key differing only in quotes", old: "      name: platform-infra\n", new: "      name: platform-infra\n      'name': other\n", want: []string{repository + ".name is a duplicate key"}},
		{name: "unquoted id", old: `id: "200"`, new: "id: 200", want: []string{repository + ".id must be a quoted string"}},
		{name: "block scalar id", old: "      id: \"200\"\n", new: "      id: |\n        200\n", want: []string{repository + ".id must be a quoted string"}},
		{name: "sequence id", old: `id: "200"`, new: "id: []", want: []string{repository + ".id must be a quoted string"}},
		{name: "zero id", old: `id: "200"`, new: `id: "0"`, want: []string{repository + ".id" + idFormat}},
		{name: "sequence name", old: "name: platform-infra", new: "name: []", want: []string{repository + ".name must be a string"}},
		{name: "mapping name", old: "name: platform-infra", new: "name: {}", want: []string{repository + ".name must be a string"}},
		{name: "integer name", old: "name: platform-infra", new: "name: 123", want: []string{repository + ".name must be a string"}},
		{name: "boolean name", old: "name: platform-infra", new: "name: true", want: []string{repository + ".name must be a string"}},
		{name: "null name", old: "name: platform-infra", new: "name: ~", want: []string{repository + ".name must be a string"}},
		{name: "empty name", old: "name: platform-infra", new: "name:", want: []string{repository + ".name must be a string"}},
		{name: "name with owner", old: "name: platform-infra", new: "name: example/platform-infra", want: []string{repository + ".name" + nameChars}},
		{name: "name of 101 characters", old: "name: platform-infra", new: "name: " + string(slices.Repeat([]byte("r"), 101)), want: []string{repository + ".name must be 1 to 100 characters"}},
		{name: "mapping policy is not a sequence", old: "policy: []", new: "policy: {}", want: []string{"repositories[1].policy must be a sequence"}},
		{name: "scalar policy is not a sequence", old: "policy: []", new: "policy: a", want: []string{"repositories[1].policy must be a sequence"}},
		{name: "duplicate id", old: `id: "201"`, new: `id: "200"`, want: []string{"repositories[1].repository.id is a duplicate"}},
		{name: "duplicate name", old: "name: audit-records", new: "name: platform-infra", want: []string{"repositories[1].repository.name is a duplicate"}},
		{name: "duplicate name differing only in case", old: "name: audit-records", new: "name: Platform-Infra", want: []string{"repositories[1].repository.name is a duplicate"}},
		// 許可 Caller の列（規則は allowedcaller が持ち、ここでは位置が保護対象の policy に届くことを確かめる）
		{name: "scalar allowed caller is not a mapping", old: "policy: []", new: "policy: [a]", want: []string{"repositories[1].policy[0] must be a mapping"}},
		{name: "unknown key in allowed caller", old: "        permissions:\n", new: "        repository_name: deploy-tools\n        permissions:\n", want: []string{caller + " has an unknown key"}},
		{name: "missing repository claim", old: "          repository: tmknom/deploy-tools\n", new: "", want: []string{claims + ".repository is required"}},
		{
			name: "same claims in a policy", old: "          pull_requests: read\n", new: "          pull_requests: read\n      - {claims: {ref: refs/heads/main, repository: tmknom/deploy-tools, repository_id: \"100\"}, permissions: {contents: read}}\n",
			want: []string{"repositories[0].policy[1] is a duplicate allowed caller"},
		},
		// 権限の上限
		{name: "sequence permissions is not a mapping", old: "        permissions:\n          contents: write\n          pull_requests: read\n", new: "        permissions: []\n", want: []string{limit + " must be a mapping"}},
		{name: "empty permissions", old: "        permissions:\n          contents: write\n          pull_requests: read\n", new: "        permissions: {}\n", want: []string{limit + ": invalid permission limit: must have at least one permission entry"}},
		{name: "integer level is not a string", old: "contents: write", new: "contents: 1", want: []string{limit + ": entries[0] has a value that is not a string"}},
		{name: "boolean level in the second pair is not a string", old: "pull_requests: read", new: "pull_requests: true", want: []string{limit + ": entries[1] has a value that is not a string"}},
		{name: "mapping level is not a string", old: "contents: write", new: "contents: {}", want: []string{limit + ": entries[0] has a value that is not a string"}},
		{name: "yes level is not in allowed permissions", old: "contents: write", new: "contents: yes", want: []string{limit + notAllowed}},
		{name: "on level is not in allowed permissions", old: "contents: write", new: "contents: on", want: []string{limit + notAllowed}},
		{name: "uppercase level", old: "contents: write", new: "contents: READ", want: []string{limit + ": invalid permission limit: entries[0] permission level must be 1 to 64 lowercase ASCII letters or '_'"}},
		{name: "malformed permission name", old: "contents: write", new: "Contents: write", want: []string{limit + ": invalid permission limit: entries[0] permission name must be 1 to 64 lowercase ASCII letters or '_'"}},
		{name: "permission name outside allowed permissions", old: "contents: write", new: "members: read", want: []string{limit + notAllowed}},
		{name: "level not defined for the permission name", old: "contents: write", new: "contents: admin", want: []string{limit + notAllowed}},
		{name: "duplicate permission name differing only in quotes", old: "pull_requests: read", new: "\"contents\": read", want: []string{limit + ": invalid permission limit: entries[1] is a duplicate permission name"}},
		{name: "integer permission name is not a string key", old: "contents: write", new: "1: write", want: []string{limit + " has a key that is not a string"}},
		// キーと YAML の機能
		{name: "sequence key is not a string", old: "      name: platform-infra\n", new: "      name: platform-infra\n      ? [a]\n      : b\n", want: []string{repository + " has a key that is not a string"}},
		{name: "integer key is not a string", old: "      name: platform-infra\n", new: "      name: platform-infra\n      1: b\n", want: []string{repository + " has a key that is not a string"}},
		{name: "null key is not a string", old: "      name: platform-infra\n", new: "      name: platform-infra\n      ~: b\n", want: []string{repository + " has a key that is not a string"}},
		{name: "merge key", old: "      name: platform-infra\n", new: "      name: platform-infra\n      <<: {}\n", want: []string{"line 6: must not have a merge key"}},
		{name: "quoted merge key is an unknown key", old: "      name: platform-infra\n", new: "      name: platform-infra\n      \"<<\": {}\n", want: []string{repository + " has an unknown key"}},
		{name: "anchor on a value", old: "name: platform-infra", new: "name: &n platform-infra", want: []string{"line 5: must not have an anchor"}},
		{name: "anchor on a key", old: "      name: platform-infra", new: "      &k name: platform-infra", want: []string{"line 5: must not have an anchor"}},
		{name: "anchor on a mapping", old: "  - repository:\n      id: \"201\"", new: "  - &r\n    repository:\n      id: \"201\"", want: []string{"line 15: must not have an anchor"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := replaceOnce(t, validProtectedDocument, tt.old, tt.new)
			if _, conditions := readProtected(t, document); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q\ndocument:\n%s", conditions, tt.want, document)
			}
		})
	}
}

// エイリアスは展開せず、その位置の種類の誤りを重ねて報告しない
func TestReadProtectedDocument_Alias(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{
			name:     "alias of policy",
			document: replaceOnce(t, replaceOnce(t, validProtectedDocument, "    policy:\n", "    policy: &c\n"), "policy: []", "policy: *c"),
			want:     []string{"line 6: must not have an anchor", "line 18: must not be an alias"},
		},
		{
			name:     "alias of a level",
			document: replaceOnce(t, replaceOnce(t, validProtectedDocument, "contents: write", "contents: &l write"), "pull_requests: read", "pull_requests: *l"),
			want:     []string{"line 12: must not have an anchor", "line 13: must not be an alias"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := readProtected(t, tt.document); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q", conditions, tt.want)
			}
		})
	}
}

// 権限の上限は書かれた順の組の位置で誤りを示すため、YAML として読めない組があれば作らず、残りの組の誤りを報告しない
func TestReadProtectedDocument_LimitIsNotBuiltFromUnreadablePairs(t *testing.T) {
	const limit = "repositories[0].policy[0].permissions"
	tests := []struct {
		name  string
		entry string
		want  []string
	}{
		{name: "key that is not a string", entry: "1: write", want: []string{limit + " has a key that is not a string"}},
		{name: "merge key", entry: "<<: {}", want: []string{"line 12: must not have a merge key"}},
		{name: "alias key", entry: "contents: &k write\n          *k : read", want: []string{"line 13: must not be an alias", "line 12: must not have an anchor"}},
		{name: "alias value", entry: "contents: &l write\n          issues: *l", want: []string{"line 12: must not have an anchor", "line 13: must not be an alias"}},
		{name: "value that is not a string", entry: "contents: 1", want: []string{limit + ": entries[0] has a value that is not a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := replaceOnce(t, replaceOnce(t, validProtectedDocument, "contents: write", tt.entry), "pull_requests: read", "pull_requests: READ")
			if _, conditions := readProtected(t, document); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q", conditions, tt.want)
			}
		})
	}
}

func TestReadProtectedDocument_ReportsTheSameConditionOnce(t *testing.T) {
	document := replaceOnce(t, validProtectedDocument, "    policy: []\n", "    policy: []\n    owner: a\n    team: b\n")
	want := []string{"repositories[1] has an unknown key"}
	if _, conditions := readProtected(t, document); !slices.Equal(conditions, want) {
		t.Errorf("conditions = %q, want %q", conditions, want)
	}
}

func TestReadProtectedDocument_ReportsEveryCondition(t *testing.T) {
	document := replaceOnce(t, replaceOnce(t, validProtectedDocument, `id: "201"`, `id: "0201"`), "        permissions:\n", "        workflow: deploy\n        permissions:\n")
	want := []string{
		"repositories[0].policy[0] has an unknown key",
		"repositories[1].repository.id must be a positive decimal integer without a sign or leading zeros that fits in int64",
	}
	if _, conditions := readProtected(t, document); !slices.Equal(conditions, want) {
		t.Errorf("conditions = %q, want %q", conditions, want)
	}
}

// 重複は列の全体から判定するが、誤りは保護対象ごとに、Repository ID、リポジトリ名、許可 Caller の列の順に示す
func TestReadProtectedDocument_ReportsDuplicatesInWrittenOrder(t *testing.T) {
	const first = "  - {repository: {id: \"200\", name: platform-infra}, policy: []}\n"
	tests := []struct {
		name   string
		second string
		want   []string
	}{
		{
			name:   "duplicate id comes before the name and the policy conditions",
			second: "  - {repository: {id: \"200\", name: a/b}, policy: [a]}\n",
			want: []string{
				"repositories[1].repository.id is a duplicate",
				"repositories[1].repository.name must consist of ASCII letters, digits, '-', '_', or '.'",
				"repositories[1].policy[0] must be a mapping",
			},
		},
		{
			name:   "duplicate name comes after the id condition and before the policy conditions",
			second: "  - {repository: {id: \"0\", name: Platform-Infra}, policy: [a]}\n",
			want: []string{
				"repositories[1].repository.id must be a positive decimal integer without a sign or leading zeros that fits in int64",
				"repositories[1].repository.name is a duplicate",
				"repositories[1].policy[0] must be a mapping",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := readProtected(t, "repositories:\n"+first+tt.second); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q", conditions, tt.want)
			}
		})
	}
}

// 保護対象の対応でない要素は一覧の構築に渡さないが、重複の位置は文書に書かれた位置で示す
func TestReadProtectedDocument_ReportsDuplicatesAtWrittenPositions(t *testing.T) {
	document := "repositories:\n  - a\n  - {repository: {id: \"200\", name: platform-infra}, policy: []}\n  - {repository: {id: \"200\", name: audit-records}, policy: []}\n"
	want := []string{"repositories[0] must be a mapping", "repositories[2].repository.id is a duplicate"}
	if _, conditions := readProtected(t, document); !slices.Equal(conditions, want) {
		t.Errorf("conditions = %q, want %q", conditions, want)
	}
}

// 構造の誤りの中はたどらないため、誤った位置の下にある値の誤りは報告しない
func TestReadProtectedDocument_DoesNotDescendIntoInvalidValues(t *testing.T) {
	document := "repositories: [a]\nunknown: {repository: {id: 0, name: &x a}}\n"
	want := []string{"document has an unknown key", "repositories[0] must be a mapping"}
	if _, conditions := readProtected(t, document); !slices.Equal(conditions, want) {
		t.Errorf("conditions = %q, want %q", conditions, want)
	}
}

// readProtected は、文字列の検査と文書の数を通る文書の構文木を読み、読み取りの結果と条件を返す。
func readProtected(t *testing.T, document string) (protected.Repositories, []string) {
	t.Helper()
	var c strictyaml.Conditions
	root, ok := strictyaml.Decode(document, &c)
	if !ok || len(c.List()) > 0 {
		t.Fatalf("Decode = %v with conditions %q, want true without conditions", ok, c.List())
	}
	got := readProtectedDocument(root, &c)
	return got, c.List()
}

func TestReadRepositoryID(t *testing.T) {
	var c strictyaml.Conditions
	got := readRepositoryID(value(t, "v: \"100\"\n"), "p", &c)
	if got.Int64() != 100 || len(c.List()) != 0 {
		t.Errorf("readRepositoryID = %d with conditions %q, want 100", got.Int64(), c.List())
	}
}

func TestReadRepositoryID_Invalid(t *testing.T) {
	const idFormat = "p must be a positive decimal integer without a sign or leading zeros that fits in int64"
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "unquoted id is not read", document: "v: 100\n", want: "p must be a quoted string"},
		{name: "zero id", document: "v: \"0\"\n", want: idFormat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c strictyaml.Conditions
			if got := readRepositoryID(value(t, tt.document), "p", &c); got != (githubid.RepositoryID{}) {
				t.Errorf("readRepositoryID = %d, want the zero value", got.Int64())
			}
			if want := []string{tt.want}; !slices.Equal(c.List(), want) {
				t.Errorf("conditions = %q, want %q", c.List(), want)
			}
		})
	}
}

func TestReadRepositoryName(t *testing.T) {
	var c strictyaml.Conditions
	if got := readRepositoryName(value(t, "v: deploy-tools\n"), "p", &c); got != "deploy-tools" || len(c.List()) != 0 {
		t.Errorf("readRepositoryName = %q with conditions %q, want %q", got, c.List(), "deploy-tools")
	}
}

func TestReadRepositoryName_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "integer is not a string", document: "v: 1\n", want: "p must be a string"},
		{name: "name with owner", document: "v: secret/value\n", want: "p must consist of ASCII letters, digits, '-', '_', or '.'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c strictyaml.Conditions
			if got := readRepositoryName(value(t, tt.document), "p", &c); got != "" {
				t.Errorf("readRepositoryName = %q, want empty", got)
			}
			if want := []string{tt.want}; !slices.Equal(c.List(), want) {
				t.Errorf("conditions = %q, want %q", c.List(), want)
			}
		})
	}
}

func mustRepositoryID(t *testing.T, value int64) githubid.RepositoryID {
	t.Helper()
	id, err := githubid.NewRepositoryID(value)
	if err != nil {
		t.Fatalf("NewRepositoryID(%d) returned error: %v", value, err)
	}
	return id
}

func mustParseFullName(t *testing.T, s string) repository.FullName {
	t.Helper()
	f, err := repository.ParseFullName(s)
	if err != nil {
		t.Fatalf("ParseFullName(%q) returned error: %v", s, err)
	}
	return f
}
