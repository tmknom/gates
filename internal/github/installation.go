package github

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/nonzero"
)

// 値の理由は Lambda Design の「GitHub Client」と「Call Time Budget」に記述する。
const (
	installationTimeout   = 5 * time.Second
	installationSizeLimit = 64 * 1024
)

// Installation の応答から Installation を作れない条件である。上限の値は installationSizeLimit を写している。
var (
	conditionInstallationTooLarge       = failure.NewCondition("response exceeds 65536 bytes")
	conditionNotInstallation            = failure.NewCondition("response is not an installation")
	conditionSuspendedAtMissing         = failure.NewCondition("suspended_at is missing")
	conditionSuspendedAtInvalid         = failure.NewCondition("suspended_at is neither null nor a time")
	conditionInvalidInstallationID      = failure.NewCondition("invalid installation: installation id must be a positive integer")
	conditionInvalidInstallationOwnerID = failure.NewCondition("invalid installation: installation owner id must be a positive integer")
)

// ResolveInstallation は、許可オーナーの種別に応じたエンドポイントから、許可オーナーの Installation を取得する。
// error は失敗の値で、種別は Installation 利用不可か一時的な障害のどちらか一つである。
func (c *Client) ResolveInstallation(ctx context.Context, appJWT AppJWT, allowedOwner authz.AllowedOwner) (authz.Installation, error) {
	ctx, cancel := context.WithTimeout(ctx, installationTimeout)
	defer cancel()

	body, requestID, err := c.fetchInstallation(ctx, appJWT, allowedOwner)
	if err != nil {
		return authz.Installation{}, err
	}
	installation, unmet, ok := decodeInstallation(body)
	if !ok {
		return authz.Installation{}, failure.InstallationUnavailable(failure.NewReason(unmet).WithGitHubRequestID(requestID))
	}
	return installation, nil
}

// fetchInstallation は、Installation の応答のうち 200 の本文と、GitHub の request ID を返す。
func (c *Client) fetchInstallation(ctx context.Context, appJWT AppJWT, allowedOwner authz.AllowedOwner) ([]byte, failure.GitHubRequestID, error) {
	response, err := c.httpClient.Do(c.newRequest(ctx, http.MethodGet, installationPath(allowedOwner), appJWT))
	if err != nil {
		return nil, failure.GitHubRequestID{}, transientFailure(failure.NewReason(conditionRequestFailed))
	}
	// 読み取りの結果は本文の読み取りで確かめており、Close の失敗は結果に影響しない
	defer func() { _ = response.Body.Close() }()

	requestID := requestIDOf(response)
	if response.StatusCode != http.StatusOK {
		return nil, failure.GitHubRequestID{}, statusFailure(response, failure.InstallationUnavailable)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, installationSizeLimit+1))
	if err != nil {
		return nil, failure.GitHubRequestID{}, transientFailure(failure.NewReason(conditionBodyUnreadable).WithGitHubRequestID(requestID))
	}
	if len(body) > installationSizeLimit {
		return nil, failure.GitHubRequestID{}, failure.InstallationUnavailable(failure.NewReason(conditionInstallationTooLarge).WithGitHubRequestID(requestID))
	}
	return body, requestID, nil
}

// 許可オーナー名は Request and Response の「名前の文字種と比較規則」の文字種を満たし、パスの要素としてエスケープを要しない。
func installationPath(allowedOwner authz.AllowedOwner) string {
	// ゼロ値は種別を持たず、取得先のエンドポイントを決められない
	nonzero.Require(allowedOwner)
	// default を置かず、種別が増えたときに exhaustive が case の不足を示すようにする
	var accounts string
	switch allowedOwner.Type() {
	case authz.OwnerTypeOrganization:
		accounts = "orgs"
	case authz.OwnerTypeUser:
		accounts = "users"
	}
	return "/" + accounts + "/" + allowedOwner.Name().String() + "/installation"
}

// installationResponse は、Installation の応答のうち authz.Installation に写すフィールドである。
type installationResponse struct {
	ID      int64 `json:"id"`
	Account struct {
		ID int64 `json:"id"`
	} `json:"account"`
	// キーの欠落と null を区別するため、復号前の値で受け取る
	SuspendedAt jsontext.Value `json:"suspended_at"`
}

// decodeInstallation は、本文から Installation を作る。作れなければ、満たさなかった条件を ok を false にして返す。
// 復号の error は本文の値を文言に含め得るため使わない。
func decodeInstallation(body []byte) (installation authz.Installation, unmet failure.Condition, ok bool) {
	var response installationResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return authz.Installation{}, conditionNotInstallation, false
	}
	if len(response.SuspendedAt) == 0 {
		return authz.Installation{}, conditionSuspendedAtMissing, false
	}
	suspended, ok := readSuspended(response.SuspendedAt)
	if !ok {
		return authz.Installation{}, conditionSuspendedAtInvalid, false
	}
	installation, err := authz.NewInstallation(response.ID, response.Account.ID, suspended)
	if err != nil {
		return authz.Installation{}, invalidInstallationCondition(err), false
	}
	return installation, failure.Condition{}, true
}

// readSuspended は、Lambda Design の「GitHub Client」の停止状態の読み取りに従い、
// null を停止していない、時刻を停止していると読む。どちらでもなければ ok を false にする。
func readSuspended(value jsontext.Value) (suspended, ok bool) {
	if value.Kind() == 'n' {
		return false, true
	}
	var suspendedAt time.Time
	if err := json.Unmarshal(value, &suspendedAt); err != nil {
		return false, false
	}
	return true, true
}

// invalidInstallationCondition は、authz.NewInstallation が返した Installation の不変条件の違反を、条件に写す。
// 条件の文言は、authz.NewInstallation の誤りの文言を写している。
func invalidInstallationCondition(err error) failure.Condition {
	if errors.Is(err, authz.ErrInvalidInstallationID) {
		return conditionInvalidInstallationID
	}
	// authz.NewInstallation が区別する ID のほかの一つは、インストール先 Owner ID だけである
	return conditionInvalidInstallationOwnerID
}
