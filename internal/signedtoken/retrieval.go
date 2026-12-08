package signedtoken

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tmknom/gates/internal/failure"
)

// 値の理由は Lambda Design の「取得の制限」に記述する。
const (
	keyRetrievalTimeout   = 5 * time.Second
	keyRetrievalSizeLimit = 64 * 1024
)

// retrieveDocument は Discovery か JWKS の本文を取得し、取得の失敗を分類して、取得する文書を示す stage を前に足す。
func retrieveDocument(ctx context.Context, client *http.Client, documentURL *url.URL, stage failure.Condition) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, keyRetrievalTimeout)
	defer cancel()

	// http.NewRequestWithContext は URL の文字列を解析し直す。解析済みの URL では失敗しない分岐を増やすだけのため使わない
	request := (&http.Request{
		Method: http.MethodGet,
		URL:    documentURL,
		// JWKS の応答はキャッシュを許す（max-age=3600 を確認）ため、ローテーションの取得し直しで途中のキャッシュから古い鍵を受け取らないようにする
		Header: http.Header{"Cache-Control": {"no-cache"}},
	}).WithContext(ctx)
	response, err := client.Do(request)
	if err != nil {
		return nil, issuerTransientFailure(failure.NewCondition("request failed")).Prefixed(stage)
	}
	// 読み取りの結果は本文の読み取りで確かめており、Close の失敗は結果に影響しない
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		return nil, statusFailure(response.StatusCode).Prefixed(stage)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, keyRetrievalSizeLimit+1))
	if err != nil {
		return nil, issuerTransientFailure(failure.NewCondition("response body cannot be read")).Prefixed(stage)
	}
	if len(body) > keyRetrievalSizeLimit {
		// 条件は定数の文字列だけから作るため、上限の値を文言に写している
		return nil, internalFailure(failure.NewCondition("response exceeds 65536 bytes")).Prefixed(stage)
	}
	return body, nil
}

func statusFailure(status int) failure.Failure {
	condition := failure.NewCondition("status %d")
	if status >= http.StatusInternalServerError || status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return issuerTransientFailure(condition, failure.Status(status))
	}
	return internalFailure(condition, failure.Status(status))
}
