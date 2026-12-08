package policydocument

import (
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/stringclaims"
)

// validPolicyDocument は、有効なリポジトリポリシーの文書である。
const validPolicyDocument = `version: v1alpha1
policy:
  # 共通のビルド基盤
  - claims:
      repository_id: "100"
      repository: octo/deploy-tools
      ref: refs/heads/main
    permissions:
      contents: read
      pull_requests: write
`

// policyCallerClaims は、validPolicyDocument の許可 Caller の Claim の条件をすべて満たす文字列の Claim の集合である。
var policyCallerClaims = stringclaims.New(map[string]string{"repository_id": "100", "repository": "octo/deploy-tools", "ref": "refs/heads/main", "event_name": "push"})

func TestReadRepositoryPolicy(t *testing.T) {
	tests := []struct {
		name   string
		result repositorypolicy.FetchResult
		want   string
	}{
		{name: "valid document is a valid repository policy", result: repositorypolicy.Document(validPolicyDocument)},
		{name: "invalid document is invalid", result: repositorypolicy.Document("callers: []\n"), want: "repository policy is invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, _ := ReadRepositoryPolicy(tt.result).Authorize(policyCallerClaims, mustNewPermissions(t, map[string]string{"contents": "read"}))
			if got := reason.String(); got != tt.want {
				t.Errorf("Authorize reason = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadRepositoryPolicyDocument(t *testing.T) {
	contentsRead := mustNewPermissions(t, map[string]string{"contents": "read"})
	tests := []struct {
		name     string
		document string
		// wantReason は、validPolicyDocument の許可 Caller に当たる Caller の要求を判定した拒否の理由である。空なら許す
		wantReason string
	}{
		{name: "document of the format example is parsed", document: validPolicyDocument},
		{name: "empty policy is parsed as allowing no caller", document: "version: v1alpha1\npolicy: []\n", wantReason: "repository policy lists no allowed callers"},
		{name: "quoted version is accepted", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", `version: "v1alpha1"`)},
		{name: "CRLF line breaks are accepted", document: strings.ReplaceAll(validPolicyDocument, "\n", "\r\n")},
		{name: "document at the size limit is parsed", document: padded(t, validPolicyDocument, 65536)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if reason, _ := readRepositoryPolicy(tt.document).Authorize(policyCallerClaims, contentsRead); reason.String() != tt.wantReason {
				t.Errorf("Authorize reason = %q, want %q", reason, tt.wantReason)
			}
		})
	}
}

//trace:checks AC-AUTHZ-015
func TestReadRepositoryPolicyDocument_Invalid(t *testing.T) {
	allowedCaller := "  - claims:\n      repository_id: \"200\"\n      repository: octo/release-tools\n    permissions:\n      contents: read\n"
	tests := []struct {
		name     string
		document string
	}{
		// 文書
		{name: "empty document", document: ""},
		{name: "comment only document", document: "# policy: []\n"},
		{name: "null document", document: "null\n"},
		{name: "unknown top-level key", document: validPolicyDocument + "callers: []\n"},
		{name: "duplicate policy key", document: validPolicyDocument + "policy: []\n"},
		{name: "multiple documents", document: validPolicyDocument + "---\n" + validPolicyDocument},
		// 書式のバージョン
		{name: "missing version", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1\n", "")},
		{name: "version v1", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", "version: v1")},
		{name: "version v1alpha2", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", "version: v1alpha2")},
		{name: "version differing only in case", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", "version: V1alpha1")},
		{name: "integer version", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", "version: 1")},
		{name: "null version", document: replaceOnce(t, validPolicyDocument, "version: v1alpha1", "version:")},
		// 許可 Caller の列
		{name: "missing policy", document: "version: v1alpha1\n"},
		{name: "null policy", document: "version: v1alpha1\npolicy: ~\n"},
		{name: "document of the previous format", document: "callers:\n  - repository_id: \"100\"\n    repository_name: deploy-tools\n    permissions:\n      contents: read\n"},
		// 文字と YAML の機能
		{name: "byte order mark", document: "\uFEFF" + validPolicyDocument},
		{name: "anchor", document: replaceOnce(t, validPolicyDocument, "ref: refs/heads/main", "ref: &r refs/heads/main")},
		{name: "explicit tag", document: replaceOnce(t, validPolicyDocument, "ref: refs/heads/main", "ref: !!str refs/heads/main")},
		// Claim の条件
		{name: "unquoted repository id", document: replaceOnce(t, validPolicyDocument, `repository_id: "100"`, "repository_id: 100")},
		{name: "missing repository_id", document: replaceOnce(t, validPolicyDocument, "      repository_id: \"100\"\n", "")},
		{name: "missing repository", document: replaceOnce(t, validPolicyDocument, "      repository: octo/deploy-tools\n", "")},
		{name: "empty claims", document: "version: v1alpha1\npolicy:\n  - claims: {}\n    permissions:\n      contents: read\n"},
		{name: "duplicate allowed caller differing only in key order", document: validPolicyDocument + "  - claims:\n      ref: refs/heads/main\n      repository: octo/deploy-tools\n      repository_id: \"100\"\n    permissions:\n      issues: read\n"},
		// 権限の上限
		{name: "empty permissions", document: replaceOnce(t, validPolicyDocument, "    permissions:\n      contents: read\n      pull_requests: write\n", "    permissions: {}\n")},
		{name: "permission name outside allowed permissions", document: replaceOnce(t, validPolicyDocument, "contents: read", "members: read")},
		{name: "level not defined for the permission name", document: replaceOnce(t, validPolicyDocument, "contents: read", "contents: admin")},
		// 一部だけが正しい文書
		{name: "valid allowed caller with an allowed caller missing repository_id", document: validPolicyDocument + strings.Replace(allowedCaller, "      repository_id: \"200\"\n", "", 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, denied := readRepositoryPolicy(tt.document).Authorize(policyCallerClaims, mustNewPermissions(t, map[string]string{"contents": "read"}))
			if want := "repository policy is invalid"; !denied || reason.String() != want {
				t.Errorf("Authorize = (%q, %v), want (%q, true)", reason, denied, want)
			}
		})
	}
}

//trace:checks AC-AUTHZ-015
func TestReadRepositoryPolicyDocument_TooLarge(t *testing.T) {
	tests := []struct {
		name     string
		document string
	}{
		{name: "valid document over the size limit", document: padded(t, validPolicyDocument, 65537)},
		{name: "document over the size limit is rejected before reading YAML", document: padded(t, replaceOnce(t, validPolicyDocument, "deploy-tools", "!deploy-\xfftools"), 65537)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason, denied := readRepositoryPolicy(tt.document).Authorize(policyCallerClaims, mustNewPermissions(t, map[string]string{"contents": "read"}))
			if want := "repository policy is too large"; !denied || reason.String() != want {
				t.Errorf("Authorize = (%q, %v), want (%q, true)", reason, denied, want)
			}
		})
	}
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
