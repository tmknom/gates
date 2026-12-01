package allowedcaller

import (
	"testing"

	"github.com/tmknom/gates/internal/stringclaims"
)

// callerClaims は、判定の基準にする Claims Set の Claim を返す。ケースは、ここから 1 か所だけ変えてから stringclaims.New に渡す。
func callerClaims() map[string]string {
	return map[string]string{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": "refs/heads/main", "environment": ""}
}

//trace:checks AC-AUTHZ-011 AC-AUTHZ-018
func TestSet_Authorize(t *testing.T) {
	const (
		required       = `repository_id: "100", repository: tmknom/deploy-tools`
		idOnly         = `repository_id: "100", repository: tmknom/other`
		repositoryOnly = `repository_id: "999", repository: tmknom/deploy-tools`
		neither        = `repository_id: "999", repository: tmknom/other`
	)
	tests := []struct {
		name        string
		policy      []string
		claims      func(map[string]string)
		levels      map[string]string
		wantVerdict Verdict
		wantIndex   int
	}{
		{name: "allowed caller with only the required claims allows", policy: []string{required + "}, permissions: {contents: write"}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "allowed caller with a matching other claim allows", policy: []string{required + ", ref: refs/heads/main}, permissions: {contents: write"}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "empty string condition matches an empty string claim", policy: []string{required + `, environment: ""}, permissions: {contents: write`}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "union of two matched permission limits allows what neither allows alone", policy: []string{required + "}, permissions: {contents: write", required + ", ref: refs/heads/main}, permissions: {issues: write"}, levels: map[string]string{"contents": "write", "issues": "write"}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "permission outside the matched permission limits exceeds them", policy: []string{required + "}, permissions: {contents: read"}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "permission allowed only by an unmatched allowed caller exceeds the permission limit", policy: []string{required + "}, permissions: {contents: read", required + ", ref: refs/heads/dev}, permissions: {contents: write"}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "exceeding the permission limit precedes a repository_id only match", policy: []string{idOnly + "}, permissions: {contents: write", required + "}, permissions: {contents: read"}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "different value of an other claim does not meet other conditions", policy: []string{required + ", ref: refs/heads/dev}, permissions: {contents: write"}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "prefix of a claim value does not meet other conditions", policy: []string{required + ", ref: refs/heads/mai}, permissions: {contents: write"}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "claim missing from the claims set does not meet other conditions", policy: []string{required + ", run_attempt: \"1\"}, permissions: {contents: write"}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "empty string condition does not match a missing claim", policy: []string{required + `, environment: ""}, permissions: {contents: write`}, claims: func(c map[string]string) { delete(c, "environment") }, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "other conditions unmet precedes a repository_id only match", policy: []string{idOnly + "}, permissions: {contents: write", required + ", ref: refs/heads/dev}, permissions: {contents: write"}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "repository_id only match returns its index", policy: []string{neither + "}, permissions: {contents: write", idOnly + "}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 1},
		{name: "repository differing only in case is a repository_id only match", policy: []string{`repository_id: "100", repository: tmknom/Deploy-Tools}, permissions: {contents: write`}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match ignores other claims", policy: []string{idOnly + ", ref: refs/heads/dev}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match returns the first index", policy: []string{idOnly + "}, permissions: {contents: write", neither + "}, permissions: {contents: write", idOnly + ", ref: refs/heads/main}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match precedes an earlier repository only match", policy: []string{repositoryOnly + "}, permissions: {contents: write", idOnly + "}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 1},
		{name: "repository only match returns its index", policy: []string{neither + "}, permissions: {contents: write", repositoryOnly + "}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryOnly, wantIndex: 1},
		{name: "repository only match returns the first index", policy: []string{repositoryOnly + "}, permissions: {contents: write", repositoryOnly + ", ref: refs/heads/main}, permissions: {contents: write"}, wantVerdict: VerdictRepositoryOnly, wantIndex: 0},
		{name: "allowed caller matching neither required claim", policy: []string{neither + "}, permissions: {contents: write"}, wantVerdict: VerdictNeitherMatches, wantIndex: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			document := "policy:\n"
			for _, caller := range tt.policy {
				document += "  - {claims: {" + caller + "}}\n"
			}
			claims := callerClaims()
			if tt.claims != nil {
				tt.claims(claims)
			}
			levels := tt.levels
			if levels == nil {
				levels = map[string]string{"contents": "write"}
			}
			verdict, k := mustRead(t, document).Authorize(stringclaims.New(claims), mustNewPermissions(t, levels))
			if verdict != tt.wantVerdict || k != tt.wantIndex {
				t.Errorf("Authorize = %v at %d, want %v at %d", verdict, k, tt.wantVerdict, tt.wantIndex)
			}
		})
	}
}

func TestSet_Authorize_NoAllowedCallers(t *testing.T) {
	contentsRead := mustNewPermissions(t, map[string]string{"contents": "read"})
	tests := []struct {
		name string
		set  Set
	}{
		{name: "empty policy has no allowed callers", set: mustRead(t, "policy: []\n")},
		{name: "zero set has no allowed callers", set: Set{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if verdict, k := tt.set.Authorize(stringclaims.New(callerClaims()), contentsRead); verdict != VerdictNoAllowedCallers || k != -1 {
				t.Errorf("Authorize = %v at %d, want %v at -1", verdict, k, VerdictNoAllowedCallers)
			}
		})
	}
}

// Claim の条件の組を一つ加えた許可 Caller の集合が許す要求は、加える前の集合も許す（RULE-017）。
// 加えた側だけが拒否する入力と、両方が許す入力を並べ、どちらの向きでも加えた側だけが許す入力がないことを確かめる。
//
//trace:checks AC-AUTHZ-018
func TestSet_Authorize_AddingAClaimConditionNeverWidens(t *testing.T) {
	const before = "policy:\n  - {claims: {repository_id: \"100\", repository: tmknom/deploy-tools}, permissions: {contents: write}}\n"
	tests := []struct {
		name   string
		after  string
		claims func(map[string]string)
	}{
		{name: "matching added claim", after: "ref: refs/heads/main"},
		{name: "different added claim", after: "ref: refs/heads/dev"},
		{name: "added claim missing from the claims set", after: "workflow_ref: w"},
		{name: "added claim with a changed claims set", after: "ref: refs/heads/main", claims: func(c map[string]string) { c["repository"] = "tmknom/other" }},
	}
	contentsWrite := mustNewPermissions(t, map[string]string{"contents": "write"})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := callerClaims()
			if tt.claims != nil {
				tt.claims(claims)
			}
			after := "policy:\n  - {claims: {repository_id: \"100\", repository: tmknom/deploy-tools, " + tt.after + "}, permissions: {contents: write}}\n"
			beforeVerdict, _ := mustRead(t, before).Authorize(stringclaims.New(claims), contentsWrite)
			afterVerdict, _ := mustRead(t, after).Authorize(stringclaims.New(claims), contentsWrite)
			if afterVerdict == VerdictAllowed && beforeVerdict != VerdictAllowed {
				t.Errorf("after adding a claim condition Authorize = %v, but before = %v", afterVerdict, beforeVerdict)
			}
		})
	}
}
