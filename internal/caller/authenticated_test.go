package caller_test

import (
	"testing"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/stringclaims"
)

// 認証済みの Caller は、組にした Caller と文字列の Claim の集合を、取り替えずに返す。認可が同じ JWT に由来する組で判定するため
func TestNewAuthenticated_ReturnsThePairItWasCreatedFrom(t *testing.T) {
	c, err := caller.NewCaller(11, 22, 33, 1, caller.WorkflowTriggerAttributes{})
	if err != nil {
		t.Fatalf("NewCaller returned error: %v", err)
	}
	claims := stringclaims.New(map[string]string{"repository_id": "22", "repository": "octo/app"})

	got := caller.NewAuthenticated(c, claims)

	if got.Caller() != c {
		t.Errorf("Caller() = %+v, want %+v", got.Caller(), c)
	}
	if value, ok := got.StringClaims().StringClaim("repository"); value != "octo/app" || !ok {
		t.Errorf("StringClaims().StringClaim(repository) = (%q, %v), want (%q, true)", value, ok, "octo/app")
	}
}
