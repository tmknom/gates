package authz

import (
	"slices"

	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// TokenGrant は、認可が成立した結果として、発行 API の呼び出しの内容を定める発行許可である。
// フィールドを非公開にし、ゼロ値以外は Grant と GrantWithRepositoryPolicies でしか作れないようにする。
type TokenGrant struct {
	installationID githubid.InstallationID
	repositories   []repository.FullName
	permissions    permission.Permissions
	// readRepositoryIDs は、対象の順に並べた、各対象のリポジトリポリシーを読んだリポジトリの Repository ID である。
	// 持たない発行許可では nil で、持つ発行許可は対象と同じ件数の nil でない列を持つ。対象は 1 件以上あるため、空の列で持つことはない
	readRepositoryIDs []githubid.RepositoryID
}

// IsZero は、Grant と GrantWithRepositoryPolicies を経ていないゼロ値かを返す。
// どちらも NewInstallation を経た Installation からだけ作るため、Installation ID がゼロ値の値はゼロ値に限る。
func (g TokenGrant) IsZero() bool {
	return g.installationID.IsZero()
}

// InstallationID は、発行に使う Installation の ID を返す。
func (g TokenGrant) InstallationID() githubid.InstallationID {
	return g.installationID
}

// Repositories は、発行の対象の完全名を要求の順序と表記のまま返す。
// 呼び出し元が並べ替えや書き換えをしても、確定した発行許可が変わらないように写す。
func (g TokenGrant) Repositories() []repository.FullName {
	return slices.Clone(g.repositories)
}

// Permissions は、発行する権限を返す。
func (g TokenGrant) Permissions() permission.Permissions {
	return g.permissions
}

// ReadRepositoryIDs は、リポジトリポリシーを適用するデプロイで確定した発行許可なら、対象の順に、各対象のリポジトリポリシーを読んだリポジトリの Repository ID と true を返す。
// 適用しないデプロイで確定した発行許可は、比べる Repository ID を持たないため false を返す。
// 呼び出し元が書き換えても、確定した発行許可が変わらないように写す。
func (g TokenGrant) ReadRepositoryIDs() ([]githubid.RepositoryID, bool) {
	return slices.Clone(g.readRepositoryIDs), g.readRepositoryIDs != nil
}
