package allowedcaller

import (
	"testing"

	"github.com/tmknom/gates/internal/permission"
)

// pairs は、名前と値を交互に並べた列から、Claim の条件の組の列を作る。
func pairs(nameValues ...string) []ClaimConditionPair {
	result := make([]ClaimConditionPair, 0, len(nameValues)/2)
	for i := 0; i+1 < len(nameValues); i += 2 {
		result = append(result, ClaimConditionPair{Name: nameValues[i], Value: nameValues[i+1]})
	}
	return result
}

func mustNewAllowedCaller(t *testing.T, condition []ClaimConditionPair, levels map[string]string) AllowedCaller {
	t.Helper()
	c, invalid := NewClaimCondition(condition)
	if invalid != nil {
		t.Fatalf("NewClaimCondition(%q) returned %+v", condition, invalid)
	}
	return NewAllowedCaller(c, mustNewLimit(t, levels))
}

func mustNewSet(t *testing.T, callers ...AllowedCaller) Set {
	t.Helper()
	set, duplicate := NewSet(callers)
	if duplicate != nil {
		t.Fatalf("NewSet returned duplicates %v", duplicate.Indexes)
	}
	return set
}

func mustNewLimit(t *testing.T, levels map[string]string) permission.Limit {
	t.Helper()
	entries := make([]permission.LimitEntry, 0, len(levels))
	for name, level := range levels {
		entries = append(entries, permission.LimitEntry{Name: name, Level: level})
	}
	limit, err := permission.NewLimit(entries)
	if err != nil {
		t.Fatalf("NewLimit(%v) returned error: %v", levels, err)
	}
	return limit
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", levels, err)
	}
	return p
}
