package authz

import (
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/stringclaims"
)

// maxRepositoriesUnderEnforcement は、リポジトリポリシーを適用するデプロイでの対象の件数の上限である。値の根拠は Request and Response の「対象の件数の上限」に記述する。
const maxRepositoriesUnderEnforcement = 10

// Authorize は、Security Design の認可条件を番号順に判定し、リポジトリポリシーを適用するデプロイでは続けて対象の件数の上限を判定する。
// 最初に満たさなかった条件で返す。ほかの条件の成否は、監査記録が別の項目として持つ Caller と要求から判定できるため。
// 水準の包含は許可権限に含まれることを条件に持つため発行上限の判定だけで足りるが、許可権限も別の条件として判定する。理由は RULE-010 の根拠に記述する。
// 保護対象の一覧はリポジトリ名だけで保護対象を見分けるため、オーナー名の条件を通った要求だけを渡す。
// claims は、c を確定した JWT の署名検証済みの Claims Set の文字列の Claim の集合で、保護対象の条件の許可 Caller との照合に使う（RULE-017）。
// リポジトリポリシーの条件（RULE-016）は、取得したリポジトリポリシーを要するため判定しない。
// 返す error は認可拒否か、呼び出し側の誤りによる内部障害の failure.Failure である。
func Authorize(c caller.Caller, claims stringclaims.StringClaims, req request.TokenRequest, allowedOwner AllowedOwner, issuablePermissions permission.IssuablePermissions, protectedRepositories protected.Repositories, enforcement RepositoryPolicyEnforcement) error {
	if c.OwnerID() != allowedOwner.ID() {
		return denied(conditionCallerOwnerID)
	}
	for i, fullName := range req.Repositories() {
		if !fullName.OwnerName().Equal(allowedOwner.Name()) {
			return denied(conditionRepositoryOwnerName, failure.Position(i))
		}
	}
	if !req.Permissions().WithinAllowed() {
		return denied(conditionAllowedPermissions)
	}
	if !issuablePermissions.Contains(req.Permissions()) {
		return denied(conditionIssuablePermissions)
	}
	if reason, isDenied := protectedRepositories.Authorize(claims, req.Repositories(), req.Permissions()); isDenied {
		// ゼロ値の一覧での拒否を内部障害にする理由は Lambda Design の「Failure Handling」に記述する
		if protectedRepositories.IsZero() {
			return failure.InternalFailure(reason)
		}
		return failure.AuthorizationDenied(reason)
	}
	switch enforcement {
	case RepositoryPolicyNotEnforced:
		return nil
	case RepositoryPolicyEnforced:
		if len(req.Repositories()) > maxRepositoriesUnderEnforcement {
			return denied(conditionRepositoriesCount)
		}
		return nil
	default:
		return misused(conditionEnforcementUnknown)
	}
}
