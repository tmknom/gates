package authz

import (
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// RepositoryPolicyReading は、対象 1 件について、対象の完全名、リポジトリポリシーを読んだリポジトリの Repository ID、リポジトリポリシーの状態の組（リポジトリポリシーの読み取り結果）である。
// フィールドを非公開にし、ゼロ値以外は NewRepositoryPolicyReading でしか作れないようにする。
type RepositoryPolicyReading struct {
	// fullName は、ポリシー読み取り許可の表記の完全名である
	fullName     repository.FullName
	repositoryID githubid.RepositoryID
	state        repositorypolicy.State
}

// NewRepositoryPolicyReading は、照合済みのポリシー読み取りトークンで読んだ対象の完全名、その実効対象の Repository ID、取得の結果から決めた状態から、リポジトリポリシーの読み取り結果を作る。
// 呼び出せる package を限る理由は Lambda Design の「Logical Components」に記述する。
func NewRepositoryPolicyReading(fullName repository.FullName, repositoryID githubid.RepositoryID, state repositorypolicy.State) RepositoryPolicyReading {
	return RepositoryPolicyReading{fullName: fullName, repositoryID: repositoryID, state: state}
}
