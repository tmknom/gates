package request

import (
	"encoding/json/v2"
	"errors"
	"strings"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

const (
	maxPayloadBytes = 16 * 1024
	maxRepositories = 500
)

// 入力不正の拒否の理由の条件である。
// 文言には不正なフィールドの名前と形だけを書き、Payload の断片を含めない。理由は Request and Response の「Validation」に記述する。
// 文言に書く上限の数と、permission と repository の条件の文言は、定数から作れない（NewCondition は定数の文字列だけを受け取る）ため、食い違いをテストで確かめる。
var (
	conditionPayloadTooLarge = failure.NewCondition("payload is too large: must be at most 16384 bytes")
	conditionMalformed       = failure.NewCondition("malformed payload")
	conditionNotObject       = failure.NewCondition("malformed payload: payload must be a JSON object")
	conditionUnknownField    = failure.NewCondition("payload has an unknown field")

	conditionInvalidVersion      = failure.NewCondition("version must be the integer 1")
	conditionInvalidIDTokenField = failure.NewCondition("id_token must be a non-empty string")
	conditionInvalidRepositories = failure.NewCondition("invalid repositories")
	conditionInvalidPermissions  = failure.NewCondition("invalid permissions")
	conditionUndecodable         = failure.NewCondition("cannot be decoded as the expected type")

	conditionRepositoriesCount = failure.NewCondition("must have 1 to 500 items")
	conditionRepositoryAt      = failure.NewCondition("repositories[%d]")
	conditionDuplicate         = failure.NewCondition("repositories[%d] duplicates repositories[%d]")

	conditionFullNameForm            = failure.NewCondition("invalid full name: must be in the form owner/repo")
	conditionEmptyOwnerName          = failure.NewCondition("invalid full name: invalid owner name: must not be empty")
	conditionOwnerNameCharacter      = failure.NewCondition("invalid full name: invalid owner name: must consist of ASCII letters, digits, or '-'")
	conditionRepositoryNameCharacter = failure.NewCondition("invalid full name: repository name must consist of ASCII letters, digits, '-', '_', or '.'")
	conditionRepositoryNameLength    = failure.NewCondition("invalid full name: repository name must be 1 to 100 characters")

	conditionEmptyPermissions         = failure.NewCondition("malformed permissions: must not be empty")
	conditionMalformedPermissionName  = failure.NewCondition("malformed permissions: permission name must be 1 to 64 lowercase ASCII letters or '_'")
	conditionMalformedPermissionLevel = failure.NewCondition("malformed permissions: permission level must be 1 to 64 lowercase ASCII letters or '_'")
)

// payload は、Invoke Payload を復号する入れ物である。
// encoding/json/v2 は null をゼロ値として復号するため、欠落と null を区別できない。
// どのフィールドもゼロ値が正当な値と重ならず、欠落も null も入力不正であるため、区別せずにゼロ値で判定する。
type payload struct {
	Version      int               `json:"version"`
	IDToken      string            `json:"id_token"`
	Repositories rawFullNames      `json:"repositories"`
	Permissions  map[string]string `json:"permissions"`
}

// 解析は復号の時点で行わない。行うと、完全名の形式の誤りが decode の文言に一本化されて満たさなかった条件を失い、ほかのフィールドの検証より先に判定される。
type rawFullNames []string

// fieldConditions は、値を期待する型に復号できないときの拒否の理由の条件を、Payload のフィールド名で引く。
var fieldConditions = map[string]failure.Condition{
	"version":      conditionInvalidVersion,
	"id_token":     conditionInvalidIDTokenField,
	"repositories": conditionInvalidRepositories,
	"permissions":  conditionInvalidPermissions,
}

// Validate は、Payload を形式検証し、未検証の GATES 用 OIDC JWT と発行要求に分けて返す。
// 値を読み取れない形だけを入力不正にし、Permissions が許可条件に合うかは判定しない。
// 返す error はどれも入力不正の failure.Failure で、拒否の理由がどの規則で拒否したかを示す。
func Validate(b []byte) (UnverifiedOIDCJWT, TokenRequest, error) {
	if len(b) > maxPayloadBytes {
		return UnverifiedOIDCJWT{}, TokenRequest{}, invalid(conditionPayloadTooLarge)
	}
	p, err := decode(b)
	if err != nil {
		return UnverifiedOIDCJWT{}, TokenRequest{}, err
	}

	if p.Version != 1 {
		return UnverifiedOIDCJWT{}, TokenRequest{}, invalid(conditionInvalidVersion)
	}
	if p.IDToken == "" {
		return UnverifiedOIDCJWT{}, TokenRequest{}, invalid(conditionInvalidIDTokenField)
	}
	repositories, err := p.Repositories.parse()
	if err != nil {
		return UnverifiedOIDCJWT{}, TokenRequest{}, err
	}
	permissions, err := permission.NewPermissions(p.Permissions)
	if err != nil {
		reason := failure.NewReason(permissionsCondition(err)).Prefixed(conditionInvalidPermissions)
		return UnverifiedOIDCJWT{}, TokenRequest{}, failure.InvalidRequest(reason)
	}

	req := TokenRequest{
		repositories: repositories,
		permissions:  permissions,
	}
	// p のフィールドを指すと、トークンが復号した Payload 全体を保持し続けるため、値を写してから指す
	oidcJWT := p.IDToken
	return UnverifiedOIDCJWT{value: &oidcJWT}, req, nil
}

// parse は、件数、完全名の形式、大文字小文字を区別しない重複を検証する。
// 重複は FullName.Equal の総当たりで判定し、比較規則の写しを持たない。件数を先に maxRepositories 以下に限るため、総当たりの回数にも上限がある。
// 不正な要素は最初の 1 件で返す。どの要素で拒否しても入力不正という結果は変わらず、失敗応答も要素を示さないため。
func (names rawFullNames) parse() ([]repository.FullName, error) {
	if len(names) == 0 || len(names) > maxRepositories {
		return nil, invalidRepositories(failure.NewReason(conditionRepositoriesCount))
	}
	repositories := make([]repository.FullName, 0, len(names))
	for i, name := range names {
		f, err := repository.ParseFullName(name)
		if err != nil {
			return nil, invalidRepositories(failure.NewReason(fullNameCondition(err)).Prefixed(conditionRepositoryAt, failure.Position(i)))
		}
		for j, prev := range repositories {
			if f.Equal(prev) {
				return nil, invalidRepositories(failure.NewReason(conditionDuplicate, failure.Position(i), failure.Position(j)))
			}
		}
		repositories = append(repositories, f)
	}
	return repositories, nil
}

// decode は、重複したキーと不正な UTF-8 を拒否し、フィールド名の大文字小文字を区別する encoding/json/v2 の既定に、未知のフィールドの拒否を加えて復号する。
// encoding/json/v2 のエラー文言は入力の断片を含むため包まず、種類だけを判定して拒否の理由の条件を選ぶ。
func decode(b []byte) (*payload, error) {
	// トップレベルの null は struct に復号するとゼロ値になり version の不正と区別できないため、ポインタに復号して nil で見分ける
	var p *payload
	err := json.Unmarshal(b, &p, json.RejectUnknownMembers(true))
	if err == nil {
		if p == nil {
			return nil, invalid(conditionNotObject)
		}
		return p, nil
	}

	if errors.Is(err, json.ErrUnknownName) {
		return nil, invalid(conditionUnknownField)
	}
	semantic, ok := errors.AsType[*json.SemanticError](err)
	if !ok {
		return nil, invalid(conditionMalformed)
	}
	// JSON Pointer の先頭のトークンだけを見る。2 番目以降には permissions のキーのような利用者の入力が現れるため
	name, _, _ := strings.Cut(strings.TrimPrefix(string(semantic.JSONPointer), "/"), "/")
	if field, ok := fieldConditions[name]; ok {
		// 型の不一致だけでなく、int に収まらない数値もここに来る
		return nil, failure.InvalidRequest(failure.NewReason(conditionUndecodable).Prefixed(field))
	}
	return nil, invalid(conditionNotObject)
}

// fullNameCondition は、repository.ParseFullName が満たさなかったと返した条件を、拒否の理由の条件に写す。
func fullNameCondition(err error) failure.Condition {
	switch {
	case errors.Is(err, repository.ErrEmptyOwnerName):
		return conditionEmptyOwnerName
	case errors.Is(err, repository.ErrOwnerNameCharacter):
		return conditionOwnerNameCharacter
	case errors.Is(err, repository.ErrRepositoryNameCharacter):
		return conditionRepositoryNameCharacter
	case errors.Is(err, repository.ErrRepositoryNameLength):
		return conditionRepositoryNameLength
	}
	// オーナー名とリポジトリ名の条件を満たさない誤りのほかに ParseFullName が返すのは、`/` で分けられない形だけである
	return conditionFullNameForm
}

// permissionsCondition は、permission.NewPermissions が満たさなかったと返した条件を、拒否の理由の条件に写す。
func permissionsCondition(err error) failure.Condition {
	switch {
	case errors.Is(err, permission.ErrMalformedPermissionName):
		return conditionMalformedPermissionName
	case errors.Is(err, permission.ErrMalformedPermissionLevel):
		return conditionMalformedPermissionLevel
	}
	// 権限名と水準の文字種の誤りのほかに NewPermissions が返すのは、Permission Entry がないことだけである
	return conditionEmptyPermissions
}

func invalid(c failure.Condition) failure.Failure {
	return failure.InvalidRequest(failure.NewReason(c))
}

func invalidRepositories(reason failure.Reason) failure.Failure {
	return failure.InvalidRequest(reason.Prefixed(conditionInvalidRepositories))
}
