package github

import (
	"net/http"

	"github.com/tmknom/gates/internal/failure"
)

// GitHub API の呼び出しに共通する失敗の条件である。
// 通信の失敗は、Go の HTTP クライアントの文言が要求の URL（許可オーナー名、Installation ID、完全名を含む）を含むため、その文言を使わない。
var (
	conditionRequestFailed  = failure.NewCondition("request failed")
	conditionStatus         = failure.NewCondition("status %d")
	conditionBodyUnreadable = failure.NewCondition("response body cannot be read")
)

// requestIDOf は、応答の X-GitHub-Request-Id を GitHub の request ID にする。
func requestIDOf(response *http.Response) failure.GitHubRequestID {
	return failure.NewGitHubRequestID(response.Header.Get("X-GitHub-Request-Id"))
}

// transientFailure は、GitHub API の一時的な障害の失敗を作る。
func transientFailure(reason failure.Reason) failure.Failure {
	return failure.TransientFailure(failure.GitHubAPI, reason)
}

// statusFailure は、GitHub API の成功以外の応答を、Request and Response の「GitHub API の失敗の分類」のレート制限と 5xx の規則に従って一時的な障害に、それ以外を呼び出し側が渡す otherKind の種別に分ける。
func statusFailure(response *http.Response, otherKind func(failure.Reason) failure.Failure) failure.Failure {
	reason := failure.NewReason(conditionStatus, failure.Status(response.StatusCode)).WithGitHubRequestID(requestIDOf(response))
	if response.StatusCode >= http.StatusInternalServerError || isRateLimited(response) {
		return transientFailure(reason)
	}
	return otherKind(reason)
}

// 規則は Request and Response の「GitHub API の失敗の分類」に記述する。
func isRateLimited(response *http.Response) bool {
	switch response.StatusCode {
	case http.StatusTooManyRequests:
		return true
	case http.StatusForbidden:
		_, hasRetryAfter := response.Header["Retry-After"]
		return response.Header.Get("X-Ratelimit-Remaining") == "0" || hasRetryAfter
	default:
		return false
	}
}
