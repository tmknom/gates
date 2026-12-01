package repositorypolicy

import (
	"github.com/tmknom/gates/internal/allowedcaller"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/stringclaims"
)

// Authorize は、対象 1 件について、取得の結果が要求を許すか（RULE-016）を判定し、許さなければ理由を返す。
// 文書はここで読み取る。取得した文書を読むのは、取得する GitHub Client ではなく Authorization の側であるため（Lambda Design の「Logical Components」）。
func (r FetchResult) Authorize(claims stringclaims.StringClaims, permissions permission.Permissions) error {
	switch r.kind {
	case fetchedDocument:
		set, err := parse(r.document)
		if err != nil {
			return err
		}
		return authorize(set, claims, permissions)
	case notFound:
		return errNotFound
	case notFile:
		return errNotFile
	case tooLarge:
		return errTooLarge
	default:
		return errUninitialized
	}
}

// authorize は、許可 Caller の判定結果を拒否の理由に写す。許可 Caller の位置は、リポジトリポリシーの拒否では示さないため捨てる。
func authorize(set allowedcaller.Set, claims stringclaims.StringClaims, permissions permission.Permissions) error {
	verdict, _ := set.Authorize(claims, permissions)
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
		return errRepositoryIDOnly
	case allowedcaller.VerdictRepositoryOnly:
		return errRepositoryOnly
	case allowedcaller.VerdictNeitherMatches:
	}
	return errNeitherMatches
}
