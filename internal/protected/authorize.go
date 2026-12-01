package protected

import (
	"errors"
	"fmt"

	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/stringclaims"
)

// 発行前の判定の拒否の理由である。どれを返すかの区別は Lambda Design の「Audit Record」に記述する。
// 文言は Claim の条件の名前と値を示さない。理由は Lambda Design の「応答とエラー文言に出す情報」に記述する。
var (
	errNoAllowedCallers       = errors.New("no allowed callers are listed")
	errExceedsPermissionLimit = errors.New("allowed callers match all claim conditions, but permissions are not within the union of their permission limits")
	errOtherConditionsUnmet   = errors.New("an allowed caller matches the repository id and full name, but none matches all claim conditions")
	errRepositoryIDOnly       = errors.New("matches the repository id but not the repository full name")
	errRepositoryOnly         = errors.New("matches the repository full name but not the repository id")
	errNeitherMatches         = errors.New("no allowed caller matches the repository id or the repository full name")
)

// Authorize は、要求が RULE-015 を満たすかを、署名検証済みの Claims Set の文字列の Claim で判定し、満たさなければ要求の並びで最初に満たさなかった対象の理由を返す。
func (r Repositories) Authorize(claims stringclaims.StringClaims, requested []repository.FullName, permissions permission.Permissions) error {
	if !r.parsed {
		return errUninitialized
	}
	for i, target := range requested {
		for j, p := range r.repositories {
			if !repository.EqualFoldASCII(target.RepositoryName(), p.name) {
				continue
			}
			if err := p.authorize(claims, permissions); err != nil {
				return fmt.Errorf("repositories[%d] matches protected repositories[%d]: %w", i, j, err)
			}
		}
	}
	return nil
}

// authorize は、許可 Caller の判定結果を拒否の理由に写す。許可 Caller の位置を示す判定結果を限る理由は Lambda Design の「Audit Record」に記述する。
func (p protectedRepository) authorize(claims stringclaims.StringClaims, permissions permission.Permissions) error {
	verdict, k := p.allowedCallers.Authorize(claims, permissions)
	switch verdict {
	case allowedcaller.VerdictAllowed:
		return nil
	case allowedcaller.VerdictNoAllowedCallers:
		return errNoAllowedCallers
	case allowedcaller.VerdictExceedsPermissionLimit:
		return errExceedsPermissionLimit
	case allowedcaller.VerdictOtherConditionsUnmet:
		return errOtherConditionsUnmet
	case allowedcaller.VerdictRepositoryIDOnly:
		return fmt.Errorf("policy[%d] %w", k, errRepositoryIDOnly)
	case allowedcaller.VerdictRepositoryOnly:
		return fmt.Errorf("policy[%d] %w", k, errRepositoryOnly)
	case allowedcaller.VerdictNeitherMatches:
	}
	return errNeitherMatches
}
