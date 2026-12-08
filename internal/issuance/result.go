// Package issuance は、発行のモデルのうち、発行結果、資格情報、発行結果の照合（INV-012、INV-019）を持つ。
// GitHub の応答の表現を知らず、通信しない。発行応答から発行結果への翻訳は GitHub Client が行う。
package issuance

import (
	"slices"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// Result は、発行応答から項目ごとに独立に読み取った発行結果である。照合の前の値で、不変条件を持たない。
// 各アクセサの第 2 戻り値は、その項目を応答から読み取れたかを表す。
// 読み取れなかった項目を照合がどう扱うかは、Domain Model の「Issuance Result」に記述する。
type Result struct {
	items Items
}

// Items は、発行結果を作る項目の組である。省いた項目は読み取れなかったものになる。
type Items struct {
	// GitHubRequestID は Domain Model の発行結果の項目ではない。照合失敗の調査に使うため、本文を読めたかによらず添える
	GitHubRequestID       failure.GitHubRequestID
	Token                 Item[InstallationAccessToken]
	ExpiresAt             Item[time.Time]
	EffectivePermissions  Item[permission.Permissions]
	RepositorySelection   Item[RepositorySelection]
	EffectiveRepositories Item[[]EffectiveRepository]
	// PolicyReadToken と ReadableFilePaths は、ポリシー読み取りトークンの発行応答からだけ読み取る
	PolicyReadToken   Item[PolicyReadToken]
	ReadableFilePaths Item[[]string]
}

// Item は、発行結果の項目の値と、その項目を読み取れたかの組である。ゼロ値は読み取れなかった項目である。
// 値と読み取れたかを別々のフィールドに持つと、片方だけを代入し忘れても気付けないため、一組で作る。
type Item[T any] struct {
	value T
	read  bool
}

// RepositorySelection は、対象が選択したリポジトリに限られるか、全リポジトリかを表す対象の選び方である。
type RepositorySelection string

// RepositorySelectionSelected は、選択したリポジトリに限る対象の選び方である。
const RepositorySelectionSelected RepositorySelection = "selected"

// EffectiveRepository は、発行結果に含まれる各リポジトリである。
// 照合の前の値で、Repository ID と Owner ID の形式は照合が確かめる。
type EffectiveRepository struct {
	repositoryID int64
	ownerID      int64
	fullName     repository.FullName
}

// NewResult は、項目の組から発行結果を作る。
// 呼び出し元が渡した列を後から書き換えても、発行結果が変わらないように写す。
func NewResult(items Items) Result {
	items.EffectiveRepositories.value = slices.Clone(items.EffectiveRepositories.value)
	items.ReadableFilePaths.value = slices.Clone(items.ReadableFilePaths.value)
	return Result{items: items}
}

// NewItem は、項目の値と、その項目を読み取れたかから項目を作る。読み取れなかった項目は値を持たない。
// 第 2 引数を真偽値で受けるのは、読み取りの関数が返す (値, 読み取れたか) をそのまま渡せるようにするためである。
func NewItem[T any](value T, read bool) Item[T] {
	if !read {
		return Item[T]{}
	}
	return Item[T]{value: value, read: true}
}

// NewEffectiveRepository は、Repository ID、所有オーナーの Owner ID、完全名から実効対象を作る。
func NewEffectiveRepository(repositoryID, ownerID int64, fullName repository.FullName) EffectiveRepository {
	return EffectiveRepository{repositoryID: repositoryID, ownerID: ownerID, fullName: fullName}
}

// GitHubRequestID は、発行応答の GitHub の request ID を返す。Lambda の相関 ID（Request ID）とは別の値である。
func (r Result) GitHubRequestID() failure.GitHubRequestID {
	return r.items.GitHubRequestID
}

// Token は、Installation Access Token を返す。
func (r Result) Token() (InstallationAccessToken, bool) {
	return r.items.Token.value, r.items.Token.read
}

// ExpiresAt は、GitHub が定めた有効期限を返す。
func (r Result) ExpiresAt() (time.Time, bool) {
	return r.items.ExpiresAt.value, r.items.ExpiresAt.read
}

// EffectivePermissions は、実効権限を返す。
func (r Result) EffectivePermissions() (permission.Permissions, bool) {
	return r.items.EffectivePermissions.value, r.items.EffectivePermissions.read
}

// RepositorySelection は、対象の選び方を返す。
func (r Result) RepositorySelection() (RepositorySelection, bool) {
	return r.items.RepositorySelection.value, r.items.RepositorySelection.read
}

// EffectiveRepositories は、実効対象を応答の順序のまま返す。
// 呼び出し元が並べ替えや書き換えをしても、発行結果が変わらないように写す。
func (r Result) EffectiveRepositories() ([]EffectiveRepository, bool) {
	return slices.Clone(r.items.EffectiveRepositories.value), r.items.EffectiveRepositories.read
}

// PolicyReadToken は、ポリシー読み取りトークンを返す。
func (r Result) PolicyReadToken() (PolicyReadToken, bool) {
	return r.items.PolicyReadToken.value, r.items.PolicyReadToken.read
}

// ReadableFilePaths は、読めるファイルのパスを応答の順序のまま返す。
// 呼び出し元が書き換えても、発行結果が変わらないように写す。
func (r Result) ReadableFilePaths() ([]string, bool) {
	return slices.Clone(r.items.ReadableFilePaths.value), r.items.ReadableFilePaths.read
}

// RepositoryID は、リポジトリの不変 Repository ID を返す。
func (e EffectiveRepository) RepositoryID() int64 {
	return e.repositoryID
}

// OwnerID は、リポジトリを所有するオーナーの不変 Owner ID を返す。
func (e EffectiveRepository) OwnerID() int64 {
	return e.ownerID
}

// FullName は、GitHub 上の表記の完全名を返す。
func (e EffectiveRepository) FullName() repository.FullName {
	return e.fullName
}
