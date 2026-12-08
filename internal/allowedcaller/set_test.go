package allowedcaller

import (
	"fmt"
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/stringclaims"
)

func TestNewSet(t *testing.T) {
	contentsRead := map[string]string{"contents": "read"}
	tests := []struct {
		name    string
		callers []AllowedCaller
	}{
		{name: "same required claims with a different other claim", callers: []AllowedCaller{
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "ref", "refs/heads/main"), contentsRead),
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "ref", "refs/heads/dev"), contentsRead),
		}},
		{name: "value containing the separators of another pair", callers: []AllowedCaller{
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "x", "1:y:2"), contentsRead),
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "x", "1", "y", "2"), contentsRead),
		}},
		{name: "value containing the length-prefixed form of another pair", callers: []AllowedCaller{
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "x", "10:y0:2"), contentsRead),
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "x", "1", "y", "2"), contentsRead),
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, duplicate := NewSet(tt.callers)
			if duplicate != nil || len(set.callers) != len(tt.callers) {
				t.Errorf("NewSet = %d callers, %+v, want %d callers", len(set.callers), duplicate, len(tt.callers))
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestNewSet_Duplicate(t *testing.T) {
	contentsRead := map[string]string{"contents": "read"}
	required := pairs("repository_id", "100", "repository", "a/b")
	tests := []struct {
		name    string
		callers []AllowedCaller
		want    []int
	}{
		{name: "same claims", callers: []AllowedCaller{
			mustNewAllowedCaller(t, required, contentsRead),
			mustNewAllowedCaller(t, required, contentsRead),
		}, want: []int{1}},
		{name: "same claims in a different order", callers: []AllowedCaller{
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "ref", "main"), contentsRead),
			mustNewAllowedCaller(t, pairs("ref", "main", "repository", "a/b", "repository_id", "100"), contentsRead),
		}, want: []int{1}},
		{name: "same other claims in a different order", callers: []AllowedCaller{
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "ref", "main", "environment", "prod"), contentsRead),
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "environment", "prod", "ref", "main"), contentsRead),
		}, want: []int{1}},
		{name: "same claims with different permissions", callers: []AllowedCaller{
			mustNewAllowedCaller(t, required, contentsRead),
			mustNewAllowedCaller(t, required, map[string]string{"issues": "write"}),
		}, want: []int{1}},
		{name: "every later duplicate returns its index", callers: []AllowedCaller{
			mustNewAllowedCaller(t, required, contentsRead),
			mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b", "ref", "main"), contentsRead),
			mustNewAllowedCaller(t, required, contentsRead),
			mustNewAllowedCaller(t, required, contentsRead),
		}, want: []int{2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, duplicate := NewSet(tt.callers)
			if duplicate == nil || !slices.Equal(duplicate.Indexes, tt.want) || len(set.callers) != 0 {
				t.Errorf("NewSet = %d callers, %+v, want no callers and indexes %v", len(set.callers), duplicate, tt.want)
			}
		})
	}
}

// 集合は作った後に変わらない。渡した列を後で書き換えても、確かめた重複のない状態と判定が変わらないため
func TestNewSet_KeepsItsCallersWhenThePassedListChanges(t *testing.T) {
	allowed := mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "tmknom/deploy-tools"), map[string]string{"contents": "read"})
	other := mustNewAllowedCaller(t, pairs("repository_id", "999", "repository", "tmknom/other"), map[string]string{"contents": "read"})
	callers := []AllowedCaller{allowed}
	set := mustNewSet(t, callers...)
	callers[0] = other
	if verdict, _ := set.Authorize(stringclaims.New(callerClaims()), mustNewPermissions(t, map[string]string{"contents": "read"})); verdict != VerdictAllowed {
		t.Errorf("Authorize = %v, want %v", verdict, VerdictAllowed)
	}
}

// NewAllowedCaller を経ていない許可 Caller は、Claim の条件の不変条件を確かめていないため、集合に入れられない
func TestNewSet_ZeroAllowedCallerPanics(t *testing.T) {
	defer func() {
		if got, want := fmt.Sprint(recover()), "zero value of allowedcaller.AllowedCaller"; got != want {
			t.Errorf("panic value = %v, want %q", got, want)
		}
	}()
	_, _ = NewSet([]AllowedCaller{mustNewAllowedCaller(t, pairs("repository_id", "100", "repository", "a/b"), map[string]string{"contents": "read"}), {}})
}

// NewClaimCondition を経ていない Claim の条件は、必須の組を確かめていないため、許可 Caller にできない
func TestNewAllowedCaller_ZeroClaimConditionPanics(t *testing.T) {
	defer func() {
		if got, want := fmt.Sprint(recover()), "zero value of allowedcaller.ClaimCondition"; got != want {
			t.Errorf("panic value = %v, want %q", got, want)
		}
	}()
	NewAllowedCaller(ClaimCondition{}, mustNewLimit(t, map[string]string{"contents": "read"}))
}
