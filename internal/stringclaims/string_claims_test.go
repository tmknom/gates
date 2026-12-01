package stringclaims_test

import (
	"testing"

	"github.com/tmknom/gates/internal/stringclaims"
)

func TestStringClaims_StringClaim(t *testing.T) {
	claims := stringclaims.New(map[string]string{"repository": "octo/app", "environment": ""})
	tests := []struct {
		name      string
		claim     string
		wantValue string
		wantOK    bool
	}{
		{name: "claim in the set returns its value", claim: "repository", wantValue: "octo/app", wantOK: true},
		{name: "claim with the empty string returns the empty string", claim: "environment", wantValue: "", wantOK: true},
		{name: "claim absent from the set returns false", claim: "ref", wantOK: false},
		{name: "name differing only in case returns false", claim: "Repository", wantOK: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := claims.StringClaim(tt.claim)
			if value != tt.wantValue || ok != tt.wantOK {
				t.Errorf("StringClaim(%q) = (%q, %v), want (%q, %v)", tt.claim, value, ok, tt.wantValue, tt.wantOK)
			}
		})
	}
}

func TestStringClaims_StringClaim_ZeroValueHasNoClaims(t *testing.T) {
	if value, ok := (stringclaims.StringClaims{}).StringClaim("repository"); value != "" || ok {
		t.Errorf("StringClaim = (%q, %v), want (%q, false)", value, ok, "")
	}
}

func TestNew_LaterChangesToTheMapDoNotChangeTheSet(t *testing.T) {
	values := map[string]string{"repository": "octo/app"}
	claims := stringclaims.New(values)
	values["repository"] = "octo/other"
	values["ref"] = "refs/heads/main"
	if value, ok := claims.StringClaim("repository"); value != "octo/app" || !ok {
		t.Errorf("StringClaim(repository) = (%q, %v), want (%q, true)", value, ok, "octo/app")
	}
	if _, ok := claims.StringClaim("ref"); ok {
		t.Error("StringClaim(ref) ok = true, want false")
	}
}
