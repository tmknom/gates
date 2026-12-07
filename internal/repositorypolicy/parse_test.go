package repositorypolicy

import (
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
)

func TestParse(t *testing.T) {
	contentsRead := mustNewPermissions(t, map[string]string{"contents": "read"})
	tests := []struct {
		name        string
		document    string
		wantVerdict allowedcaller.Verdict
	}{
		{name: "document of the format example is parsed", document: validDocument, wantVerdict: allowedcaller.VerdictAllowed},
		{name: "empty policy is parsed as allowing no caller", document: "version: v1alpha1\npolicy: []\n", wantVerdict: allowedcaller.VerdictNoAllowedCallers},
		{name: "quoted version is accepted", document: replaceOnce(t, validDocument, "version: v1alpha1", `version: "v1alpha1"`), wantVerdict: allowedcaller.VerdictAllowed},
		{name: "CRLF line breaks are accepted", document: strings.ReplaceAll(validDocument, "\n", "\r\n"), wantVerdict: allowedcaller.VerdictAllowed},
		{name: "document at the size limit is parsed", document: padded(t, validDocument, 65536), wantVerdict: allowedcaller.VerdictAllowed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set, reason, rejected := parse(tt.document)
			if rejected {
				t.Fatalf("parse rejected the document: %v", reason)
			}
			if verdict, _ := set.Authorize(matchingClaims(nil), contentsRead); verdict != tt.wantVerdict {
				t.Errorf("verdict = %v, want %v", verdict, tt.wantVerdict)
			}
		})
	}
}

//trace:checks AC-AUTHZ-015
func TestParse_Invalid(t *testing.T) {
	allowedCaller := "  - claims:\n      repository_id: \"200\"\n      repository: octo/release-tools\n    permissions:\n      contents: read\n"
	tests := []struct {
		name     string
		document string
	}{
		// 文書
		{name: "empty document", document: ""},
		{name: "comment only document", document: "# policy: []\n"},
		{name: "null document", document: "null\n"},
		{name: "unknown top-level key", document: validDocument + "callers: []\n"},
		{name: "duplicate policy key", document: validDocument + "policy: []\n"},
		{name: "multiple documents", document: validDocument + "---\n" + validDocument},
		// 書式のバージョン
		{name: "missing version", document: replaceOnce(t, validDocument, "version: v1alpha1\n", "")},
		{name: "version v1", document: replaceOnce(t, validDocument, "version: v1alpha1", "version: v1")},
		{name: "version v1alpha2", document: replaceOnce(t, validDocument, "version: v1alpha1", "version: v1alpha2")},
		{name: "version differing only in case", document: replaceOnce(t, validDocument, "version: v1alpha1", "version: V1alpha1")},
		{name: "integer version", document: replaceOnce(t, validDocument, "version: v1alpha1", "version: 1")},
		{name: "null version", document: replaceOnce(t, validDocument, "version: v1alpha1", "version:")},
		// 許可 Caller の列
		{name: "missing policy", document: "version: v1alpha1\n"},
		{name: "null policy", document: "version: v1alpha1\npolicy: ~\n"},
		{name: "document of the previous format", document: "callers:\n  - repository_id: \"100\"\n    repository_name: deploy-tools\n    permissions:\n      contents: read\n"},
		// 文字と YAML の機能
		{name: "byte order mark", document: "\uFEFF" + validDocument},
		{name: "anchor", document: replaceOnce(t, validDocument, "ref: refs/heads/main", "ref: &r refs/heads/main")},
		{name: "explicit tag", document: replaceOnce(t, validDocument, "ref: refs/heads/main", "ref: !!str refs/heads/main")},
		// Claim の条件
		{name: "unquoted repository id", document: replaceOnce(t, validDocument, `repository_id: "100"`, "repository_id: 100")},
		{name: "missing repository_id", document: replaceOnce(t, validDocument, "      repository_id: \"100\"\n", "")},
		{name: "missing repository", document: replaceOnce(t, validDocument, "      repository: octo/deploy-tools\n", "")},
		{name: "empty claims", document: "version: v1alpha1\npolicy:\n  - claims: {}\n    permissions:\n      contents: read\n"},
		{name: "duplicate allowed caller differing only in key order", document: validDocument + "  - claims:\n      ref: refs/heads/main\n      repository: octo/deploy-tools\n      repository_id: \"100\"\n    permissions:\n      issues: read\n"},
		// 権限の上限
		{name: "empty permissions", document: replaceOnce(t, validDocument, "    permissions:\n      contents: read\n      pull_requests: write\n", "    permissions: {}\n")},
		{name: "permission name outside allowed permissions", document: replaceOnce(t, validDocument, "contents: read", "members: read")},
		{name: "level not defined for the permission name", document: replaceOnce(t, validDocument, "contents: read", "contents: admin")},
		// 一部だけが正しい文書
		{name: "valid allowed caller with an allowed caller missing repository_id", document: validDocument + strings.Replace(allowedCaller, "      repository_id: \"200\"\n", "", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, reason, rejected := parse(tt.document)
			if want := "repository policy is invalid"; !rejected || reason.String() != want {
				t.Errorf("parse = (%q, %v), want (%q, true)", reason, rejected, want)
			}
		})
	}
}

//trace:checks AC-AUTHZ-015
func TestParse_TooLarge(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "valid document over the size limit", document: padded(t, validDocument, 65537)},
		{name: "document over the size limit is rejected before reading YAML", document: padded(t, replaceOnce(t, validDocument, "deploy-tools", "!deploy-\xfftools"), 65537)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, reason, rejected := parse(tt.document)
			if want := "repository policy is too large"; !rejected || reason.String() != want {
				t.Errorf("parse = (%q, %v), want (%q, true)", reason, rejected, want)
			}
		})
	}
}

// replaceOnce は、document の old を 1 か所だけ new に置き換える。old がなければ、変えたつもりの条件が変わらないため失敗させる。
func replaceOnce(t *testing.T, document, old, new string) string {
	t.Helper()
	if !strings.Contains(document, old) {
		t.Fatalf("document does not contain %q", old)
	}
	return strings.Replace(document, old, new, 1)
}

// padded は、document の末尾にコメントの行を足し、ちょうど size バイトの文書にする。
func padded(t *testing.T, document string, size int) string {
	t.Helper()
	padding := size - len(document) - len("#\n")
	if padding < 0 {
		t.Fatalf("document of %d bytes does not fit in %d bytes", len(document), size)
	}
	return document + "#" + strings.Repeat("x", padding) + "\n"
}
