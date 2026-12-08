package tokenissuer

import (
	"errors"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/nonzero"
)

// stageFailure は、GitHub Client と照合の段階が返した失敗の値を取り出し、段階の名前や失効の失敗の理由を足せるようにする。
// 包まずに足す理由と、失敗の値でない error で止める理由は、Lambda Design の「Failure Handling」に記述する。
func stageFailure(err error) failure.Failure {
	f, _ := errors.AsType[failure.Failure](err)
	nonzero.Require(f)
	return f
}
