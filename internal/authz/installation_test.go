package authz_test

import (
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
)

func TestInstallation_IDAndInstallationOwnerID(t *testing.T) {
	installation, unmet, ok := authz.NewInstallation(installationID, allowedOwnerID, false)
	if !ok {
		t.Fatalf("NewInstallation returned %v", unmet)
	}
	if got := installation.ID().Int64(); got != installationID {
		t.Errorf("ID() = %d, want %d", got, installationID)
	}
	if got := installation.InstallationOwnerID().Int64(); got != allowedOwnerID {
		t.Errorf("InstallationOwnerID() = %d, want %d", got, allowedOwnerID)
	}
}

// 満たさなかった ID を、監査記録の拒否の理由に書く条件で返すことを確かめる
func TestNewInstallation_Invalid(t *testing.T) {
	tests := []struct {
		name                string
		id                  int64
		installationOwnerID int64
		want                string
	}{
		{name: "zero installation id returns the installation id condition", id: 0, installationOwnerID: allowedOwnerID, want: "invalid installation: installation id must be a positive integer"},
		{name: "zero installation owner id returns the installation owner id condition", id: installationID, installationOwnerID: 0, want: "invalid installation: installation owner id must be a positive integer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			installation, unmet, ok := authz.NewInstallation(tt.id, tt.installationOwnerID, false)
			if ok {
				t.Fatalf("NewInstallation returned ok for %+v", installation)
			}
			if got := failure.NewReason(unmet).String(); got != tt.want {
				t.Errorf("NewInstallation unmet = %q, want %q", got, tt.want)
			}
		})
	}
}
