package allowedcaller

import (
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/stringclaims"
)

// callerClaims は、判定の基準にする Claims Set の Claim を返す。ケースは、ここから 1 か所だけ変えてから stringclaims.New に渡す。
func callerClaims() map[string]string {
	return map[string]string{"repository_id": "100", "repository": "tmknom/deploy-tools", "ref": "refs/heads/main", "environment": ""}
}

//trace:checks AC-AUTHZ-011 AC-AUTHZ-018
func TestSet_Authorize(t *testing.T) {
	var (
		required       = pairs("repository_id", "100", "repository", "tmknom/deploy-tools")
		idOnly         = pairs("repository_id", "100", "repository", "tmknom/other")
		repositoryOnly = pairs("repository_id", "999", "repository", "tmknom/deploy-tools")
		neither        = pairs("repository_id", "999", "repository", "tmknom/other")
		contentsWrite  = map[string]string{"contents": "write"}
		contentsRead   = map[string]string{"contents": "read"}
	)
	with := func(base []ClaimConditionPair, nameValues ...string) []ClaimConditionPair {
		return slices.Concat(base, pairs(nameValues...))
	}
	caller := func(condition []ClaimConditionPair, levels map[string]string) AllowedCaller {
		return mustNewAllowedCaller(t, condition, levels)
	}
	tests := []struct {
		name        string
		callers     []AllowedCaller
		claims      func(map[string]string)
		levels      map[string]string
		wantVerdict Verdict
		wantIndex   int
	}{
		{name: "allowed caller with only the required claims allows", callers: []AllowedCaller{caller(required, contentsWrite)}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "allowed caller with a matching other claim allows", callers: []AllowedCaller{caller(with(required, "ref", "refs/heads/main"), contentsWrite)}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "empty string condition matches an empty string claim", callers: []AllowedCaller{caller(with(required, "environment", ""), contentsWrite)}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "union of two matched permission limits allows what neither allows alone", callers: []AllowedCaller{caller(required, contentsWrite), caller(with(required, "ref", "refs/heads/main"), map[string]string{"issues": "write"})}, levels: map[string]string{"contents": "write", "issues": "write"}, wantVerdict: VerdictAllowed, wantIndex: -1},
		{name: "permission outside the matched permission limits exceeds them", callers: []AllowedCaller{caller(required, contentsRead)}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "permission allowed only by an unmatched allowed caller exceeds the permission limit", callers: []AllowedCaller{caller(required, contentsRead), caller(with(required, "ref", "refs/heads/dev"), contentsWrite)}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "exceeding the permission limit precedes a repository_id only match", callers: []AllowedCaller{caller(idOnly, contentsWrite), caller(required, contentsRead)}, wantVerdict: VerdictExceedsPermissionLimit, wantIndex: -1},
		{name: "different value of an other claim does not meet other conditions", callers: []AllowedCaller{caller(with(required, "ref", "refs/heads/dev"), contentsWrite)}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "prefix of a claim value does not meet other conditions", callers: []AllowedCaller{caller(with(required, "ref", "refs/heads/mai"), contentsWrite)}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "claim missing from the claims set does not meet other conditions", callers: []AllowedCaller{caller(with(required, "run_attempt", "1"), contentsWrite)}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "empty string condition does not match a missing claim", callers: []AllowedCaller{caller(with(required, "environment", ""), contentsWrite)}, claims: func(c map[string]string) { delete(c, "environment") }, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "other conditions unmet precedes a repository_id only match", callers: []AllowedCaller{caller(idOnly, contentsWrite), caller(with(required, "ref", "refs/heads/dev"), contentsWrite)}, wantVerdict: VerdictOtherConditionsUnmet, wantIndex: -1},
		{name: "repository_id only match returns its index", callers: []AllowedCaller{caller(neither, contentsWrite), caller(idOnly, contentsWrite)}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 1},
		{name: "repository differing only in case is a repository_id only match", callers: []AllowedCaller{caller(pairs("repository_id", "100", "repository", "tmknom/Deploy-Tools"), contentsWrite)}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match ignores other claims", callers: []AllowedCaller{caller(with(idOnly, "ref", "refs/heads/dev"), contentsWrite)}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match returns the first index", callers: []AllowedCaller{caller(idOnly, contentsWrite), caller(neither, contentsWrite), caller(with(idOnly, "ref", "refs/heads/main"), contentsWrite)}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 0},
		{name: "repository_id only match precedes an earlier repository only match", callers: []AllowedCaller{caller(repositoryOnly, contentsWrite), caller(idOnly, contentsWrite)}, wantVerdict: VerdictRepositoryIDOnly, wantIndex: 1},
		{name: "repository only match returns its index", callers: []AllowedCaller{caller(neither, contentsWrite), caller(repositoryOnly, contentsWrite)}, wantVerdict: VerdictRepositoryOnly, wantIndex: 1},
		{name: "repository only match returns the first index", callers: []AllowedCaller{caller(repositoryOnly, contentsWrite), caller(with(repositoryOnly, "ref", "refs/heads/main"), contentsWrite)}, wantVerdict: VerdictRepositoryOnly, wantIndex: 0},
		{name: "allowed caller matching neither required claim", callers: []AllowedCaller{caller(neither, contentsWrite)}, wantVerdict: VerdictNeitherMatches, wantIndex: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := callerClaims()
			if tt.claims != nil {
				tt.claims(claims)
			}
			levels := tt.levels
			if levels == nil {
				levels = contentsWrite
			}
			verdict, k := mustNewSet(t, tt.callers...).Authorize(stringclaims.New(claims), mustNewPermissions(t, levels))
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
		{name: "set made from no allowed callers has no allowed callers", set: mustNewSet(t)},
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
	required := pairs("repository_id", "100", "repository", "tmknom/deploy-tools")
	contentsWrite := map[string]string{"contents": "write"}
	tests := []struct {
		name   string
		added  []ClaimConditionPair
		claims func(map[string]string)
	}{
		{name: "matching added claim", added: pairs("ref", "refs/heads/main")},
		{name: "different added claim", added: pairs("ref", "refs/heads/dev")},
		{name: "added claim missing from the claims set", added: pairs("workflow_ref", "w")},
		{name: "added claim with a changed claims set", added: pairs("ref", "refs/heads/main"), claims: func(c map[string]string) { c["repository"] = "tmknom/other" }},
	}
	permissions := mustNewPermissions(t, contentsWrite)
	before := mustNewSet(t, mustNewAllowedCaller(t, required, contentsWrite))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := callerClaims()
			if tt.claims != nil {
				tt.claims(claims)
			}
			after := mustNewSet(t, mustNewAllowedCaller(t, slices.Concat(required, tt.added), contentsWrite))
			beforeVerdict, _ := before.Authorize(stringclaims.New(claims), permissions)
			afterVerdict, _ := after.Authorize(stringclaims.New(claims), permissions)
			if afterVerdict == VerdictAllowed && beforeVerdict != VerdictAllowed {
				t.Errorf("after adding a claim condition Authorize = %v, but before = %v", afterVerdict, beforeVerdict)
			}
		})
	}
}
