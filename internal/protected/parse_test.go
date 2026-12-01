package protected

import (
	"errors"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "document with comments is parsed", document: validDocument},
		{name: "empty repositories are parsed", document: "repositories: []\n"},
		{name: "document end marker is accepted", document: "---\nrepositories: []\n...\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.document)
			if err != nil {
				t.Fatalf("Parse returned error: %v", err)
			}
			if got.IsZero() {
				t.Error("IsZero() = true for a parsed list, want false")
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestParse_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "invalid UTF-8 stops before decoding", document: "\uFEFFrepositories: \xff\n", want: "must be valid UTF-8"},
		{name: "text and structure conditions are reported together", document: "\uFEFFrepositories: []\nversion: \"1\"\n", want: "must not contain a byte order mark; document has an unknown key"},
		{name: "text condition is reported with a syntax error", document: "a: !x [\n", want: "line 1: must not have an explicit tag; line 1: is not valid YAML"},
		{name: "document count and structure conditions are reported together", document: "repositories: {}\n---\n", want: "must be a single document; repositories must be a sequence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.document)
			want := "invalid protected repositories: " + tt.want
			if !errors.Is(err, ErrInvalidRepositories) || err.Error() != want {
				t.Errorf("Parse error = %v, want %q", err, want)
			}
			if !got.IsZero() {
				t.Error("IsZero() = false for a rejected document, want true")
			}
		})
	}
}

//trace:checks AC-AUTHZ-013
func TestParse_ErrorDoesNotContainInput(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "syntax error", document: "repositories: [secret_value\n"},
		{name: "unknown keys", document: "repositories: []\nsecret_key: secret_value\n"},
		{name: "malformed ids", document: "repositories:\n  - {repository: {id: \"secret_value\", name: a}, policy: []}\n  - {repository: {id: \"92233720368547758079\", name: b}, policy: []}\n"},
		{name: "malformed and duplicate names", document: "repositories:\n  - {repository: {id: \"1\", name: secret/value}, policy: []}\n  - {repository: {id: \"2\", name: secret_value}, policy: []}\n  - {repository: {id: \"3\", name: SECRET_VALUE}, policy: []}\n"},
		{name: "claims missing a required claim and duplicate claims", document: replaceOnce(t, replaceOnce(t, validDocument, "ref: refs/heads/main", "secret_claim: secret_value"), "policy: []", "policy: [{claims: {secret_claim: secret_value}, permissions: {contents: read}}, {claims: {repository_id: \"9\", repository: secret/value}, permissions: {contents: read}}, {claims: {repository: secret/value, repository_id: \"9\"}, permissions: {contents: read}}]")},
		{name: "permissions outside allowed permissions", document: replaceOnce(t, validDocument, "pull_requests: read", "secret_value: secret_level")},
		{name: "comments and keys in a rejected document", document: "# secret_value\nrepositories: {secret_key: secret_value}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.document)
			if err == nil {
				t.Fatal("Parse returned no error")
			}
			if msg := err.Error(); strings.Contains(strings.ToLower(msg), "secret") || strings.Contains(msg, "9223372036854775807") || strings.Contains(msg, "yaml:") {
				t.Errorf("error message %q contains the input or the library message", msg)
			}
		})
	}
}
