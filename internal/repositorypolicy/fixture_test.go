package repositorypolicy

import (
	"maps"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// validPolicy は、Claim の条件の組を 3 つ持つ許可 Caller を 1 つ持つ、有効なリポジトリポリシーである。
func validPolicy(t *testing.T) Policy {
	t.Helper()
	condition, invalid := allowedcaller.NewClaimCondition([]allowedcaller.ClaimConditionPair{
		{Name: "repository_id", Value: "100"},
		{Name: "repository", Value: "octo/deploy-tools"},
		{Name: "ref", Value: "refs/heads/main"},
	})
	if invalid != nil {
		t.Fatalf("NewClaimCondition returned %+v", invalid)
	}
	limit, err := permission.NewLimit([]permission.LimitEntry{{Name: "contents", Level: "read"}, {Name: "pull_requests", Level: "write"}})
	if err != nil {
		t.Fatalf("NewLimit returned error: %v", err)
	}
	set, duplicate := allowedcaller.NewSet([]allowedcaller.AllowedCaller{allowedcaller.NewAllowedCaller(condition, limit)})
	if duplicate != nil {
		t.Fatalf("NewSet returned duplicates %v", duplicate.Indexes)
	}
	return New(set)
}

// matchingClaims は、validPolicy の許可 Caller の Claim の条件をすべて満たす文字列の Claim の集合に、overrides の Claim を上書きして返す。
func matchingClaims(overrides map[string]string) stringclaims.StringClaims {
	claims := map[string]string{"repository_id": "100", "repository": "octo/deploy-tools", "ref": "refs/heads/main", "event_name": "push"}
	maps.Copy(claims, overrides)
	return stringclaims.New(claims)
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", levels, err)
	}
	return p
}
