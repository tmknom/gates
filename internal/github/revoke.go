package github

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/issuance"
)

// 値の理由は Lambda Design の「Call Time Budget」に記述する。
const revocationTimeout = 5 * time.Second

// 失効の失敗の理由の条件である。
var (
	// conditionRevocationRequestFailed の要求の URL は固定のエンドポイントで、伏せる値を含まないため、通信の失敗の文言を書く
	conditionRevocationRequestFailed = failure.NewCondition("revocation request failed: %s")
	conditionRevocationStatus        = failure.NewCondition("revocation returned status %d")
)

// Revoke は、Installation Access Token を、そのトークン自身で認証して失効させる。204 だけを成功とし、再試行しない。
// 失効の失敗は失敗の種別ではないため（Domain Model の「Operations」）、失敗の値にせず、失敗した理由を failed を true にして返す。
// 成否はステータスだけで決まるため、応答本文は読まない。
func (c *Client) Revoke(ctx context.Context, token issuance.InstallationAccessToken) (reason failure.Reason, failed bool) {
	return c.revoke(ctx, tokenBearer(token.Expose))
}

// RevokePolicyReadToken は、ポリシー読み取りトークンを、Revoke と同じ規則で失効させる。
func (c *Client) RevokePolicyReadToken(ctx context.Context, token issuance.PolicyReadToken) (reason failure.Reason, failed bool) {
	return c.revoke(ctx, policyReadTokenOf(token))
}

func (c *Client) revoke(ctx context.Context, token bearer) (failure.Reason, bool) {
	ctx, cancel := context.WithTimeout(ctx, revocationTimeout)
	defer cancel()

	response, err := c.httpClient.Do(c.newRequest(ctx, http.MethodDelete, "/installation/token", token))
	if err != nil {
		// http.Client.Do が返す error は *url.Error である
		requestErr, _ := errors.AsType[*url.Error](err)
		return failure.NewReason(conditionRevocationRequestFailed, failure.NewRevocationRequestFailure(requestErr)), true
	}
	// 本文を読まず、Close の失敗は結果に影響しない
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusNoContent {
		return failure.NewReason(conditionRevocationStatus, failure.Status(response.StatusCode)).WithGitHubRequestID(requestIDOf(response)), true
	}
	return failure.Reason{}, false
}
