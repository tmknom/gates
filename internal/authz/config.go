package authz

import (
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
)

// Config は、固定設定のうち認可が使う許可オーナー、発行上限、保護対象の一覧、リポジトリポリシーの適用の組（認可の固定設定）である。
// フィールドを非公開にし、ゼロ値以外は NewConfig でしか作れないようにする。
type Config struct {
	allowedOwner          AllowedOwner
	issuablePermissions   permission.IssuablePermissions
	protectedRepositories protected.Repositories
	enforcement           RepositoryPolicyEnforcement
}

// NewConfig は、認可の固定設定を作る。
// どの値も、固定設定を読んで構築関数を経た値でなければならない。ゼロ値は設定を読む前の値で、認可条件の照合先にならないため止める。
func NewConfig(allowedOwner AllowedOwner, issuablePermissions permission.IssuablePermissions, protectedRepositories protected.Repositories, enforcement RepositoryPolicyEnforcement) Config {
	nonzero.Require(allowedOwner)
	nonzero.Require(issuablePermissions)
	nonzero.Require(protectedRepositories)
	// ゼロ値は、リポジトリポリシーを適用するかを運用者が決めていない値で、どちらの動作にも当てない（INV-018）
	nonzero.Require(enforcement)
	return Config{allowedOwner: allowedOwner, issuablePermissions: issuablePermissions, protectedRepositories: protectedRepositories, enforcement: enforcement}
}

// IsZero は、NewConfig を経ていないゼロ値かを返す。
// NewConfig はゼロ値の許可オーナーを持つ値を作らないため、許可オーナーがゼロ値の値はゼロ値に限る。
func (c Config) IsZero() bool {
	return c.allowedOwner.IsZero()
}

// AllowedOwner は、許可オーナーを返す。
func (c Config) AllowedOwner() AllowedOwner {
	return c.allowedOwner
}

// IssuablePermissions は、発行上限を返す。
func (c Config) IssuablePermissions() permission.IssuablePermissions {
	return c.issuablePermissions
}

// ProtectedRepositories は、保護対象の一覧を返す。
func (c Config) ProtectedRepositories() protected.Repositories {
	return c.protectedRepositories
}

// RepositoryPolicyEnforcement は、リポジトリポリシーの適用を返す。
func (c Config) RepositoryPolicyEnforcement() RepositoryPolicyEnforcement {
	return c.enforcement
}
