package authn

import (
	"strconv"

	"github.com/tmknom/gates/internal/failure"
)

// idConditions は、ID を表す Claim か sub の部分ごとの、ID の表記の条件である。
// 拒否の理由の条件は定数の文字列だけから作るため、ID の名前を書式で埋めずに、ID ごとに条件を持つ。
type idConditions struct {
	leadingZeros failure.Condition
	decimal      failure.Condition
}

var (
	repositoryOwnerIDConditions = idConditions{
		leadingZeros: failure.NewCondition("repository_owner_id must not have leading zeros"),
		decimal:      failure.NewCondition("repository_owner_id must be an unsigned decimal integer that fits in int64"),
	}
	repositoryIDConditions = idConditions{
		leadingZeros: failure.NewCondition("repository_id must not have leading zeros"),
		decimal:      failure.NewCondition("repository_id must be an unsigned decimal integer that fits in int64"),
	}
	runIDConditions = idConditions{
		leadingZeros: failure.NewCondition("run_id must not have leading zeros"),
		decimal:      failure.NewCondition("run_id must be an unsigned decimal integer that fits in int64"),
	}
	runAttemptConditions = idConditions{
		leadingZeros: failure.NewCondition("run_attempt must not have leading zeros"),
		decimal:      failure.NewCondition("run_attempt must be an unsigned decimal integer that fits in int64"),
	}
	subjectOwnerIDConditions = idConditions{
		leadingZeros: failure.NewCondition("sub owner id must not have leading zeros"),
		decimal:      failure.NewCondition("sub owner id must be an unsigned decimal integer that fits in int64"),
	}
	subjectRepositoryIDConditions = idConditions{
		leadingZeros: failure.NewCondition("sub repository id must not have leading zeros"),
		decimal:      failure.NewCondition("sub repository id must be an unsigned decimal integer that fits in int64"),
	}
)

// GOJ-ID-FORMAT が定める 0 の拒否は、Caller の不変条件（INV-009）と重なるため caller.NewCaller に判定させる。
// strconv.ParseUint を 63 ビットで使うのは、strconv.ParseInt と違って符号を受理せず、値が int64 に収まるため。
// strconv のエラー文言は入力の値を含むため包まない。
func parseID(conditions idConditions, s string) (int64, error) {
	if len(s) > 1 && s[0] == '0' {
		return 0, authenticationFailure(conditions.leadingZeros)
	}
	id, err := strconv.ParseUint(s, 10, 63)
	if err != nil {
		return 0, authenticationFailure(conditions.decimal)
	}
	return int64(id), nil
}
