package repositorypolicy

import "github.com/tmknom/gates/internal/failure"

// リポジトリポリシーの条件の拒否の理由の条件である。どれを返すかの区別は Lambda Design の「Audit Record」に記述する。
// 文言は固定で、Claim の条件の名前と値、どの許可 Caller に当たったかも示さない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	// conditionUninitialized は、構築関数を経ていないゼロ値の取得の結果で判定したことを表す
	conditionUninitialized          = failure.NewCondition("repository policy fetch result is not initialized")
	conditionNotFound               = failure.NewCondition("repository policy is not found")
	conditionNotFile                = failure.NewCondition("repository policy is not a file")
	conditionTooLarge               = failure.NewCondition("repository policy is too large")
	conditionInvalid                = failure.NewCondition("repository policy is invalid")
	conditionNoAllowedCallers       = failure.NewCondition("repository policy lists no allowed callers")
	conditionExceedsPermissionLimit = failure.NewCondition("repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits")
	conditionOtherConditionsUnmet   = failure.NewCondition("repository policy has an allowed caller matching the repository id and full name, but none matching all claim conditions")
	conditionRepositoryIDOnly       = failure.NewCondition("repository policy has an allowed caller matching the repository id but not the repository full name")
	conditionRepositoryOnly         = failure.NewCondition("repository policy has an allowed caller matching the repository full name but not the repository id")
	conditionNeitherMatches         = failure.NewCondition("repository policy has no allowed caller matching the repository id or the repository full name")
)
