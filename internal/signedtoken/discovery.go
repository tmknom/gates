package signedtoken

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/url"

	"github.com/tmknom/gates/internal/failure"
)

type discoveryDocument struct {
	Issuer  string `json:"issuer"`
	JWKSURI string `json:"jwks_uri"`
}

// go-oidc の NewProvider を使わないのは、応答の大きさに上限がなく、取得の失敗を分類できる形で返さず、応答本文をエラーに含めるため。
func discoverJWKSURL(ctx context.Context, client *http.Client, issuer *url.URL) (*url.URL, error) {
	// URL.JoinPath は Path が空の URL に先頭の / のない Path を返し、要求の行が不正になる
	discoveryURL := *issuer
	discoveryURL.Path = "/.well-known/openid-configuration"

	body, err := retrieveDocument(ctx, client, &discoveryURL, failure.NewCondition("retrieve discovery"))
	if err != nil {
		return nil, err
	}

	var document discoveryDocument
	if err := json.Unmarshal(body, &document); err != nil {
		return nil, internalFailure(failure.NewCondition("discovery cannot be decoded"))
	}
	if document.Issuer != issuer.String() {
		return nil, internalFailure(failure.NewCondition("discovery issuer differs from the fixed issuer"))
	}
	jwksURL, err := url.Parse(document.JWKSURI)
	if err != nil || jwksURL.Scheme != "https" || jwksURL.Host != issuer.Host {
		return nil, internalFailure(failure.NewCondition("discovery jwks_uri is not on the issuer host"))
	}
	return jwksURL, nil
}
