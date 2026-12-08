package github

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/url"
)

// Client は GitHub API の呼び出しを担う GitHub Client である。
type Client struct {
	// API Host は固定設定であり、実行時の入力から変えられないよう、テストだけが Option で差し替える
	apiHost    *url.URL
	httpClient *http.Client
}

// 値の理由は Lambda Design の「GitHub Client」に記述する。
const (
	apiVersion = "2026-03-10"
	userAgent  = "gates"
)

// Option は GitHub Client の設定を変える。
type Option func(*Client)

// WithAPIHost は API Host を差し替える。テストが httptest のサーバーに向けるために使う。
func WithAPIHost(apiHost *url.URL) Option {
	return func(c *Client) { c.apiHost = apiHost }
}

// WithTransport は要求に使う Transport を差し替える。
func WithTransport(transport http.RoundTripper) Option {
	return func(c *Client) { c.httpClient.Transport = transport }
}

// WithRootCAs は、本番と同じ Transport に、TLS サーバーの証明書を rootCAs で検証させる設定だけを重ねる。
// テストが httptest の TLS サーバーの証明書を信頼するために使う。
func WithRootCAs(rootCAs *x509.CertPool) Option {
	return func(c *Client) {
		transport := c.httpClient.Transport.(*http.Transport).Clone()
		transport.TLSClientConfig.RootCAs = rootCAs
		c.httpClient.Transport = transport
	}
}

// NewClient は GitHub.com の API に要求を送る GitHub Client を作る。
func NewClient(opts ...Option) *Client {
	c := &Client{
		apiHost: &url.URL{Scheme: "https", Host: "api.github.com"},
		httpClient: &http.Client{
			Transport: newTransport(),
			// リダイレクトに従わず成功以外の応答として分類する。理由は Lambda Design の「GitHub Client」に記述する
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// bearer は、GitHub API に Bearer で送る資格情報で、要求ごとに GitHub App JWT、Installation Access Token、ポリシー読み取りトークンのどれかである。
// 値を取り出すのは要求のヘッダーに入れる時点だけにし、それまでは値を伏せる型のまま運ぶ。
// expose が非公開のため、この package の型だけが満たす。
type bearer interface {
	expose() string
}

// tokenBearer は、照合の package に置いた Installation Access Token を、取り出す操作だけを持って bearer にする。
type tokenBearer func() string

func (t tokenBearer) expose() string {
	return t()
}

// newRequest は、credential を Bearer で送る要求を作る。
// path は / で始める。JoinPath は、API Host のパスが空のとき / で始まらないパスを作るため使わない。
func (c *Client) newRequest(ctx context.Context, method, path string, credential bearer) *http.Request {
	return c.newRequestTo(ctx, method, &url.URL{Path: path}, credential)
}

// newRequestTo は、API Host からの相対参照 endpoint に、credential を Bearer で送る要求を作る。
// パスの区画のエスケープを保つため、endpoint の RawPath もそのまま使う。
func (c *Client) newRequestTo(ctx context.Context, method string, endpoint *url.URL, credential bearer) *http.Request {
	// http.NewRequestWithContext は URL の文字列を解析し直す。解析済みの URL では失敗しない分岐を増やすだけのため使わない
	request := (&http.Request{
		Method: method,
		URL:    c.apiHost.ResolveReference(endpoint),
		Header: http.Header{},
	}).WithContext(ctx)
	request.Header.Set("Authorization", "Bearer "+credential.expose())
	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", apiVersion)
	request.Header.Set("User-Agent", userAgent)
	return request
}

// newTransport は、要求ごとに接続を張る Transport を作る。理由は Lambda Design の Call Time Budget にある。
func newTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	// 接続先は GitHub の固定のエンドポイントだけで、どれも TLS 1.3 に対応する。TLS 1.2 を使わなければ、TLS 1.2 の暗号スイートの選び方が問題にならない
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS13}
	return transport
}
