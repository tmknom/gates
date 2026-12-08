package github

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/repository"
)

// issuanceResponse は、発行応答のうち発行結果に写すフィールドである。
// フィールドごとに独立に読むため、復号前の値で受け取る。
type issuanceResponse struct {
	Token               jsontext.Value `json:"token"`
	ExpiresAt           jsontext.Value `json:"expires_at"`
	Permissions         jsontext.Value `json:"permissions"`
	RepositorySelection jsontext.Value `json:"repository_selection"`
	Repositories        jsontext.Value `json:"repositories"`
	SingleFilePaths     jsontext.Value `json:"single_file_paths"`
}

// decodeIssuanceResult は、Lambda Design の「GitHub Client」の発行応答の読み取りに従い、利用者に返すトークンの発行応答の本文を発行結果にする。
// request ID は、本文を読めたかによらず添える。
func decodeIssuanceResult(body []byte, requestID failure.GitHubRequestID) issuance.Result {
	response, ok := decodeIssuanceResponse(body)
	if !ok {
		return issuance.NewResult(issuance.Items{GitHubRequestID: requestID})
	}
	items := response.sharedItems(requestID)
	items.Token = issuance.NewItem(readToken(response.Token))
	return issuance.NewResult(items)
}

// decodePolicyReadIssuanceResult は、ポリシー読み取りトークンの発行応答の本文を発行結果にする。
// トークン文字列をポリシー読み取りトークンとしてだけ読み、利用者に返すトークンとしては読まない。
func decodePolicyReadIssuanceResult(body []byte, requestID failure.GitHubRequestID) issuance.Result {
	response, ok := decodeIssuanceResponse(body)
	if !ok {
		return issuance.NewResult(issuance.Items{GitHubRequestID: requestID})
	}
	items := response.sharedItems(requestID)
	items.PolicyReadToken = issuance.NewItem(readPolicyReadToken(response.Token))
	items.ReadableFilePaths = issuance.NewItem(readFilePaths(response.SingleFilePaths))
	return issuance.NewResult(items)
}

// decodeIssuanceResponse は、本文を JSON のオブジェクトとして解釈できなければ、どの項目も読み取らないよう false を返す。
func decodeIssuanceResponse(body []byte) (issuanceResponse, bool) {
	var response issuanceResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return issuanceResponse{}, false
	}
	return response, true
}

// sharedItems は、どちらの発行応答でも同じ規則で読む、トークン以外の項目を読み取る。
func (r issuanceResponse) sharedItems(requestID failure.GitHubRequestID) issuance.Items {
	return issuance.Items{
		GitHubRequestID:       requestID,
		ExpiresAt:             issuance.NewItem(readField[time.Time](r.ExpiresAt)),
		EffectivePermissions:  issuance.NewItem(readPermissions(r.Permissions)),
		RepositorySelection:   issuance.NewItem(readField[issuance.RepositorySelection](r.RepositorySelection)),
		EffectiveRepositories: issuance.NewItem(readRepositories(r.Repositories)),
	}
}

// readField は、キーの欠落と null を読み取れなかったものとし、それ以外を T として読む。
// encoding/json/v2 は null を復号の失敗にせず、ゼロ値のまま返すため、先に分ける。
func readField[T any](value jsontext.Value) (T, bool) {
	var field T
	if len(value) == 0 || value.Kind() == 'n' {
		return field, false
	}
	if err := json.Unmarshal(value, &field); err != nil {
		return field, false
	}
	return field, true
}

func readToken(value jsontext.Value) (issuance.InstallationAccessToken, bool) {
	token, ok := readTokenString(value)
	if !ok {
		return issuance.InstallationAccessToken{}, false
	}
	return issuance.NewInstallationAccessToken(token), true
}

func readPolicyReadToken(value jsontext.Value) (issuance.PolicyReadToken, bool) {
	token, ok := readTokenString(value)
	if !ok {
		return nil, false
	}
	return PolicyReadToken{value: &token}, true
}

// readTokenString の規則は Lambda Design の「GitHub Client」に記述する。
func readTokenString(value jsontext.Value) (string, bool) {
	token, ok := readField[string](value)
	if !ok || token == "" {
		return "", false
	}
	return token, true
}

// readPermissions は、実効権限を要求の Permissions と同じ文字種の規則で読む。
func readPermissions(value jsontext.Value) (permission.Permissions, bool) {
	levels, ok := readField[map[string]string](value)
	if !ok {
		return permission.Permissions{}, false
	}
	permissions, err := permission.NewPermissions(levels)
	if err != nil {
		return permission.Permissions{}, false
	}
	return permissions, true
}

// effectiveRepositoryResponse は、発行応答の repositories の要素のうち実効対象に写すフィールドである。
// キーの欠落と null をゼロ値と区別するため、ポインタで受け取る。
type effectiveRepositoryResponse struct {
	ID    *int64 `json:"id"`
	Owner *struct {
		ID *int64 `json:"id"`
	} `json:"owner"`
	FullName *string `json:"full_name"`
}

// readRepositories は、どれかの要素を実効対象として読めなければ、集合全体を読み取れなかったものとする。
func readRepositories(value jsontext.Value) ([]issuance.EffectiveRepository, bool) {
	elements, ok := readField[[]effectiveRepositoryResponse](value)
	if !ok {
		return nil, false
	}
	repositories := make([]issuance.EffectiveRepository, 0, len(elements))
	for _, element := range elements {
		if element.ID == nil || element.Owner == nil || element.Owner.ID == nil || element.FullName == nil {
			return nil, false
		}
		fullName, err := repository.ParseFullName(*element.FullName)
		if err != nil {
			return nil, false
		}
		repositories = append(repositories, issuance.NewEffectiveRepository(*element.ID, *element.Owner.ID, fullName))
	}
	return repositories, true
}

// readFilePaths は、文字列の配列だけを読み取る。null の要素を空文字列と区別するため、要素をポインタで受け取る。
func readFilePaths(value jsontext.Value) ([]string, bool) {
	elements, ok := readField[[]*string](value)
	if !ok {
		return nil, false
	}
	paths := make([]string, 0, len(elements))
	for _, element := range elements {
		if element == nil {
			return nil, false
		}
		paths = append(paths, *element)
	}
	return paths, true
}
