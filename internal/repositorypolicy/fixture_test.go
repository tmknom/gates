package repositorypolicy

import (
	"maps"
	"testing"

	"github.com/tmknom/gates/internal/permission"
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

// stringClaims は、Claim の名前から文字列の値を引く Claims Set の fake である。map にない名前は、Claims Set にない Claim と値が文字列でない Claim を表す。
type stringClaims map[string]string

func (s stringClaims) StringClaim(name string) (string, bool) {
	value, ok := s[name]
	return value, ok
}

// matchingClaims は、validDocument の許可 Caller の Claim の条件をすべて満たす Claims Set に、overrides の Claim を上書きした fake を返す。
func matchingClaims(overrides map[string]string) stringClaims {
	claims := stringClaims{"repository_id": "100", "repository": "octo/deploy-tools", "ref": "refs/heads/main", "event_name": "push"}
	maps.Copy(claims, overrides)
	return claims
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", levels, err)
	}
	return p
}
