package policydocument

import (
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/strictyaml"
)

// read は、キー policy だけを持つ文書の policy の値を ReadAllowedCallers で読み、集合と条件を返す。
func read(t *testing.T, document string) (allowedcaller.Set, []string) {
	t.Helper()
	var c strictyaml.Conditions
	root, ok := strictyaml.Decode(document, &c)
	fields := strictyaml.ReadFields(root, "", []string{"policy"}, &c)
	if !ok || len(c.List()) > 0 {
		t.Fatalf("document %q has conditions %q before ReadAllowedCallers", document, c.List())
	}
	set := ReadAllowedCallers(fields["policy"], "policy", &c)
	return set, c.List()
}

func mustRead(t *testing.T, document string) allowedcaller.Set {
	t.Helper()
	set, conditions := read(t, document)
	if len(conditions) > 0 {
		t.Fatalf("ReadAllowedCallers returned conditions %q", conditions)
	}
	return set
}

// value は、キー v だけを持つ文書の v の値の節を返す。
// 読み取りの関数を通さずに節を取り出し、テストする関数のほかの規則が結果に混ざらないようにする。
func value(t *testing.T, document string) strictyaml.Node {
	t.Helper()
	var c strictyaml.Conditions
	root, ok := strictyaml.Decode(document, &c)
	fields := strictyaml.ReadFields(root, "", []string{"v"}, &c)
	if !ok || len(c.List()) > 0 {
		t.Fatalf("document %q has conditions %q", document, c.List())
	}
	return fields["v"]
}

func mustNewPermissions(t *testing.T, levels map[string]string) permission.Permissions {
	t.Helper()
	p, err := permission.NewPermissions(levels)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", levels, err)
	}
	return p
}

// replaceOnce は、document の old を 1 か所だけ new に置き換える。old がなければ、変えたつもりの条件が変わらないため失敗させる。
func replaceOnce(t *testing.T, document, old, new string) string {
	t.Helper()
	if !strings.Contains(document, old) {
		t.Fatalf("document does not contain %q", old)
	}
	return strings.Replace(document, old, new, 1)
}
