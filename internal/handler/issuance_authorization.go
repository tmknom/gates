package handler

import (
	"github.com/tmknom/gates/internal/audit"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/repositorypolicy"
)

// issuanceAuthorization は、一回の発行処理の認証済みの発行要求に、Handler の認可の固定設定を添えて許可を確定する Authorization である。
// Token Issuer が Caller、署名検証済みの Claims Set、発行要求を知らずに、取得した Installation から許可を確定できるようにする。
type issuanceAuthorization struct {
	authenticatedRequest authz.AuthenticatedTokenRequest
	authorizationConfig  authz.Config
	record               *audit.Record
}

// GrantPolicyRead は、ポリシー読み取り許可を確定する。
func (a issuanceAuthorization) GrantPolicyRead(installation authz.Installation) (authz.PolicyReadGrant, error) {
	// 拒否しても、Installation の解決には成功しているため、判定の前に詰める
	a.record.SetInstallation(installation)
	return authz.GrantPolicyRead(a.authenticatedRequest, a.authorizationConfig, installation)
}

// GrantWithRepositoryPolicies は、取得したリポジトリポリシーの文書を読み、その状態で発行許可を確定する。
func (a issuanceAuthorization) GrantWithRepositoryPolicies(installation authz.Installation, fetchResults []repositorypolicy.FetchResult) (authz.TokenGrant, error) {
	// どの確定でも詰め、Token Issuer が呼ぶ順序によらず解決した Installation を残す
	a.record.SetInstallation(installation)
	policyStates := make([]repositorypolicy.State, len(fetchResults))
	for j, fetchResult := range fetchResults {
		policyStates[j] = policydocument.ReadRepositoryPolicy(fetchResult)
	}
	return authz.GrantWithRepositoryPolicies(a.authenticatedRequest, a.authorizationConfig, installation, policyStates)
}

// Grant は、リポジトリポリシーを使わずに発行許可を確定する。
func (a issuanceAuthorization) Grant(installation authz.Installation) (authz.TokenGrant, error) {
	// 拒否しても、Installation の解決には成功しているため、判定の前に詰める
	a.record.SetInstallation(installation)
	return authz.Grant(a.authenticatedRequest, a.authorizationConfig, installation)
}
