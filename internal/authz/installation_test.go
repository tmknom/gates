package authz_test

import (
	"errors"
	"testing"

	"github.com/tmknom/gates/internal/authz"
)

func TestInstallation_IDAndInstallationOwnerID(t *testing.T) {
	installation, err := authz.NewInstallation(installationID, allowedOwnerID, false)
	if err != nil {
		t.Fatalf("NewInstallation() error = %v", err)
	}
	if got := installation.ID().Int64(); got != installationID {
		t.Errorf("ID() = %d, want %d", got, installationID)
	}
	if got := installation.InstallationOwnerID().Int64(); got != allowedOwnerID {
		t.Errorf("InstallationOwnerID() = %d, want %d", got, allowedOwnerID)
	}
}

func TestNewInstallation_Invalid(t *testing.T) {
	tests := []struct {
		name                string
		id                  int64
		installationOwnerID int64
		invalidID           error
	}{
		{name: "zero installation id returns ErrInvalidInstallationID", id: 0, installationOwnerID: allowedOwnerID, invalidID: authz.ErrInvalidInstallationID},
		{name: "zero installation owner id returns ErrInvalidInstallationOwnerID", id: installationID, installationOwnerID: 0, invalidID: authz.ErrInvalidInstallationOwnerID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := authz.NewInstallation(tt.id, tt.installationOwnerID, false)
			if !errors.Is(err, authz.ErrInvalidInstallation) || !errors.Is(err, tt.invalidID) {
				t.Errorf("NewInstallation() error = %v, want %v and %v", err, authz.ErrInvalidInstallation, tt.invalidID)
			}
		})
	}
}
