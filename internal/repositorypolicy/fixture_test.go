package repositorypolicy

import (
	"maps"
	"testing"

	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// validDocument は、YAML Formats の書式の例と同じ形の、有効なリポジトリポリシーである。
const validDocument = `version: v1alpha1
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

// matchingClaims は、validDocument の許可 Caller の Claim の条件をすべて満たす文字列の Claim の集合に、overrides の Claim を上書きして返す。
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
