package signedtoken

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/go-jose/go-jose/v4"

	"github.com/tmknom/gates/internal/failure"
)

// issuerKeySet は Issuer の公開鍵を取得して保持する oidc.KeySet である。
// go-oidc の RemoteKeySet を使わないのは、次の点で要件に合わないため。
// 取得の失敗を分類できる形で返さず、応答の大きさに上限がなく、応答本文をエラーに含め、kid のない JWT を保持した鍵のすべてで試行し、再取得の頻度を制限しない。
type issuerKeySet struct {
	client *http.Client
	issuer *url.URL
	now    func() time.Time
	log    *slog.Logger

	// mu を取得の通信中も保持する。同時の呼び出しで取得が重複せず、待っていた呼び出しが前の呼び出しの取得結果で検証するため。
	// 待つ側は ctx の中断に反応しないが、Lambda は同時に一つの要求しか処理せず、待ちが起きない。
	mu      sync.Mutex
	jwksURL *url.URL
	keys    jose.JSONWebKeySet
	// retrievalStartedAt は前回の取得の開始時刻で、ゼロ値は取得を一度も試みていないことを示す。
	retrievalStartedAt time.Time
	// limitedRetrievalFailure は、前回の取得が失敗したとき、再取得の上限の間に返す失敗で、前回の取得が成功していれば nil である。
	limitedRetrievalFailure error
}

// keyRetrievalInterval の値の理由は Lambda Design の JWKS の再取得の上限に置く。
const keyRetrievalInterval = time.Minute

// Option は Discovery と JWKS の取得の設定を変える。
type Option func(*issuerKeySet)

// WithTransport は取得に使う Transport を差し替える。
func WithTransport(transport http.RoundTripper) Option {
	return func(keySet *issuerKeySet) { keySet.client.Transport = transport }
}

// WithRootCAs は、本番と同じ Transport に、TLS サーバーの証明書を rootCAs で検証させる設定だけを重ねる。
// テストが httptest の TLS サーバーの証明書を信頼するために使う。
func WithRootCAs(rootCAs *x509.CertPool) Option {
	return func(keySet *issuerKeySet) {
		transport := keySet.client.Transport.(*http.Transport).Clone()
		transport.TLSClientConfig.RootCAs = rootCAs
		keySet.client.Transport = transport
	}
}

func newIssuerKeySet(issuer *url.URL, now func() time.Time, log *slog.Logger, opts ...Option) *issuerKeySet {
	keySet := &issuerKeySet{
		client: &http.Client{
			Transport: newTransport(),
			// 固定した Issuer の外から文書を読まないよう、リダイレクトに従わず 200 以外として分類する
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		issuer: issuer,
		now:    now,
		log:    log,
	}
	for _, opt := range opts {
		opt(keySet)
	}
	return keySet
}

// VerifySignature は、JWT を保持している公開鍵で検証できなければ、再取得の上限の範囲で取得し直して、もう一度だけ検証する。
// 取得の失敗は Issuer の一時的な障害か内部障害の失敗の値で返し、それ以外の拒否（kid が一意でない、署名の不一致）は失敗の値でない error で返す。
// この KeySet に渡る jwt は、直列化と JOSE Header の受理条件を満たしたもので、解析は失敗せず kid を持つ。
func (k *issuerKeySet) VerifySignature(ctx context.Context, jwt string) ([]byte, error) {
	signature, _ := jose.ParseSignedCompact(jwt, []jose.SignatureAlgorithm{jose.RS256})

	k.mu.Lock()
	defer k.mu.Unlock()

	// 検証できる間は取得し直さず、Issuer が取り下げた鍵も受理し続ける。Security Design が受容したリスクである
	payload, err := k.verify(signature)
	if err == nil {
		return payload, nil
	}

	// 単調時計の読みを外し、時間条件と同じ壁時計で比べる。単調時計は実行環境の凍結中に進まない可能性があり、上限が実時間で延びるため
	now := k.now().Round(0)
	// retrievalStartedAt がゼロ値なら経過時間は time.Duration の上限に飽和し、上限に当たらない。
	// 壁時計が戻ると経過時間が負になる。上限に当てると、戻った分だけ取得が止まる
	if elapsed := now.Sub(k.retrievalStartedAt); elapsed >= 0 && elapsed < keyRetrievalInterval {
		if k.limitedRetrievalFailure != nil {
			return nil, k.limitedRetrievalFailure
		}
		return nil, err
	}
	k.retrievalStartedAt = now
	k.limitedRetrievalFailure = nil
	if err := k.retrieve(ctx); err != nil {
		k.limitedRetrievalFailure = limitedRetrievalFailureAfter(err)
		return nil, err
	}
	return k.verify(signature)
}

// verify は mu を保持して呼ぶ。
// go-jose は同じ kid の先頭の鍵を使うため、一意に選べない JWT を先に拒否する。
// JWKS の取得は同じ kid の鍵を拒否しない。選択できるかは JWT ごとに決まり、ほかの kid の JWT の検証を止めないため。
func (k *issuerKeySet) verify(signature *jose.JSONWebSignature) ([]byte, error) {
	// 取得が除外した JWK を保持しないため、件数は使用可能な鍵の数である
	if len(k.keys.Key(signature.Signatures[0].Header.KeyID)) > 1 {
		return nil, errors.New("key id does not identify a single key")
	}
	return signature.Verify(&k.keys)
}

// retrieve は mu を保持して呼ぶ。
func (k *issuerKeySet) retrieve(ctx context.Context) error {
	if k.jwksURL == nil {
		jwksURL, err := discoverJWKSURL(ctx, k.client, k.issuer)
		if err != nil {
			return err
		}
		k.jwksURL = jwksURL
	}
	keys, err := retrieveJWKS(ctx, k.client, k.jwksURL, k.log)
	if err != nil {
		return err
	}
	k.keys = keys
	return nil
}

// newTransport は、要求ごとに接続を張る Transport を作る。理由は Lambda Design の Call Time Budget にある。
func newTransport() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	// 接続先は GitHub の固定のエンドポイントだけで、どれも TLS 1.3 に対応する。TLS 1.2 を使わなければ、TLS 1.2 の暗号スイートの選び方が問題にならない。BCP 195 が求める TLS 1.2 への対応には従わない（OIDCD-TLS-BCP195）
	transport.TLSClientConfig = &tls.Config{MinVersion: tls.VersionTLS13}
	return transport
}

// limitedRetrievalFailureAfter は、取得の失敗 err と同じ種別で、再取得の上限の間に返す失敗を作る。
// 種別だけを引き継ぐのは、応答のステータスのような内容を、後の呼び出しの失敗に持ち越さないため。
// retrieve の失敗はどれも、Issuer の一時的な障害か内部障害の失敗の値である。
func limitedRetrievalFailureAfter(err error) failure.Failure {
	condition := failure.NewCondition("key retrieval is limited after the previous retrieval failed")
	if previous, _ := errors.AsType[failure.Failure](err); previous.Kind() == failure.KindTransientFailure {
		return issuerTransientFailure(condition)
	}
	return internalFailure(condition)
}
