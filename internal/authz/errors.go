package authz

import "errors"

// この package の判定は、失敗を failure.Failure で返す。ここの sentinel error は、固定設定の構築の誤りを表し、失敗の種別ではない。
// 文言に許可オーナーと保護対象の一覧の値を含めない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	ErrInvalidAllowedOwner = errors.New("invalid allowed owner")
	// ErrInvalidRepositoryPolicyEnforcement は、リポジトリポリシーの適用の設定が true でも false でもないことを表す。
	ErrInvalidRepositoryPolicyEnforcement = errors.New("invalid repository policy enforcement")
)
