// Package appsession は App セッションで、一回の発行処理の GitHub への操作をまとめる。
// GitHub App JWT とポリシー読み取りトークンを操作の外に出さない理由は、Lambda Design の「GitHub App JWT」に記述する。
package appsession

import (
	"context"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/issuance"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// Starter は、署名して App セッションを作る。
// 依存を要求をまたいで保持するため、struct にする。
type Starter struct {
	signer          kmsSigner
	client          gitHubClient
	readFetchResult func(repositorypolicy.FetchResult) repositorypolicy.State
	now             func() time.Time
}

// kmsSigner は、KMS Signer のうち App セッションの作成が使う操作である。
// テストが AWS SDK に依存せずに署名を差し替えるため、interface で受ける。
type kmsSigner interface {
	Sign(ctx context.Context) (issuance.AppJWT, error)
}

// NewStarter は、App セッションを作る Starter を作る。
// readFetchResult には書式の読み取りを渡す。
func NewStarter(signer kmsSigner, client gitHubClient, readFetchResult func(repositorypolicy.FetchResult) repositorypolicy.State, now func() time.Time) *Starter {
	starter := &Starter{signer: signer, client: client, readFetchResult: readFetchResult, now: now}
	// 理由は Lambda Design の「Failure Handling」に記述する
	nonzero.Require(starter)
	return starter
}

// IsZero は、依存のどれかが nil の Starter かを返す。
func (s *Starter) IsZero() bool {
	return s.signer == nil || s.client == nil || s.readFetchResult == nil || s.now == nil
}

// Start は、KMS Signer で GitHub App JWT を作り、それを持つ App セッションを作る。署名に失敗すればセッションを作らず、KMS Signer の失敗の値を包まずに返す。
// allowedOwner と protectedRepositories は、Installation の解決と発行結果の照合に使う、認可の固定設定の値である。
// 一回の発行処理で一つだけ作る。理由は Lambda Design の「GitHub App JWT」に記述する。
func (s *Starter) Start(ctx context.Context, allowedOwner authz.AllowedOwner, protectedRepositories protected.Repositories) (*Session, error) {
	// ゼロ値は、Installation の取得先と照合先にならない
	nonzero.Require(allowedOwner)
	nonzero.Require(protectedRepositories)
	appJWT, err := s.signer.Sign(ctx)
	if err != nil {
		return nil, err
	}
	return &Session{
		appJWT:                appJWT,
		client:                s.client,
		readFetchResult:       s.readFetchResult,
		allowedOwner:          allowedOwner,
		protectedRepositories: protectedRepositories,
		now:                   s.now,
	}, nil
}
