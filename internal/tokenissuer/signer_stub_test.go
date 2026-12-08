package tokenissuer

import (
	"context"

	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/issuance"
)

// signerStub は KMS Signer のテストダブルである。
// KMS Signer が署名した値を包むことは KMS Signer の package のテストで、Runtime Entry が渡す構築関数で包んだ値を GitHub Client が送れることは Runtime Entry のテストで確かめる。
type signerStub struct {
	err   error
	calls int
}

// appJWTMarker は、KMS Signer のテストダブルが返す GitHub App JWT で、要求とエラー文言での扱いを確かめる目印である。
const appJWTMarker = "app-jwt-marker"

func (s *signerStub) Sign(context.Context) (issuance.AppJWT, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return github.NewAppJWT(appJWTMarker), nil
}
