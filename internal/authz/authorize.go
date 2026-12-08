package authz

import (
	"github.com/tmknom/gates/internal/failure"
)

// maxRepositoriesUnderEnforcement は、リポジトリポリシーを適用するデプロイでの対象の件数の上限である。値の根拠は Request and Response の「対象の件数の上限」に記述する。
const maxRepositoriesUnderEnforcement = 10

// Authorize は、Security Design の認可条件を番号順に判定し、リポジトリポリシーを適用するデプロイでは続けて対象の件数の上限を判定する。
// 最初に満たさなかった条件で返す。ほかの条件の成否は、監査記録が別の項目として持つ Caller と要求から判定できるため。
// 水準の包含は許可権限に含まれることを条件に持つため発行上限の判定だけで足りるが、許可権限も別の条件として判定する。理由は RULE-010 の根拠に記述する。
// 保護対象の一覧はリポジトリ名だけで保護対象を見分けるため、オーナー名の条件を通った要求だけを渡す。
// リポジトリポリシーの条件（RULE-016）は、取得したリポジトリポリシーを要するため判定しない。
// 返す error は認可拒否か、呼び出し側の誤りによる内部障害の failure.Failure である。
func Authorize(req AuthenticatedTokenRequest, cfg Config) error {
	// ゼロ値の入力を認可条件より先に判定する理由は Lambda Design の「Failure Handling」に記述する
	if cfg.IsZero() {
		return misused(conditionConfigNotInitialized)
	}
	if req.isZero() {
		return misused(conditionTokenRequestNotInitialized)
	}
	allowedOwner := cfg.AllowedOwner()
	tokenRequest := req.tokenRequest
	if req.caller.OwnerID() != allowedOwner.ID() {
		return denied(conditionCallerOwnerID)
	}
	for i, fullName := range tokenRequest.Repositories() {
		if !fullName.OwnerName().Equal(allowedOwner.Name()) {
			return denied(conditionRepositoryOwnerName, failure.Position(i))
		}
	}
	if !tokenRequest.Permissions().WithinAllowed() {
		return denied(conditionAllowedPermissions)
	}
	if !cfg.IssuablePermissions().Contains(tokenRequest.Permissions()) {
		return denied(conditionIssuablePermissions)
	}
	if reason, isDenied := cfg.ProtectedRepositories().Authorize(req.claims, tokenRequest.Repositories(), tokenRequest.Permissions()); isDenied {
		return failure.AuthorizationDenied(reason)
	}
	if cfg.RepositoryPolicyEnforcement() == RepositoryPolicyEnforced && len(tokenRequest.Repositories()) > maxRepositoriesUnderEnforcement {
		return denied(conditionRepositoriesCount)
	}
	return nil
}
