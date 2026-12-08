package authz

import "github.com/tmknom/gates/internal/failure"

// 認可拒否と Installation 利用不可の拒否の理由の条件である。
// 文言に Caller、要求、許可オーナー、保護対象の一覧、Installation の値を含めない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	conditionCallerOwnerID       = failure.NewCondition("caller owner id does not match allowed owner id")
	conditionRepositoryOwnerName = failure.NewCondition("repositories[%d] owner name does not match allowed owner name")
	conditionAllowedPermissions  = failure.NewCondition("permissions are not within allowed permissions")
	conditionIssuablePermissions = failure.NewCondition("permissions are not within issuable permissions")
	conditionRepositoriesCount   = failure.NewCondition("repositories count exceeds the limit under repository policy enforcement")
	conditionRepositoryAt        = failure.NewCondition("repositories[%d]")

	conditionInstallationOwnerID = failure.NewCondition("installation owner id does not match allowed owner id")
	conditionSuspended           = failure.NewCondition("installation is suspended")

	conditionInvalidInstallationID      = failure.NewCondition("invalid installation: installation id must be a positive integer")
	conditionInvalidInstallationOwnerID = failure.NewCondition("invalid installation: installation owner id must be a positive integer")
)

// 呼び出し側の誤りの拒否の理由の条件である。内部障害にする理由は Lambda Design の「Failure Handling」に記述する。
var (
	conditionConfigNotInitialized        = failure.NewCondition("authorization config is not initialized")
	conditionTokenRequestNotInitialized  = failure.NewCondition("authenticated token request is not initialized")
	conditionPolicyReadEnforcement       = failure.NewCondition("policy read grant requires repository policy enforcement")
	conditionGrantEnforcement            = failure.NewCondition("token grant requires repository policies under repository policy enforcement")
	conditionPoliciesNotEnforced         = failure.NewCondition("repository policies are not used without repository policy enforcement")
	conditionPolicyReadingsCount         = failure.NewCondition("repository policy readings count does not match repositories")
	conditionPolicyReadingsOrder         = failure.NewCondition("repository policy readings are not in the order of repositories")
	conditionPolicyReadingNotInitialized = failure.NewCondition("repository policy reading is not initialized")
)

// denied は、条件 c で拒否した認可拒否の失敗を作る。
func denied(c failure.Condition, values ...failure.Value) failure.Failure {
	return failure.AuthorizationDenied(failure.NewReason(c, values...))
}

// misused は、呼び出し側の誤りの条件 c で拒否した内部障害の失敗を作る。
func misused(c failure.Condition) failure.Failure {
	return failure.InternalFailure(failure.NewReason(c))
}
