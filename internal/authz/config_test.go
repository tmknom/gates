package authz_test

import (
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
)

// 構築関数を経ていない値は固定設定を読む前の値で、認可条件の照合先にならないため、どれか一つでもゼロ値なら認可の固定設定を作らないことを確かめる。
//
//trace:checks AC-AUTHZ-013 AC-AUTHZ-017
func TestNewConfig_ZeroValuePanics(t *testing.T) {
	owner := mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName)
	issuablePermissions := mustNewIssuablePermissions(t, issuablePermissionNotations...)
	protectedRepositories := noProtectedRepositories(t)
	tests := []struct {
		name   string
		create func()
	}{
		{name: "zero allowed owner panics", create: func() {
			authz.NewConfig(authz.AllowedOwner{}, issuablePermissions, protectedRepositories, authz.RepositoryPolicyEnforced)
		}},
		{name: "zero issuable permissions panics", create: func() {
			authz.NewConfig(owner, permission.IssuablePermissions{}, protectedRepositories, authz.RepositoryPolicyEnforced)
		}},
		{name: "zero protected repositories panics", create: func() {
			authz.NewConfig(owner, issuablePermissions, protected.Repositories{}, authz.RepositoryPolicyEnforced)
		}},
		{name: "zero repository policy enforcement panics", create: func() {
			authz.NewConfig(owner, issuablePermissions, protectedRepositories, authz.RepositoryPolicyEnforcement{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("NewConfig did not panic")
				}
			}()
			tt.create()
		})
	}
}

func TestConfig_IsZero(t *testing.T) {
	cfg := authz.NewConfig(mustNewAllowedOwner(t, allowedOwnerID, allowedOwnerName), mustNewIssuablePermissions(t, issuablePermissionNotations...), noProtectedRepositories(t), authz.RepositoryPolicyNotEnforced)
	if cfg.IsZero() {
		t.Error("IsZero() = true for the Config created by NewConfig")
	}
	if !(authz.Config{}).IsZero() {
		t.Error("IsZero() = false for the zero Config")
	}
}
