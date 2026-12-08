package policydocument

import (
	"fmt"
	"strings"

	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/strictyaml"
)

var (
	protectedDocumentKeys   = []string{"repositories"}
	protectedRepositoryKeys = []string{"repository", "policy"}
	repositoryKeys          = []string{"id", "name"}
)

// protectedRepositoryConditions は、保護対象 1 件の誤りを、重複の誤りを差し込む位置で分けて集める。
// 重複は列の全体から判定するが、誤りは Repository ID、リポジトリ名、許可 Caller の列の順に、保護対象ごとに書かれた順に示すため。
type protectedRepositoryConditions struct {
	// throughID は、保護対象と repository の対応の誤りと、Repository ID の誤りである。Repository ID の重複はこの後に示す
	throughID strictyaml.Conditions
	// name は、リポジトリ名の誤りである。リポジトリ名の重複はこの後に示す
	name   strictyaml.Conditions
	policy strictyaml.Conditions
}

// ReadProtectedRepositories は、YAML Formats の「Protected Repositories」の文書から、INV-016 を満たす保護対象の一覧を作る。
// 満たさなかった条件をすべて、位置とともに一つの誤りとして返す理由は Lambda Design の「Runtime Entry」に記述する。
func ReadProtectedRepositories(document string) (protected.Repositories, error) {
	var c strictyaml.Conditions
	root, ok := strictyaml.Decode(document, &c)
	if !ok {
		return protected.Repositories{}, invalidProtectedRepositories(&c)
	}
	repositories := readProtectedDocument(root, &c)
	if len(c.List()) > 0 {
		return protected.Repositories{}, invalidProtectedRepositories(&c)
	}
	// 一覧を作れないのは、値を読めずに条件を加えたときだけである。条件なしにゼロ値の一覧を返すと、初期化の失敗が要求ごとの内部障害に遅れる
	nonzero.Require(repositories)
	return repositories, nil
}

// invalidProtectedRepositories は、集めた条件を 1 行につないだ誤りを返す。改行でつながない理由は permission.NewIssuablePermissions と同じである。
func invalidProtectedRepositories(c *strictyaml.Conditions) error {
	return fmt.Errorf("%w: %s", ErrInvalidProtectedRepositories, strings.Join(c.List(), "; "))
}

// readProtectedDocument は、書式の表に沿って構文木を固定の深さでたどり、保護対象の一覧を作り、作れない誤りを位置とともに c に加える。
// 種類の違う値と未知のキーの値の中はたどらない。その位置がすでに誤りで、中の値は書式のどの位置にも当たらないためである。このため、たどる深さは入力によらず書式の深さに収まる。
// Repository ID かリポジトリ名を読めなかった保護対象もゼロ値で一覧の構築に渡し、読めた値を重複の判定に含める。読めなかった値は条件をすでに加えているため、一覧の構築が返す値の誤りは示さない。
func readProtectedDocument(root strictyaml.Node, c *strictyaml.Conditions) protected.Repositories {
	fields := strictyaml.ReadFields(root, "", protectedDocumentKeys, c)
	items := strictyaml.ReadSequence(fields["repositories"], "repositories", c)
	conditions := make([]protectedRepositoryConditions, len(items))
	var repositories []protected.Repository
	var positions []int
	for i, item := range items {
		r, ok := readProtectedRepository(item, fmt.Sprintf("repositories[%d]", i), &conditions[i])
		if !ok {
			continue
		}
		repositories = append(repositories, r)
		positions = append(positions, i)
	}
	list, invalid := protected.NewRepositories(repositories)
	if invalid != nil {
		for _, k := range invalid.DuplicateIDIndexes {
			i := positions[k]
			conditions[i].throughID.Add("repositories[%d].repository.id is a duplicate", i)
		}
		for _, k := range invalid.DuplicateNameIndexes {
			i := positions[k]
			conditions[i].name.Add("repositories[%d].repository.name is a duplicate", i)
		}
	}
	for i := range conditions {
		for _, bucket := range []*strictyaml.Conditions{&conditions[i].throughID, &conditions[i].name, &conditions[i].policy} {
			for _, condition := range bucket.List() {
				c.Add("%s", condition)
			}
		}
	}
	return list
}

// readProtectedRepository は、保護対象を一つ読む。保護対象の対応を読めなければ ok に false を返す。
func readProtectedRepository(n strictyaml.Node, path string, c *protectedRepositoryConditions) (r protected.Repository, ok bool) {
	fields := strictyaml.ReadFields(n, path, protectedRepositoryKeys, &c.throughID)
	if fields == nil {
		return protected.Repository{}, false
	}
	repositoryPath := path + ".repository"
	repositoryFields := strictyaml.ReadFields(fields["repository"], repositoryPath, repositoryKeys, &c.throughID)
	id := readRepositoryID(repositoryFields["id"], repositoryPath+".id", &c.throughID)
	name := readRepositoryName(repositoryFields["name"], repositoryPath+".name", &c.name)
	allowedCallers := ReadAllowedCallers(fields["policy"], path+".policy", &c.policy)
	return protected.NewRepository(id, name, allowedCallers), true
}

// readRepositoryID は、ID を引用符で囲んだ 10 進表記として読む。理由は YAML Formats の「Protected Repositories」に記述する。読めなければゼロ値を返す。
func readRepositoryID(n strictyaml.Node, path string, c *strictyaml.Conditions) githubid.RepositoryID {
	s, ok := strictyaml.ReadQuoted(n, path, c)
	if !ok {
		return githubid.RepositoryID{}
	}
	id, err := githubid.ParseRepositoryID(s)
	if err != nil {
		c.Add("%s %v", path, err)
		return githubid.RepositoryID{}
	}
	return id
}

// readRepositoryName は、オーナー名を含まないリポジトリ名を読む。読めなければ空を返す。
func readRepositoryName(n strictyaml.Node, path string, c *strictyaml.Conditions) string {
	s, ok := strictyaml.ReadString(n, path, c)
	if !ok {
		return ""
	}
	if err := repository.ValidateRepositoryName(s); err != nil {
		c.Add("%s %v", path, err)
		return ""
	}
	return s
}
