package authz

import "errors"

// この package の判定は、失敗を failure.Failure で返す。ここの sentinel error は、固定設定と Installation の構築の誤りを表し、失敗の種別ではない。
// 文言に Caller、要求、許可オーナー、保護対象の一覧、Installation の値を含めない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	ErrInvalidAllowedOwner = errors.New("invalid allowed owner")
	ErrInvalidInstallation = errors.New("invalid installation")
	// ErrInvalidRepositoryPolicyEnforcement は、リポジトリポリシーの適用の設定が true でも false でもないことを表す。
	ErrInvalidRepositoryPolicyEnforcement = errors.New("invalid repository policy enforcement")
)

// 不変条件を満たさなかった ID を区別する。文言は、ErrInvalidInstallation の後に続け、githubid の誤りの文言を後ろに足して読む形にする。
var (
	ErrInvalidInstallationID      = errors.New("installation id")
	ErrInvalidInstallationOwnerID = errors.New("installation owner id")
)
