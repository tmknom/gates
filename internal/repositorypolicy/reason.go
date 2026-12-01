package repositorypolicy

import "errors"

// リポジトリポリシーの条件の拒否の理由である。どれを返すかの区別は Lambda Design の「Audit Record」に記述する。
// 文言は固定で、Claim の条件の名前と値、どの許可 Caller に当たったかも示さない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	// errUninitialized は、構築関数を経ていないゼロ値の取得の結果で判定したことを表す
	errUninitialized          = errors.New("repository policy fetch result is not initialized")
	errNotFound               = errors.New("repository policy is not found")
	errNotFile                = errors.New("repository policy is not a file")
	errTooLarge               = errors.New("repository policy is too large")
	errInvalid                = errors.New("repository policy is invalid")
	errNoAllowedCallers       = errors.New("repository policy lists no allowed callers")
	errExceedsPermissionLimit = errors.New("repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits")
	errOtherConditionsUnmet   = errors.New("repository policy has an allowed caller matching the repository id and full name, but none matching all claim conditions")
	errRepositoryIDOnly       = errors.New("repository policy has an allowed caller matching the repository id but not the repository full name")
	errRepositoryOnly         = errors.New("repository policy has an allowed caller matching the repository full name but not the repository id")
	errNeitherMatches         = errors.New("repository policy has no allowed caller matching the repository id or the repository full name")
)
