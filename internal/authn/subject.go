package authn

import (
	"strings"
	"unicode"

	"github.com/tmknom/gates/internal/failure"
)

// 解析は復号の時点で行わない。行うと、形式の誤りが decodeClaims の文言に一本化され、ID の Claim より先に判定される。
type subject string

// subjectPartConditions は、sub のオーナー部かリポジトリ部の、名前と ID の組の条件である。
// 拒否の理由の条件は定数の文字列だけから作るため、部分の名前を書式で埋めずに、部分ごとに条件を持つ。
type subjectPartConditions struct {
	oneAtSign failure.Condition
	name      failure.Condition
	id        idConditions
}

// maxSubjectLength の値の理由は GOJ-SUB-LENGTH に記述する。
const maxSubjectLength = 255

var (
	subjectOwnerPart = subjectPartConditions{
		oneAtSign: failure.NewCondition("sub owner must have exactly one at sign"),
		name:      failure.NewCondition("sub owner must have a name"),
		id:        subjectOwnerIDConditions,
	}
	subjectRepositoryPart = subjectPartConditions{
		oneAtSign: failure.NewCondition("sub repository must have exactly one at sign"),
		name:      failure.NewCondition("sub repository must have a name"),
		id:        subjectRepositoryIDConditions,
	}
)

// 名前を照合せず、リポジトリ部の後を解釈しない理由は GOJ-SUB-FORMAT に記述する。
func (s subject) parse() (ownerID, repositoryID int64, err error) {
	// ASCII に限ったあとはバイト数が文字数に等しいため、len で文字数の上限を判定できる
	if strings.ContainsFunc(string(s), func(r rune) bool { return r > unicode.MaxASCII }) {
		return 0, 0, authenticationFailure(failure.NewCondition("sub must consist of ASCII characters"))
	}
	if len(s) > maxSubjectLength {
		return 0, 0, authenticationFailure(failure.NewCondition("sub exceeds the maximum length"))
	}
	rest, ok := strings.CutPrefix(string(s), "repo:")
	if !ok {
		return 0, 0, authenticationFailure(failure.NewCondition("sub must start with the repo prefix"))
	}
	ownerPart, rest, ok := strings.Cut(rest, "/")
	if !ok {
		return 0, 0, authenticationFailure(failure.NewCondition("sub must separate owner and repository with a slash"))
	}
	repositoryPart, _, ok := strings.Cut(rest, ":")
	if !ok {
		return 0, 0, authenticationFailure(failure.NewCondition("sub must have a colon after the repository"))
	}

	ownerID, err = parseNamedID(subjectOwnerPart, ownerPart)
	if err != nil {
		return 0, 0, err
	}
	repositoryID, err = parseNamedID(subjectRepositoryPart, repositoryPart)
	if err != nil {
		return 0, 0, err
	}
	return ownerID, repositoryID, nil
}

func parseNamedID(conditions subjectPartConditions, part string) (int64, error) {
	if strings.Count(part, "@") != 1 {
		return 0, authenticationFailure(conditions.oneAtSign)
	}
	name, rawID, _ := strings.Cut(part, "@")
	if name == "" {
		return 0, authenticationFailure(conditions.name)
	}
	id, err := parseID(conditions.id, rawID)
	if err != nil {
		return 0, err
	}
	return id, nil
}
