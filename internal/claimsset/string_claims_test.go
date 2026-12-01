package claimsset_test

import (
	"testing"

	"github.com/tmknom/gates/internal/claimsset"
)

//trace:checks AC-AUTHZ-018
func TestStringClaims_StringClaim(t *testing.T) {
	const payload = `{` +
		`"repository":"octo/app",` +
		`"environment":"",` +
		`"exp":1700000000,` +
		`"out_of_range":1e999,` +
		`"enabled":true,` +
		`"disabled":false,` +
		`"absent_value":null,` +
		`"list":["a"],` +
		`"object":{"nested_only":"x"},` +
		`"slash":"a\/b",` +
		`"escaped":"\u0041\u00e9",` +
		`"pair":"\ud83d\ude00",` +
		`"separator":"a` + "\u2028" + `b",` +
		`"control":"a\u0001b",` +
		`"\u0072ef":"refs/heads/main"` +
		`}`
	tests := []struct {
		name      string
		claim     string
		wantValue string
		wantOK    bool
	}{
		{name: "string claim returns its value", claim: "repository", wantValue: "octo/app", wantOK: true},
		{name: "empty string claim returns the empty string", claim: "environment", wantValue: "", wantOK: true},
		{name: "claim absent from the claims set returns false", claim: "job_workflow_ref", wantOK: false},
		{name: "number claim returns false", claim: "exp", wantOK: false},
		{name: "number claim out of the float64 range returns false", claim: "out_of_range", wantOK: false},
		{name: "true claim returns false", claim: "enabled", wantOK: false},
		{name: "false claim returns false", claim: "disabled", wantOK: false},
		{name: "null claim returns false", claim: "absent_value", wantOK: false},
		{name: "array claim returns false", claim: "list", wantOK: false},
		{name: "object claim returns false", claim: "object", wantOK: false},
		{name: "name only inside a nested object returns false", claim: "nested_only", wantOK: false},
		{name: "solidus escape is unescaped", claim: "slash", wantValue: "a/b", wantOK: true},
		{name: "unicode escapes are unescaped", claim: "escaped", wantValue: "A\u00e9", wantOK: true},
		{name: "surrogate pair escape is unescaped", claim: "pair", wantValue: "\U0001F600", wantOK: true},
		{name: "line separator escaped by the re-encoding is unescaped", claim: "separator", wantValue: "a\u2028b", wantOK: true},
		{name: "control character escape is unescaped", claim: "control", wantValue: "a\x01b", wantOK: true},
		{name: "name written with an escape is looked up by the unescaped name", claim: "ref", wantValue: "refs/heads/main", wantOK: true},
		{name: "name written with an escape is not looked up by its escaped form", claim: `\u0072ef`, wantOK: false},
		{name: "name differing only in case returns false", claim: "Repository", wantOK: false},
	}
	verified, err := claimsset.NewSignatureVerified([]byte(payload))
	if err != nil {
		t.Fatalf("NewSignatureVerified returned error: %v", err)
	}
	claims := verified.StringClaims()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, ok := claims.StringClaim(tt.claim)
			if value != tt.wantValue || ok != tt.wantOK {
				t.Errorf("StringClaim(%q) = (%q, %v), want (%q, %v)", tt.claim, value, ok, tt.wantValue, tt.wantOK)
			}
		})
	}
}

func TestStringClaims_StringClaim_ZeroValue(t *testing.T) {
	claims := claimsset.SignatureVerified{}.StringClaims()
	for _, name := range []string{"repository_id", "repository", ""} {
		if value, ok := claims.StringClaim(name); value != "" || ok {
			t.Errorf("StringClaim(%q) = (%q, %v), want (%q, false)", name, value, ok, "")
		}
	}
}
