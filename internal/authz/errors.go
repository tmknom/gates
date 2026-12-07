package authz

import "errors"

// ErrAuthorizationDenied と ErrInstallationUnavailable は、失敗の種別を sentinel error で表す部品のための種別である。この package の判定は、失敗を failure.Failure で返す。
// 文言に Caller、要求、許可オーナー、保護対象の一覧、Installation の値を含めない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	ErrAuthorizationDenied     = errors.New("authorization denied")
	ErrInstallationUnavailable = errors.New("installation unavailable")
	ErrInvalidAllowedOwner     = errors.New("invalid allowed owner")
	ErrInvalidInstallation     = errors.New("invalid installation")
	// ErrInvalidRepositoryPolicyEnforcement は、リポジトリポリシーの適用の設定が true でも false でもないことを表す。
	ErrInvalidRepositoryPolicyEnforcement = errors.New("invalid repository policy enforcement")
)
