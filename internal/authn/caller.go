package authn

import (
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
)

// callerFromClaims は、検証済みの GATES 用 OIDC JWT の Claim から Caller を確定する。
// Claim を JSON のまま受けるのは、JSON の型の規則と ID の表記の規則を、この関数の 1 経路で判定するため。
func callerFromClaims(rawClaims []byte) (caller.Caller, error) {
	c, err := decodeClaims(rawClaims)
	if err != nil {
		return caller.Caller{}, err
	}

	ownerID, err := parseID(repositoryOwnerIDConditions, c.RepositoryOwnerID)
	if err != nil {
		return caller.Caller{}, err
	}
	repositoryID, err := parseID(repositoryIDConditions, c.RepositoryID)
	if err != nil {
		return caller.Caller{}, err
	}
	runID, err := parseID(runIDConditions, c.RunID)
	if err != nil {
		return caller.Caller{}, err
	}
	runAttempt, err := parseID(runAttemptConditions, c.RunAttempt)
	if err != nil {
		return caller.Caller{}, err
	}

	subjectOwnerID, subjectRepositoryID, err := c.Sub.parse()
	if err != nil {
		return caller.Caller{}, err
	}
	if subjectOwnerID != ownerID {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("sub owner id does not match repository_owner_id"))
	}
	if subjectRepositoryID != repositoryID {
		return caller.Caller{}, authenticationFailure(failure.NewCondition("sub repository id does not match repository_id"))
	}

	verified, unmet, ok := caller.NewCaller(ownerID, repositoryID, runID, runAttempt, c.triggerAttributes())
	if !ok {
		return caller.Caller{}, authenticationFailure(unmet)
	}
	return verified, nil
}
