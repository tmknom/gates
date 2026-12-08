package authz

import (
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
)

// Installation は、GitHub App の Installation のうち、発行許可の確定に要る属性である。
// フィールドを非公開にし、ゼロ値以外は NewInstallation でしか作れないようにする。
type Installation struct {
	id                  githubid.InstallationID
	installationOwnerID githubid.OwnerID
	suspended           bool
}

// NewInstallation は、INV-010 が定める Installation の条件を検証する。
// 応答から欠落した ID を 0 として受け取っても Installation にしないため。
// 作れなければ、満たさなかった条件を ok を false にして返す。
func NewInstallation(id, installationOwnerID int64, suspended bool) (installation Installation, unmet failure.Condition, ok bool) {
	installationID, err := githubid.NewInstallationID(id)
	if err != nil {
		return Installation{}, conditionInvalidInstallationID, false
	}
	ownerID, err := githubid.NewOwnerID(installationOwnerID)
	if err != nil {
		return Installation{}, conditionInvalidInstallationOwnerID, false
	}
	return Installation{id: installationID, installationOwnerID: ownerID, suspended: suspended}, failure.Condition{}, true
}

// ID は、Installation ID を返す。
func (i Installation) ID() githubid.InstallationID {
	return i.id
}

// InstallationOwnerID は、インストール先 Owner ID を返す。
func (i Installation) InstallationOwnerID() githubid.OwnerID {
	return i.installationOwnerID
}

// verifyUsableBy は、Installation が許可オーナーの発行に使える（RULE-011）かを確かめ、使えなければ Installation 利用不可の failure.Failure を返す。
func (i Installation) verifyUsableBy(allowedOwner AllowedOwner) error {
	if i.installationOwnerID != allowedOwner.ID() {
		return failure.InstallationUnavailable(failure.NewReason(conditionInstallationOwnerID))
	}
	if i.suspended {
		return failure.InstallationUnavailable(failure.NewReason(conditionSuspended))
	}
	return nil
}
