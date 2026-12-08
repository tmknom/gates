package tokenissuer

import (
	"slices"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// 照合の満たさなかった条件である。文言に含めない値は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionTokenUnreadable                = failure.NewCondition("token is unreadable")
	conditionExpiresAtUnreadable            = failure.NewCondition("expires_at is unreadable")
	conditionExpiresAtNotAfterNow           = failure.NewCondition("expires_at is not after now")
	conditionRepositoriesUnreadable         = failure.NewCondition("repositories are unreadable")
	conditionPermissionsUnreadable          = failure.NewCondition("permissions are unreadable")
	conditionRepositorySelectionUnreadable  = failure.NewCondition("repository_selection is unreadable")
	conditionRepositorySelectionNotSelected = failure.NewCondition("repository_selection is not selected")
	conditionRepositoryIDInvalid            = failure.NewCondition("repositories[%d] id is not a positive integer")
	conditionRepositoryIDDuplicate          = failure.NewCondition("repositories[%d] id is a duplicate")
	conditionRepositoryOwnerIDMismatch      = failure.NewCondition("repositories[%d] owner.id does not match allowed owner id")
	conditionEffectiveRepository            = failure.NewCondition("repositories[%d]")
	conditionSingleFilePathsUnreadable      = failure.NewCondition("single_file_paths are unreadable")
	conditionSingleFilePathsNotOnlyPolicy   = failure.NewCondition("single_file_paths are not only the repository policy path")
	conditionReadRepositoryIDMismatch       = failure.NewCondition("repositories[%d] id does not match the repository whose repository policy was read")
)

// 許可を呼び名で指す条件は、条件を定数の文字列だけから作るため、許可ごとに持つ。
var (
	tokenGrantConditions = grantConditions{
		countMismatch:       failure.NewCondition("repositories count does not match token grant"),
		fullNameMismatch:    failure.NewCondition("repositories[%d] full_name does not match token grant"),
		permissionsMismatch: failure.NewCondition("permissions do not equal token grant permissions except implied permissions"),
	}
	policyReadGrantConditions = grantConditions{
		countMismatch:       failure.NewCondition("repositories count does not match policy read grant"),
		fullNameMismatch:    failure.NewCondition("repositories[%d] full_name does not match policy read grant"),
		permissionsMismatch: failure.NewCondition("permissions do not equal policy read grant permissions except implied permissions"),
	}
)

// verify は、発行結果を発行許可、許可オーナー、保護対象の一覧で照合し、INV-012 の条件をすべて満たすときだけ返却可能な発行結果を返す。
// 満たさなければ、満たさなかった条件に発行応答の GitHub の request ID を添えた拒否の理由を、denied を true にして返す。
// トークンの長さと形式は、GitHub が定めておらず変わり得るため確かめない。
// 発行許可と許可オーナーのゼロ値は、対象のない発行結果や Owner ID 0 の実効対象と一致し得るが、
// それぞれ照合より先に GitHub Client の Issue と NewTokenIssuer が panic で止めるため、ここでは確かめない。
func verify(result github.IssuanceResult, grant authz.TokenGrant, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories, now time.Time) (returnable ReturnableIssuanceResult, reason failure.Reason, denied bool) {
	// 空のトークンは GitHub Client が読み取らないため、トークンが空でないことはこの判定に含まれる
	token, ok := result.Token()
	if !ok {
		return ReturnableIssuanceResult{}, failure.NewReason(conditionTokenUnreadable).WithGitHubRequestID(result.GitHubRequestID()), true
	}
	terms := grantTerms{repositories: grant.Repositories(), permissions: grant.Permissions(), unmet: tokenGrantConditions}
	verified, reason, denied := verifyTerms(result, terms, allowedOwner, protectedRepositories, now)
	if denied {
		return ReturnableIssuanceResult{}, reason.WithGitHubRequestID(result.GitHubRequestID()), true
	}
	if readIDs, ok := grant.ReadRepositoryIDs(); ok {
		if reason, denied := verifyReadRepositoryIDs(verified, readIDs); denied {
			return ReturnableIssuanceResult{}, reason.WithGitHubRequestID(result.GitHubRequestID()), true
		}
	}
	return ReturnableIssuanceResult{token: token, expiresAt: verified.expiresAt, permissions: verified.permissions, repositories: verified.repositories}, failure.Reason{}, false
}

