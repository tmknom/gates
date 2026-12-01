package allowedcaller

import (
	"slices"
	"strings"
	"testing"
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

func TestReadClaimConditionSet(t *testing.T) {
	tests := []struct {
		name        string
		ref         string
		levels      map[string]string
		wantVerdict ClaimConditionVerdict
	}{
		{name: "first allowed caller allows its permission limit", ref: "refs/heads/main", levels: map[string]string{"contents": "write"}, wantVerdict: VerdictAllowed},
		{name: "second allowed caller allows its permission limit", ref: "refs/heads/dev", levels: map[string]string{"issues": "read"}, wantVerdict: VerdictAllowed},
		{name: "first allowed caller does not allow the second permission limit", ref: "refs/heads/main", levels: map[string]string{"issues": "read"}, wantVerdict: VerdictExceedsPermissionLimit},
	}
	set := mustReadPolicy(t, policyDocument)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := stringClaims{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": tt.ref}
			if verdict, _ := set.Authorize(claims, mustNewPermissions(t, tt.levels)); verdict != tt.wantVerdict {
				t.Errorf("Authorize = %v, want %v", verdict, tt.wantVerdict)
			}
		})
	}
}

func TestReadClaimConditionSet_Accepted(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "same required claims with a different other claim", document: policyDocument},
		{name: "value containing the separators of another pair", document: `policy:
  - claims: {repository_id: "100", repository: a/b, x: "1:y:2"}
    permissions: {contents: read}
  - claims: {repository_id: "100", repository: a/b, x: "1", y: "2"}
    permissions: {contents: read}
`},
		{name: "value containing the length-prefixed form of another pair", document: `policy:
  - claims: {repository_id: "100", repository: a/b, x: "10:y0:2"}
    permissions: {contents: read}
  - claims: {repository_id: "100", repository: a/b, x: "1", y: "2"}
    permissions: {contents: read}
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := readPolicy(t, tt.document); len(conditions) != 0 {
				t.Errorf("conditions = %q, want none", conditions)
			}
		})
	}
}

//trace:checks AC-AUTHZ-018
func TestReadClaimConditionSet_Invalid(t *testing.T) {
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
		{name: "empty permissions", document: "policy: [{claims: {repository_id: \"1\", repository: a/b}, permissions: {}}]\n", want: []string{"policy[0].permissions: invalid permission limit: must have at least one permission entry"}},
		{name: "same claims", document: "policy: [" + valid + ", " + valid + "]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "same claims in a different order", document: "policy: [{claims: {repository_id: \"100\", repository: a/b, ref: main}, permissions: {contents: read}}, {claims: {ref: main, repository: a/b, repository_id: \"100\"}, permissions: {contents: read}}]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "same claims with different permissions", document: "policy: [" + valid + ", {claims: {repository_id: \"100\", repository: a/b}, permissions: {issues: write}}]\n", want: []string{"policy[1] is a duplicate allowed caller"}},
		{name: "unreadable claims are not duplicates of each other", document: "policy: [{claims: {}, permissions: {contents: read}}, {claims: {}, permissions: {contents: read}}]\n", want: []string{"policy[0].claims must have at least one claim", "policy[1].claims must have at least one claim"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, conditions := readPolicy(t, tt.document); !slices.Equal(conditions, tt.want) {
				t.Errorf("conditions = %q, want %q", conditions, tt.want)
			}
		})
	}
}

// 必須の組を欠く許可 Caller は、条件を無視して集合を使っても、どの Claims Set にも当たらない
func TestReadClaimConditionSet_CallerMissingARequiredClaimIsNotInTheSet(t *testing.T) {
	const document = "policy: [{claims: {repository_id: \"100\", ref: refs/heads/main}, permissions: {contents: read}}]\n"
	set, conditions := readPolicy(t, document)
	if len(conditions) == 0 {
		t.Fatal("conditions are empty")
	}
	claims := stringClaims{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": "refs/heads/main"}
	if verdict, k := set.Authorize(claims, mustNewPermissions(t, map[string]string{"contents": "read"})); verdict != VerdictNoAllowedCallers || k != -1 {
		t.Errorf("Authorize = %v at %d, want %v at -1", verdict, k, VerdictNoAllowedCallers)
	}
}

func TestReadClaimConditionSet_ConditionsDoNotContainClaims(t *testing.T) {
	const document = `policy:
  - claims: {repository_id: "100", repository: secret/name, secret_claim: secret_value}
    permissions: {contents: read}
  - claims: {secret_claim: secret_value, repository: secret/name, repository_id: "100"}
    permissions: {contents: read}
  - claims: {secret_claim: secret_value}
    permissions: {contents: read}
`
	_, conditions := readPolicy(t, document)
	if len(conditions) == 0 {
		t.Fatal("conditions are empty")
	}
	for _, condition := range conditions {
		if strings.Contains(condition, "secret") || strings.Contains(condition, "100") {
			t.Errorf("condition %q contains a claim name or value", condition)
		}
	}
}
