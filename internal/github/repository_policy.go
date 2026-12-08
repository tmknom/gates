package github

import (
	"context"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// 値の理由は Lambda Design の「GitHub Client」と「Call Time Budget」に記述する。
const (
	repositoryPolicyTimeout   = 5 * time.Second
	repositoryPolicySizeLimit = 2 * 1024 * 1024
)

// 取得の応答をファイルの有無に分類できない条件である。上限の値は repositoryPolicySizeLimit を写している。
var (
	conditionDotSegment            = failure.NewCondition("repository name is a dot segment")
	conditionContentsTooLarge      = failure.NewCondition("response exceeds 2097152 bytes")
	conditionNotArray              = failure.NewCondition("response is not a JSON array")
	conditionNotObjectOrArray      = failure.NewCondition("response is neither a JSON object nor an array")
	conditionNotObject             = failure.NewCondition("response is not a JSON object")
	conditionTypeNotString         = failure.NewCondition("type is not a string")
	conditionSizeInvalid           = failure.NewCondition("size is not a non-negative integer")
	conditionEncodingNotBase64     = failure.NewCondition("encoding is not base64")
	conditionContentNotString      = failure.NewCondition("content is not a string")
	conditionContentNotBase64      = failure.NewCondition("content is not base64")
	conditionContentLengthMismatch = failure.NewCondition("decoded content length does not match size")
)

// FetchRepositoryPolicy は、ポリシー読み取りトークンで、対象の既定ブランチのリポジトリポリシーのパスを取得する。
// 応答の分類は Lambda Design の「リポジトリポリシーの取得の応答の分類」に従う。
// error は失敗の値で、種別は一時的な障害か内部障害のどちらか一つである。
func (c *Client) FetchRepositoryPolicy(ctx context.Context, token issuance.PolicyReadToken, fullName repository.FullName) (repositorypolicy.FetchResult, error) {
	// 要求を送らない理由は Lambda Design の「リポジトリポリシーの取得の応答の分類」に記述する
	if name := fullName.RepositoryName(); name == "." || name == ".." {
		return repositorypolicy.FetchResult{}, failure.InternalFailure(failure.NewReason(conditionDotSegment))
	}
	ctx, cancel := context.WithTimeout(ctx, repositoryPolicyTimeout)
	defer cancel()

	endpoint := repositoryPolicyEndpoint(fullName.OwnerName().String(), fullName.RepositoryName())
	response, err := c.httpClient.Do(c.newRequestTo(ctx, http.MethodGet, endpoint, policyReadTokenOf(token)))
	if err != nil {
		return repositorypolicy.FetchResult{}, transientFailure(failure.NewReason(conditionRequestFailed))
	}
	// 読み取りの結果は本文の読み取りで確かめており、Close の失敗は結果に影響しない
	defer func() { _ = response.Body.Close() }()

	requestID := requestIDOf(response)
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return repositorypolicy.NotFound(), nil
	default:
		return repositorypolicy.FetchResult{}, statusFailure(response, failure.InternalFailure)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, repositoryPolicySizeLimit+1))
	if err != nil {
		return repositorypolicy.FetchResult{}, transientFailure(failure.NewReason(conditionBodyUnreadable).WithGitHubRequestID(requestID))
	}
	if len(body) > repositoryPolicySizeLimit {
		return repositorypolicy.FetchResult{}, failure.InternalFailure(failure.NewReason(conditionContentsTooLarge).WithGitHubRequestID(requestID))
	}
	result, unmet, ok := decodeContents(body)
	if !ok {
		return repositorypolicy.FetchResult{}, failure.InternalFailure(failure.NewReason(unmet).WithGitHubRequestID(requestID))
	}
	return result, nil
}

// repositoryPolicyEndpoint は、オーナー名とリポジトリ名をそれぞれパスの 1 区画としてエスケープし、ref を付けない。
// 形式検証を通った名前はエスケープを要しない文字だけからなるが、パスの区画を形式検証の文字種に依存させないため、エスケープを省かない。
func repositoryPolicyEndpoint(ownerName, repositoryName string) *url.URL {
	const contents = "/contents/" + repositorypolicy.Path
	return &url.URL{
		Path:    "/repos/" + ownerName + "/" + repositoryName + contents,
		RawPath: "/repos/" + url.PathEscape(ownerName) + "/" + url.PathEscape(repositoryName) + contents,
	}
}

// contentsResponse は、Contents API のファイルの応答のうち、分類に使うフィールドである。
// フィールドごとに読むかどうかが type と size で決まるため、復号前の値で受け取る。
type contentsResponse struct {
	Type     jsontext.Value `json:"type"`
	Size     jsontext.Value `json:"size"`
	Encoding jsontext.Value `json:"encoding"`
	Content  jsontext.Value `json:"content"`
}

// decodeContents は、200 の本文を取得の結果に分類する。分類できなければ、満たさなかった条件を ok を false にして返す。
// 復号の error は本文の値を文言に含め得るため使わない。
// 本文の最初の値の種類で復号先を選び、どちらの復号も本文全体の構文、重複した名前、UTF-8 を確かめる。
func decodeContents(body []byte) (result repositorypolicy.FetchResult, unmet failure.Condition, ok bool) {
	switch jsontext.Value(body).Kind() {
	case '[':
		if err := json.Unmarshal(body, new([]jsontext.Value)); err != nil {
			return repositorypolicy.FetchResult{}, conditionNotArray, false
		}
		return repositorypolicy.NotFile(), failure.Condition{}, true
	case '{':
	default:
		return repositorypolicy.FetchResult{}, conditionNotObjectOrArray, false
	}
	var response contentsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return repositorypolicy.FetchResult{}, conditionNotObject, false
	}

	contentType, ok := readField[string](response.Type)
	if !ok {
		return repositorypolicy.FetchResult{}, conditionTypeNotString, false
	}
	if contentType != "file" {
		return repositorypolicy.NotFile(), failure.Condition{}, true
	}
	size, ok := readField[uint64](response.Size)
	if !ok {
		return repositorypolicy.FetchResult{}, conditionSizeInvalid, false
	}
	if size > repositorypolicy.MaxDocumentBytes {
		return repositorypolicy.TooLarge(), failure.Condition{}, true
	}
	if encoding, ok := readField[string](response.Encoding); !ok || encoding != "base64" {
		return repositorypolicy.FetchResult{}, conditionEncodingNotBase64, false
	}
	content, ok := readField[string](response.Content)
	if !ok {
		return repositorypolicy.FetchResult{}, conditionContentNotString, false
	}
	// GitHub は content を改行で区切る。StdEncoding は \r と \n を読み飛ばす
	document, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return repositorypolicy.FetchResult{}, conditionContentNotBase64, false
	}
	if uint64(len(document)) != size {
		return repositorypolicy.FetchResult{}, conditionContentLengthMismatch, false
	}
	return repositorypolicy.Document(string(document)), failure.Condition{}, true
}