// verifyPolicyReadToken は、発行結果をポリシー読み取り許可、許可オーナー、保護対象の一覧で照合し、INV-019 の条件をすべて満たすときだけ照合済みのポリシー読み取りトークンを返す。
// 利用者に返すトークンの照合と同じ条件を同じコードで確かめ、読めるファイルのパスの条件を加える。拒否の理由の形は verify と同じである。
// ポリシー読み取り許可のゼロ値は、照合より先に GitHub Client の IssuePolicyReadToken が panic で止める。
func verifyPolicyReadToken(result github.IssuanceResult, grant authz.PolicyReadGrant, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories, now time.Time) (verified verifiedPolicyReadToken, reason failure.Reason, denied bool) {
	token, ok := result.PolicyReadToken()
	if !ok {
		return verifiedPolicyReadToken{}, failure.NewReason(conditionTokenUnreadable).WithGitHubRequestID(result.GitHubRequestID()), true
	}
	granted := grant.Repositories()
	terms := grantTerms{repositories: granted, permissions: grant.Permissions(), unmet: policyReadGrantConditions}
	checked, reason, denied := verifyTerms(result, terms, allowedOwner, protectedRepositories, now)
	if denied {
		return verifiedPolicyReadToken{}, reason.WithGitHubRequestID(result.GitHubRequestID()), true
	}
	paths, ok := result.ReadableFilePaths()
	if !ok {
		return verifiedPolicyReadToken{}, failure.NewReason(conditionSingleFilePathsUnreadable).WithGitHubRequestID(result.GitHubRequestID()), true
	}
	// バイト列で比べる理由は Lambda Design の「GitHub Client」に記述する
	if !slices.Equal(paths, []string{repositorypolicy.Path}) {
		return verifiedPolicyReadToken{}, failure.NewReason(conditionSingleFilePathsNotOnlyPolicy).WithGitHubRequestID(result.GitHubRequestID()), true
	}
	targets := make([]policyReadTarget, len(granted))
	for j, fullName := range granted {
		targets[j] = policyReadTarget{fullName: fullName, repositoryID: checked.grantedRepositoryIDs[j]}
	}
	return verifiedPolicyReadToken{token: token, targets: targets}, failure.Reason{}, false
}

// grantTerms は、照合の相手とする許可（発行許可かポリシー読み取り許可）の対象と Permissions である。
type grantTerms struct {
	repositories []repository.FullName
	permissions  permission.Permissions
	unmet        grantConditions
}

// grantConditions は、満たさなかった条件のうち、文言で許可を呼び名で指す条件である。
type grantConditions struct {
	countMismatch       failure.Condition
	fullNameMismatch    failure.Condition
	permissionsMismatch failure.Condition
}

// verifiedTerms は、トークンを除く照合を通った発行結果の項目である。
type verifiedTerms struct {
	expiresAt    time.Time
	permissions  permission.Permissions
	repositories []github.EffectiveRepository
	// grantedRepositoryIDs は、許可の対象の順に、各対象に対応する実効対象の Repository ID を並べたものである
	grantedRepositoryIDs []githubid.RepositoryID
	// grantIndexes は、実効対象の順に、各実効対象に対応する許可の対象の位置を並べたものである
	grantIndexes []int
}

// verifyTerms は、INV-012 と INV-019 に共通する、トークンを除く条件を確かめる。
// 満たさなかった条件だけを返し、GitHub の request ID を添えるのは呼び出し側である。
func verifyTerms(result github.IssuanceResult, terms grantTerms, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories, now time.Time) (verifiedTerms, failure.Reason, bool) {
	expiresAt, ok := result.ExpiresAt()
	if !ok {
		return verifiedTerms{}, failure.NewReason(conditionExpiresAtUnreadable), true
	}
	if !expiresAt.After(now) {
		return verifiedTerms{}, failure.NewReason(conditionExpiresAtNotAfterNow), true
	}
	repositories, ok := result.EffectiveRepositories()
	if !ok {
		return verifiedTerms{}, failure.NewReason(conditionRepositoriesUnreadable), true
	}
	correspondence, reason, denied := verifyRepositories(repositories, terms, allowedOwner.ID(), protectedRepositories)
	if denied {
		return verifiedTerms{}, reason, true
	}
	permissions, ok := result.EffectivePermissions()
	if !ok {
		return verifiedTerms{}, failure.NewReason(conditionPermissionsUnreadable), true
	}
	if !permissions.EqualsExceptImplied(terms.permissions) {
		return verifiedTerms{}, failure.NewReason(terms.unmet.permissionsMismatch), true
	}
	selection, ok := result.RepositorySelection()
	if !ok {
		return verifiedTerms{}, failure.NewReason(conditionRepositorySelectionUnreadable), true
	}
	if selection != github.RepositorySelectionSelected {
		return verifiedTerms{}, failure.NewReason(conditionRepositorySelectionNotSelected), true
	}
	return verifiedTerms{expiresAt: expiresAt, permissions: permissions, repositories: repositories, grantedRepositoryIDs: correspondence.grantedRepositoryIDs, grantIndexes: correspondence.grantIndexes}, failure.Reason{}, false
}

