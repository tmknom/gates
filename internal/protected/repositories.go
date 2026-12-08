// Package protected は、保護対象の一覧（Protected Repositories）と、一覧が担う発行前と発行後の判定である。
// 一覧を作るときに INV-016 のうち Repository ID とリポジトリ名の形式と重複を、発行前の判定は RULE-015 を、発行後の判定は INV-012 のうち実効対象のリポジトリ名と Repository ID の対応を扱う。
// 値は文書の書式によらずに作り、文書からの読み取りは書式を読む側が持つ。
package protected

import (
	"slices"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
)

// Repositories は、保護対象の一覧である。
// フィールドを非公開にし、ゼロ値以外は NewRepositories でしか作れないようにする。
// 保護対象のない一覧も NewRepositories で作る正しい値で、ゼロ値と区別する。ゼロ値を保護対象なしと読むと、初期化の漏れで保護が外れるため。
type Repositories struct {
	created      bool
	repositories []Repository
}

// Repository は、保護対象である。同一性は Repository ID で、リポジトリ名は発行前に保護対象を見分けるために持つ。
type Repository struct {
	id             githubid.RepositoryID
	name           string
	allowedCallers allowedcaller.Set
}

// InvalidRepositories は、保護対象の列から一覧を作れないことを表す。各フィールドは、渡された列の中の位置である。
type InvalidRepositories struct {
	// InvalidValueIndexes は、Repository ID がゼロ値か、リポジトリ名がオーナー名を含まないリポジトリ名の形式でない保護対象の位置である。
	InvalidValueIndexes []int
	// DuplicateIDIndexes は、前の保護対象と Repository ID が同じ保護対象の位置である。
	DuplicateIDIndexes []int
	// DuplicateNameIndexes は、前の保護対象とリポジトリ名が ASCII の大文字小文字の違いを除いて同じ保護対象の位置である。
	DuplicateNameIndexes []int
}

// conditionUninitialized は、NewRepositories を経ていないゼロ値の一覧で、発行前か発行後の判定をしたことを表す。保護対象なしと読まずに拒否する。
var conditionUninitialized = failure.NewCondition("protected repositories are not initialized")

// NewRepository は、Repository ID、オーナー名を含まないリポジトリ名、許可 Caller の集合から保護対象を作る。
// 値を確かめるのは NewRepositories である。読み取る側が、値を読めなかった保護対象も重複の判定に含められるようにするため。
func NewRepository(id githubid.RepositoryID, name string, allowedCallers allowedcaller.Set) Repository {
	return Repository{id: id, name: name, allowedCallers: allowedCallers}
}

// NewRepositories は、保護対象の列から、Repository ID とリポジトリ名が重複しない（INV-016）ことを確かめて一覧を作る。
// Repository ID がゼロ値か、名前がリポジトリ名の形式でない保護対象は、どの要求にも当たらず保護が外れるため受け付けず、その値を重複の判定にも含めない。
// 重複は総当たりで判定する。保護対象の一覧は Lambda の環境変数の大きさの上限に収まるため。
func NewRepositories(repositories []Repository) (Repositories, *InvalidRepositories) {
	var invalid InvalidRepositories
	for k, r := range repositories {
		previous := repositories[:k]
		validID := r.id != (githubid.RepositoryID{})
		validName := repository.ValidateRepositoryName(r.name) == nil
		if !validID || !validName {
			invalid.InvalidValueIndexes = append(invalid.InvalidValueIndexes, k)
		}
		if validID && slices.ContainsFunc(previous, func(p Repository) bool { return p.id == r.id }) {
			invalid.DuplicateIDIndexes = append(invalid.DuplicateIDIndexes, k)
		}
		if validName && slices.ContainsFunc(previous, func(p Repository) bool { return repository.EqualFoldASCII(p.name, r.name) }) {
			invalid.DuplicateNameIndexes = append(invalid.DuplicateNameIndexes, k)
		}
	}
	if invalid.InvalidValueIndexes != nil || invalid.DuplicateIDIndexes != nil || invalid.DuplicateNameIndexes != nil {
		return Repositories{}, &invalid
	}
	return Repositories{created: true, repositories: slices.Clone(repositories)}, nil
}

// IsZero は、NewRepositories で作られていないゼロ値かを返す。
func (r Repositories) IsZero() bool {
	return !r.created
}
