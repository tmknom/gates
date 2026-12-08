package policydocument

import (
	"slices"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/strictyaml"
	"github.com/tmknom/gates/internal/stringclaims"
)

// policyDocument は、同じリポジトリについて Claim の条件と権限の上限の異なる 2 つの許可 Caller を並べる。
const policyDocument = `policy:
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
      ref: refs/heads/main
    permissions:
      contents: write
  - claims:
      repository_id: "100"
      repository: tmknom/deploy-tools
      ref: refs/heads/dev
    permissions:
      issues: read
`

func TestReadAllowedCallers(t *testing.T) {
	tests := []struct {
		name        string
		ref         string
		levels      map[string]string
		wantVerdict allowedcaller.Verdict
	}{
		{name: "first allowed caller allows its permission limit", ref: "refs/heads/main", levels: map[string]string{"contents": "write"}, wantVerdict: allowedcaller.VerdictAllowed},
		{name: "second allowed caller allows its permission limit", ref: "refs/heads/dev", levels: map[string]string{"issues": "read"}, wantVerdict: allowedcaller.VerdictAllowed},
		{name: "first allowed caller does not allow the second permission limit", ref: "refs/heads/main", levels: map[string]string{"issues": "read"}, wantVerdict: allowedcaller.VerdictExceedsPermissionLimit},
	}
	set := mustRead(t, policyDocument)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := stringclaims.New(map[string]string{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": tt.ref})
			if verdict, _ := set.Authorize(claims, mustNewPermissions(t, tt.levels)); verdict != tt.wantVerdict {
				t.Errorf("Authorize = %v, want %v", verdict, tt.wantVerdict)
			}
		})
	}
}

//trace:checks AC-AUTHZ-013 AC-AUTHZ-018
func TestReadAllowedCallers_Invalid(t *testing.T) {
	const valid = `{claims: {repository_id: "100", repository: a/b}, permissions: {contents: read}}`
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "mapping is not a sequence", document: "policy: {}\n", want: []string{"policy must be a sequence"}},
		{name: "element that is not a mapping keeps later positions", document: "policy: [a, {claims: {repository_id: \"1\", repository: a/b}}]\n", want: []string{"policy[0] must be a mapping", "policy[1].permissions is required"}},
		{name: "unknown key", document: "policy: [{claims: {repository_id: \"1\", repository: a/b}, permissions: {contents: read}, repository_name: b}]\n", want: []string{"policy[0] has an unknown key"}},
		{name: "missing claims", document: "policy: [{permissions: {contents: read}}]\n", want: []string{"policy[0].claims is required"}},
		{name: "missing repository_id claim", document: "policy: [{claims: {repository: a/b}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims.repository_id is required"}},
		{name: "missing repository claim", document: "policy: [{claims: {repository_id: \"1\"}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims.repository is required"}},
		{name: "empty claims has only the claims condition", document: "policy: [{claims: {}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims must have at least one claim"}},
		{name: "value that is not a string hides the empty claims", document: "policy: [{claims: {ref: true}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims: entries[0] has a value that is not a string"}},
		{name: "duplicate claim name differing only in quotes", document: "policy: [{claims: {repository_id: \"1\", repository: a/b, \"repository\": c/d}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims: entries[2] is a duplicate claim name"}},
		{name: "duplicate claim name hides a missing claim", document: "policy: [{claims: {ref: main, \"ref\": dev}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims: entries[1] is a duplicate claim name"}},
		{name: "key that is not a string hides the duplicate claim name", document: "policy: [{claims: {1: a, ref: main, ref: dev}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims has a key that is not a string"}},
		{name: "empty permissions", document: "policy: [{claims: {repository_id: \"1\", repository: a/b}, permissions: {}}]\n", want: []string{"policy[0].permissions: invalid permission limit: must have at least one permission entry"}},
		{name: "duplicate claim name precedes the permission limit", document: "policy: [{claims: {repository_id: \"1\", repository: a/b, \"repository\": c/d}, permissions: {}}]\n", want: []string{"policy[0].claims: entries[2] is a duplicate claim name", "policy[0].permissions: invalid permission limit: must have at least one permission entry"}},
		{name: "missing claim follows the permission limit", document: "policy: [{claims: {repository_id: \"1\"}, permissions: {}}]\n", want: []string{"policy[0].permissions: invalid permission limit: must have at least one permission entry", "policy[0].claims.repository is required"}},
		{name: "same claims", document: "policy: [" + valid + ", " + valid + "]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "same claims in a different order", document: "policy: [{claims: {repository_id: \"100\", repository: a/b, ref: main}, permissions: {contents: read}}, {claims: {ref: main, repository: a/b, repository_id: \"100\"}, permissions: {contents: read}}]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "same claims with different permissions", document: "policy: [" + valid + ", {claims: {repository_id: \"100\", repository: a/b}, permissions: {issues: write}}]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "duplicate position counts allowed callers whose claims are unreadable", document: "policy: [{claims: {}, permissions: {contents: read}}, " + valid + ", " + valid + "]\n", want: []string{"policy[0].claims must have at least one claim", "policy[2] is a duplicate allowed caller"}},
		{name: "allowed caller with an unreadable permission limit is still a duplicate", document: "policy: [" + valid + ", {claims: {repository_id: \"100\", repository: a/b}, permissions: {}}]\n", want: []string{"policy[1].permissions: invalid permission limit: must have at least one permission entry", "policy[1] is a duplicate allowed caller"}},
		{name: "duplicate follows its own conditions and precedes later allowed callers", document: "policy: [" + valid + ", " + valid + ", {claims: {}, permissions: {contents: read}}]\n", want: []string{"policy[1] is a duplicate allowed caller", "policy[2].claims must have at least one claim"}},
		{name: "unreadable claims are not duplicates of each other", document: "policy: [{claims: {}, permissions: {contents: read}}, {claims: {}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims must have at least one claim", "policy[1].claims must have at least one claim"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := read(t, tt.document); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q", conditions, tt.want)
			}
		})
	}
}

func TestReadAllowedCallers_ConditionsDoNotContainClaims(t *testing.T) {
	const document = `policy:
  - claims: {repository_id: "100", repository: secret/name, secret_claim: secret_value}
    permissions: {contents: read}
  - claims: {secret_claim: secret_value, repository: secret/name, repository_id: "100"}
    permissions: {contents: read}
  - claims: {secret_claim: secret_value}
    permissions: {contents: read}
`
	_, conditions := read(t, document)
	if len(conditions) == 0 {
		t.Fatal("conditions are empty")
	}
	for _, condition := range conditions {
		if strings.Contains(condition, "secret") || strings.Contains(condition, "100") {
			t.Errorf("condition %q contains a claim name or value", condition)
		}
	}
}

// 権限の上限は書かれた順の組の位置で誤りを示すため、YAML として読めない組があれば作らず、残りの組の誤りを報告しない
func TestReadLimit_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "empty permissions", document: "v: {}\n", want: []string{"p: invalid permission limit: must have at least one permission entry"}},
		{name: "value that is not a string", document: "v: {contents: 1, issues: write, pull_requests: READ}\n", want: []string{"p: entries[0] has a value that is not a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c strictyaml.Conditions
			limit := readLimit(value(t, tt.document), "p", &c)
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("conditions = %q, want %q", c.List(), tt.want)
			}
			if permission.UnionContains([]permission.Limit{limit}, mustNewPermissions(t, map[string]string{"issues": "write"})) {
				t.Error("limit was built from the readable pairs")
			}
		})
	}
}