// repositoryCorrespondence は、実効対象と許可の対象の一対一の対応を、許可の対象の順と実効対象の順の両方から引ける形で持つ。
type repositoryCorrespondence struct {
	grantedRepositoryIDs []githubid.RepositoryID
	grantIndexes         []int
}

// verifyRepositories は、実効対象と許可の対象が完全名で一対一に対応し、各実効対象が許可オーナーの有効なリポジトリで、保護対象と名前と ID が食い違わないかを確かめ、
// その対応を返す。
// 件数が一致し、どの実効対象も未対応の対象のちょうど一つに対応すれば、余分・欠落・重複はない。
// 発行結果は照合の前の値で ID を int64 のまま持つため、Repository ID はここで ID の形式を確かめる。
// 所有オーナーの Owner ID は、ゼロ値でない許可オーナーの Owner ID と一致すれば ID の形式も満たすため、一致だけを比べる。
func verifyRepositories(repositories []github.EffectiveRepository, terms grantTerms, allowedOwnerID githubid.OwnerID, protectedRepositories protected.Repositories) (repositoryCorrespondence, failure.Reason, bool) {
	granted := terms.repositories
	// 件数を先に比べ、名前の総当たりを許可の対象の件数の上限の二乗に収める
	if len(repositories) != len(granted) {
		return repositoryCorrespondence{}, failure.NewReason(terms.unmet.countMismatch), true
	}
	grantedIDs := make([]githubid.RepositoryID, len(granted))
	grantIndexes := make([]int, len(repositories))
	matched := make([]bool, len(granted))
	seenIDs := make(map[githubid.RepositoryID]bool, len(repositories))
	for i, effective := range repositories {
		position := failure.Position(i)
		id, err := githubid.NewRepositoryID(effective.RepositoryID())
		if err != nil {
			return repositoryCorrespondence{}, failure.NewReason(conditionRepositoryIDInvalid, position), true
		}
		if seenIDs[id] {
			return repositoryCorrespondence{}, failure.NewReason(conditionRepositoryIDDuplicate, position), true
		}
		seenIDs[id] = true
		if effective.OwnerID() != allowedOwnerID.Int64() {
			return repositoryCorrespondence{}, failure.NewReason(conditionRepositoryOwnerIDMismatch, position), true
		}
		j := unmatchedGrantIndex(granted, matched, effective.FullName())
		if j < 0 {
			return repositoryCorrespondence{}, failure.NewReason(terms.unmet.fullNameMismatch, position), true
		}
		matched[j] = true
		grantedIDs[j] = id
		grantIndexes[i] = j
		if reason, denied := protectedRepositories.Verify(id, effective.FullName()); denied {
			return repositoryCorrespondence{}, reason.Prefixed(conditionEffectiveRepository, position), true
		}
	}
	return repositoryCorrespondence{grantedRepositoryIDs: grantedIDs, grantIndexes: grantIndexes}, failure.Reason{}, false
}

// verifyReadRepositoryIDs は、各実効対象の Repository ID が、完全名で対応する発行許可の対象の、リポジトリポリシーを読んだリポジトリの Repository ID と一致するかを確かめる（INV-012）。
// readIDs は発行許可の対象の順に並び、件数は発行許可の対象と同じであるため、verifyTerms が求めた対応で引ける。
func verifyReadRepositoryIDs(verified verifiedTerms, readIDs []githubid.RepositoryID) (reason failure.Reason, denied bool) {
	for i, j := range verified.grantIndexes {
		if verified.grantedRepositoryIDs[j] != readIDs[j] {
			return failure.NewReason(conditionReadRepositoryIDMismatch, failure.Position(i)), true
		}
	}
	return failure.Reason{}, false
}

// unmatchedGrantIndex は、まだ実効対象と対応していない許可の対象のうち、完全名が一致するものの位置を返す。なければ -1 を返す。
// FullName は map のキーに使えないため、比較規則を repository.FullName.Equal に閉じたまま総当たりで探す。
func unmatchedGrantIndex(granted []repository.FullName, matched []bool, fullName repository.FullName) int {
	for j, name := range granted {
		if !matched[j] && name.Equal(fullName) {
			return j
		}
	}
	return -1
}
