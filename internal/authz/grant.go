package authz

import (
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/request"
)

// Grant は、リポジトリポリシーを適用しないデプロイで、発行上限と保護対象の条件を含む認可条件と Installation の有効性（RULE-010、RULE-011）を満たすときだけ TokenGrant を確定する。
// Authorize を通した要求にも認可条件を判定し直す理由と、両方を満たさないときに認可拒否を返す理由は、Lambda Design の「Processing Flow」に記述する。
// 適用するデプロイでは内部障害で拒否する。リポジトリポリシーの条件を判定しない発行許可を確定させないためである（INV-011）。
func Grant(req AuthenticatedTokenRequest, cfg Config, inst Installation) (TokenGrant, error) {
	if err := Authorize(req, cfg); err != nil {
		return TokenGrant{}, err
	}
	if cfg.RepositoryPolicyEnforcement() != RepositoryPolicyNotEnforced {
		return TokenGrant{}, misused(conditionGrantEnforcement)
	}
	if err := inst.verifyUsableBy(cfg.AllowedOwner()); err != nil {
		return TokenGrant{}, err
	}
	return newTokenGrant(inst, req.tokenRequest), nil
}

// GrantWithRepositoryPolicies は、リポジトリポリシーを適用するデプロイで、Grant の条件に加えて各対象のリポジトリポリシーの条件（RULE-016）を満たすときだけ、
// 各対象のリポジトリポリシーを読んだリポジトリの Repository ID を持つ TokenGrant を確定する。
// readings は、要求の対象と同じ順と件数で、同じ完全名の対象の読み取り結果を並べる。違えば、判定していない対象が残るか、どの対象の状態と Repository ID かが分からないため、内部障害で拒否する。
// 要求の対象の順で最初に満たさない対象の位置を返すのは、監査記録がその対象を示すためである（Lambda Design の「Processing Flow」）。
func GrantWithRepositoryPolicies(req AuthenticatedTokenRequest, cfg Config, inst Installation, readings []RepositoryPolicyReading) (TokenGrant, error) {
	if err := Authorize(req, cfg); err != nil {
		return TokenGrant{}, err
	}
	if cfg.RepositoryPolicyEnforcement() != RepositoryPolicyEnforced {
		return TokenGrant{}, misused(conditionPoliciesNotEnforced)
	}
	if err := inst.verifyUsableBy(cfg.AllowedOwner()); err != nil {
		return TokenGrant{}, err
	}
	readRepositoryIDs, err := readRepositoryIDsOf(req.tokenRequest, readings)
	if err != nil {
		return TokenGrant{}, err
	}
	for i, reading := range readings {
		state := reading.state
		if reason, isDenied := state.Authorize(req.claims, req.tokenRequest.Permissions()); isDenied {
			reason = reason.Prefixed(conditionRepositoryAt, failure.Position(i))
			// ゼロ値の状態での拒否を内部障害にする理由は Lambda Design の「Failure Handling」に記述する
			if state.IsZero() {
				return TokenGrant{}, failure.InternalFailure(reason)
			}
			return TokenGrant{}, failure.AuthorizationDenied(reason)
		}
	}
	return newTokenGrantWithReadRepositoryIDs(inst, req.tokenRequest, readRepositoryIDs), nil
}

// readRepositoryIDsOf は、読み取り結果が要求の対象と同じ順と件数で並ぶことを確かめ、対象の順に、リポジトリポリシーを読んだリポジトリの Repository ID を返す。
// Repository ID のない読み取り結果は、照合で実効対象と比べる相手にならないため、内部障害で拒否する。
func readRepositoryIDsOf(req request.TokenRequest, readings []RepositoryPolicyReading) ([]githubid.RepositoryID, error) {
	repositories := req.Repositories()
	if len(readings) != len(repositories) {
		return nil, misused(conditionPolicyReadingsCount)
	}
	ids := make([]githubid.RepositoryID, len(readings))
	for i, reading := range readings {
		if reading.repositoryID.IsZero() {
			return nil, misused(conditionPolicyReadingNotInitialized)
		}
		if !reading.fullName.Equal(repositories[i]) {
			return nil, misused(conditionPolicyReadingsOrder)
		}
		ids[i] = reading.repositoryID
	}
	return ids, nil
}

func newTokenGrant(inst Installation, req request.TokenRequest) TokenGrant {
	return TokenGrant{
		installationID: inst.id,
		repositories:   req.Repositories(),
		permissions:    req.Permissions(),
	}
}

func newTokenGrantWithReadRepositoryIDs(inst Installation, req request.TokenRequest, readRepositoryIDs []githubid.RepositoryID) TokenGrant {
	grant := newTokenGrant(inst, req)
	grant.readRepositoryIDs = readRepositoryIDs
	return grant
}
