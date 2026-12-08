package issuance

import (
	"slices"
	"time"

	"github.com/tmknom/gates/internal/permission"
)

// ReturnableResult は、発行許可との照合を通った、利用者に返せる発行結果（返却可能な発行結果）である。
// フィールドを非公開にし、ゼロ値以外は照合（Verify）でしか作れないようにする。
type ReturnableResult struct {
	token        InstallationAccessToken
	expiresAt    time.Time
	permissions  permission.Permissions
	repositories []EffectiveRepository
}

// Token は、Installation Access Token を返す。
func (r ReturnableResult) Token() InstallationAccessToken {
	return r.token
}

// ExpiresAt は、GitHub が定めた有効期限を返す。
func (r ReturnableResult) ExpiresAt() time.Time {
	return r.expiresAt
}

// EffectivePermissions は、実効権限を返す。
func (r ReturnableResult) EffectivePermissions() permission.Permissions {
	return r.permissions
}

// EffectiveRepositories は、実効対象を発行応答の順序と表記のまま返す。
// 呼び出し元が並べ替えや書き換えをしても、照合を通った値が変わらないように写す。
func (r ReturnableResult) EffectiveRepositories() []EffectiveRepository {
	return slices.Clone(r.repositories)
}
