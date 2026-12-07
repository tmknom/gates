package authn

import (
	"errors"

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

	verified, err := caller.NewCaller(ownerID, repositoryID, runID, runAttempt, c.triggerAttributes())
	if err != nil {
		return caller.Caller{}, authenticationFailure(invalidCallerCondition(err))
	}
	return verified, nil
}

// invalidCallerCondition は、caller.NewCaller が返した Caller の不変条件の違反を、拒否の理由の条件に写す。
// 条件の文言は、caller.NewCaller の誤りの文言を写している。
func invalidCallerCondition(err error) failure.Condition {
	switch {
	case errors.Is(err, caller.ErrInvalidOwnerID):
		return failure.NewCondition("invalid caller: owner id must be a positive integer")
	case errors.Is(err, caller.ErrInvalidRepositoryID):
		return failure.NewCondition("invalid caller: repository id must be a positive integer")
	case errors.Is(err, caller.ErrInvalidRunID):
		return failure.NewCondition("invalid caller: run_id must be a positive integer")
	}
	// caller.NewCaller が区別する ID のほかの一つは、試行番号だけである
	return failure.NewCondition("invalid caller: run_attempt must be a positive integer")
}
