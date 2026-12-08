package main

import (
	"maps"
	"net/http"
	"strings"
	"testing"
)

// enforcedEnv は、リポジトリポリシーを適用するデプロイの環境変数で、適用の有無のほかは notEnforcedEnv と同じである。
var enforcedEnv = func() map[string]string {
	env := maps.Clone(notEnforcedEnv)
	env["GATES_REPOSITORY_POLICY_ENFORCEMENT"] = "true"
	return env
}()

// 発行応答の実効対象の要素である。
const (
	effectiveRepositoryA = `{"id":1000000001,"full_name":"allowed-owner/repo-a","owner":{"id":583231}}`
	effectiveRepositoryB = `{"id":1000000002,"full_name":"allowed-owner/repo-b","owner":{"id":583231}}`
)

// policyReadIssuanceOfRepositoryA は、repo-a を対象に、single_file:read と gates.yaml だけを読めるポリシー読み取りトークンの発行応答である。
const policyReadIssuanceOfRepositoryA = `{"token":"` + policyReadToken + `","expires_at":"2026-11-03T12:18:48Z","permissions":{"single_file":"read","metadata":"read"},"repository_selection":"selected","repositories":[` + effectiveRepositoryA + `],"single_file":"gates.yaml","has_multiple_single_files":false,"single_file_paths":["gates.yaml"]}`

// リポジトリポリシーの文書で、許可 Caller の判定結果の区分ごとに、defaultClaimsSet の Caller がその区分に当たる。
const (
	allowingPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "1234567890"
      repository: allowed-owner/caller-repo
    permissions:
      contents: write
`
	noAllowedCallersPolicy = `version: v1alpha1
policy: []
`
	readOnlyPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "1234567890"
      repository: allowed-owner/caller-repo
    permissions:
      contents: read
`
	releaseOnlyPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "1234567890"
      repository: allowed-owner/caller-repo
      ref: refs/heads/release
    permissions:
      contents: write
`
	idOnlyPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "1234567890"
      repository: allowed-owner/old-caller-repo
    permissions:
      contents: write
`
	nameOnlyPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "999"
      repository: allowed-owner/caller-repo
    permissions:
      contents: write
`
	exclaimedBranchPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "1234567890"
      repository: allowed-owner/caller-repo
      ref: "refs/heads/feat!x"
    permissions:
      contents: write
`
	unrelatedPolicy = `version: v1alpha1
policy:
  - claims:
      repository_id: "999"
      repository: allowed-owner/other-repo
    permissions:
      contents: write
`
)

// 期待する監査記録の部分で、ポリシー読み取りトークンの失効の結果である。
const (
	auditPolicyReadRevocationSucceeded    = `"policy_read_revocation":"succeeded"`
	auditPolicyReadRevocationFailed       = `"policy_read_revocation":"failed"`
	auditPolicyReadRevocationNotAttempted = `"policy_read_revocation":"not_attempted"`
)

// TestRuntimeEntry_Invoke_WithRepositoryPolicyEnforcement は、リポジトリポリシーを適用するデプロイで、Payload と相関 ID から実際の部品を通して作る応答と監査記録を固定する。
// 構造を変える変更の前後で、外から見える振る舞いが変わらないことを確かめる基準である。
// 期待する値は、現行のコードで観測した値を Request and Response と Lambda Design の規定と照合して固定した。
func TestRuntimeEntry_Invoke_WithRepositoryPolicyEnforcement(t *testing.T) {
	tests := []scene{
		// 成功
		{
			name:         "one repository allowed by its repository policy returns success and revokes the policy read token",
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:    "two repositories allowed by their repository policies return success",
			payload: `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}}`,
			github: func(api *githubAPI) {
				readingPolicies(api, effectiveRepositoryA+`,`+effectiveRepositoryB, map[string]githubResponse{"repo-a": repositoryPolicyFile(allowingPolicy), "repo-b": repositoryPolicyFile(allowingPolicy)})
				api.issuance = githubResponse{status: http.StatusCreated, body: strings.Replace(issuanceOfRepositoryA, effectiveRepositoryA, effectiveRepositoryA+`,`+effectiveRepositoryB, 1)}
			},
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}},` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		{
			name:         "repository policy allowing a claim condition with an exclamation mark returns success",
			claimsSet:    onExclaimedBranch(defaultClaimsSet),
			github:       fetchingPolicy(repositoryPolicyFile(exclaimedBranchPolicy)),
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + onExclaimedBranch(auditClaimsSet) + `,` + onExclaimedBranch(auditCaller) + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// 対象の件数の上限
		{
			name:         "eleven repositories return authorization_denied before resolving the installation",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-0","allowed-owner/repo-1","allowed-owner/repo-2","allowed-owner/repo-3","allowed-owner/repo-4","allowed-owner/repo-5","allowed-owner/repo-6","allowed-owner/repo-7","allowed-owner/repo-8","allowed-owner/repo-9","allowed-owner/repo-10"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories count exceeds the limit under repository policy enforcement",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-0","allowed-owner/repo-1","allowed-owner/repo-2","allowed-owner/repo-3","allowed-owner/repo-4","allowed-owner/repo-5","allowed-owner/repo-6","allowed-owner/repo-7","allowed-owner/repo-8","allowed-owner/repo-9","allowed-owner/repo-10"],"permissions":{"contents":"write"}}}`,
		},

		// ポリシー読み取りトークンの発行の失敗
		{
			name: "policy read token issuance 422 returns github_issuance_rejected without revocation",
			github: func(api *githubAPI) {
				api.policyReadIssuance = githubResponse{status: http.StatusUnprocessableEntity, body: responseBodyMarker}
			},
			wantResponse: githubIssuanceRejectedResponse,
			wantAudit:    auditOpening + `"result":"github_issuance_rejected","reason":"issue policy read token: github issuance rejected: status 422, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationNotAttempted + `}`,
		},
		{
			name: "unavailable policy read token issuance returns github_api_unavailable without revocation",
			github: func(api *githubAPI) {
				api.policyReadIssuance = githubResponse{status: http.StatusServiceUnavailable, body: responseBodyMarker}
			},
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"issue policy read token: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationNotAttempted + `}`,
		},

		// ポリシー読み取りトークンの照合失敗
		{
			name:         "policy read token for another repository returns issuance_verification_failed and revokes only the policy read token",
			github:       issuingPolicyReadToken(strings.Replace(policyReadIssuanceOfRepositoryA, `allowed-owner/repo-a`, `allowed-owner/repo-z`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"issue policy read token: verification failure: repositories[0] full_name does not match policy read grant, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "policy read token without single_file:read returns issuance_verification_failed",
			github:       issuingPolicyReadToken(strings.Replace(policyReadIssuanceOfRepositoryA, `{"single_file":"read","metadata":"read"}`, `{"metadata":"read"}`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"issue policy read token: verification failure: permissions do not equal policy read grant permissions except implied permissions, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "policy read token for another file path returns issuance_verification_failed",
			github:       issuingPolicyReadToken(strings.Replace(policyReadIssuanceOfRepositoryA, `"single_file_paths":["gates.yaml"]`, `"single_file_paths":["README.md"]`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"issue policy read token: verification failure: single_file_paths are not only the repository policy path, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "policy read token for the ID of a renamed protected repository returns issuance_verification_failed",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/renamed-repo"],"permissions":{"contents":"write"}}`,
			github:       issuingPolicyReadToken(strings.Replace(policyReadIssuanceOfRepositoryA, effectiveRepositoryA, `{"id":3007,"full_name":"allowed-owner/renamed-repo","owner":{"id":583231}}`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"issue policy read token: verification failure: repositories[0]: protected repositories[6] matches the repository id but not the repository name, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/renamed-repo"],"permissions":{"contents":"write"}},` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// リポジトリポリシーの取得
		{
			name:         "missing repository policy returns authorization_denied",
			github:       fetchingPolicy(githubResponse{status: http.StatusNotFound, body: responseBodyMarker}),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy is not found",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy path that is a directory returns authorization_denied",
			github:       fetchingPolicy(githubResponse{status: http.StatusOK, body: `[]`}),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy is not a file",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy over the size limit returns authorization_denied",
			github:       fetchingPolicy(githubResponse{status: http.StatusOK, body: `{"type":"file","encoding":"none","size":2000000,"name":"gates.yaml","path":"gates.yaml","content":""}`}),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy is too large",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy that is not valid YAML returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile("version: v1alpha1\npolicy: [\n# " + responseBodyMarker + "\n")),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy is invalid",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy of an unsupported version returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile(strings.Replace(allowingPolicy, "v1alpha1", "v2", 1))),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy is invalid",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:    "unavailable repository policy fetch after a missing one returns github_api_unavailable",
			payload: `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}}`,
			github: func(api *githubAPI) {
				readingPolicies(api, effectiveRepositoryA+`,`+effectiveRepositoryB, map[string]githubResponse{"repo-a": {status: http.StatusNotFound, body: responseBodyMarker}, "repo-b": {status: http.StatusServiceUnavailable, body: responseBodyMarker}})
			},
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"fetch repository policy: repositories[1]: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}},` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "unavailable repository policy fetch returns github_api_unavailable",
			github:       fetchingPolicy(githubResponse{status: http.StatusServiceUnavailable, body: responseBodyMarker}),
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"fetch repository policy: repositories[0]: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "unexpected repository policy fetch response returns internal_error",
			github:       fetchingPolicy(githubResponse{status: http.StatusUnauthorized, body: responseBodyMarker}),
			wantResponse: internalErrorResponse,
			wantAudit:    auditOpening + `"result":"internal_error","reason":"fetch repository policy: repositories[0]: internal failure: status 401, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// リポジトリポリシーによる認可拒否
		{
			name:         "repository policy without allowed callers returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile(noAllowedCallersPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy lists no allowed callers",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "permission beyond the permission limits of the repository policy returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile(readOnlyPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy has allowed callers matching all claim conditions, but permissions are not within the union of their permission limits",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy allowed caller unmatched in other claim conditions returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile(releaseOnlyPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy has an allowed caller matching the repository id and full name, but none matching all claim conditions",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy allowed caller matching only repository_id returns authorization_denied without its position",
			github:       fetchingPolicy(repositoryPolicyFile(idOnlyPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy has an allowed caller matching the repository id but not the repository full name",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy allowed caller matching only repository returns authorization_denied without its position",
			github:       fetchingPolicy(repositoryPolicyFile(nameOnlyPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy has an allowed caller matching the repository full name but not the repository id",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:         "repository policy allowed caller matching neither repository_id nor repository returns authorization_denied",
			github:       fetchingPolicy(repositoryPolicyFile(unrelatedPolicy)),
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy has no allowed caller matching the repository id or the repository full name",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},
		{
			name:    "repository policy denying the second repository returns authorization_denied with its position",
			payload: `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}}`,
			github: func(api *githubAPI) {
				readingPolicies(api, effectiveRepositoryA+`,`+effectiveRepositoryB, map[string]githubResponse{"repo-a": repositoryPolicyFile(allowingPolicy), "repo-b": repositoryPolicyFile(noAllowedCallersPolicy)})
			},
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[1]: repository policy lists no allowed callers",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}},` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// 保護対象の一覧とリポジトリポリシーの両方が当たる対象
		{
			// 保護対象の一覧で拒否する要求は、リポジトリポリシーを読まない。読めば、GitHub API の代わりのサーバーが limited の取得をテストの失敗にする
			name:         "protected repository denied by protected repositories returns authorization_denied before reading its repository policy",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/limited"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[1]: allowed callers match all claim conditions, but permissions are not within the union of their permission limits",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/limited"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:    "protected repository allowed only by protected repositories returns authorization_denied by its repository policy",
			payload: `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/allowed"],"permissions":{"contents":"write"}}`,
			github: func(api *githubAPI) {
				readingPolicies(api, `{"id":3007,"full_name":"allowed-owner/allowed","owner":{"id":583231}}`, map[string]githubResponse{"allowed": repositoryPolicyFile(noAllowedCallersPolicy)})
			},
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy lists no allowed callers",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/allowed"],"permissions":{"contents":"write"}},` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// 利用者に返すトークンの照合失敗
		{
			name:         "effective repository with an ID different from the repository whose policy was read returns issuance_verification_failed",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `"id":1000000001`, `"id":1000000099`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repositories[0] id does not match the repository whose repository policy was read, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationSucceeded + `}`,
		},

		// ポリシー読み取りトークンの失効の失敗
		{
			name: "policy read token revocation failure after a fetch failure adds the revocation failure to the reason",
			github: func(api *githubAPI) {
				fetchingPolicy(githubResponse{status: http.StatusServiceUnavailable, body: responseBodyMarker})(api)
				api.policyReadRevocation = http.StatusInternalServerError
			},
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"fetch repository policy: repositories[0]: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"; revocation returned status 500, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationFailed + `}`,
		},
		{
			name: "policy read token revocation failure after a policy read token verification failure adds the revocation failure to the reason",
			github: func(api *githubAPI) {
				api.policyReadIssuance = githubResponse{status: http.StatusCreated, body: strings.Replace(policyReadIssuanceOfRepositoryA, `"single_file_paths":["gates.yaml"]`, `"single_file_paths":["README.md"]`, 1)}
				api.policyReadRevocation = http.StatusInternalServerError
			},
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"issue policy read token: verification failure: single_file_paths are not only the repository policy path, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"; revocation returned status 500, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationFailed + `}`,
		},
		{
			name: "policy read token revocation failure before a repository policy denial does not add the revocation failure to the reason",
			github: func(api *githubAPI) {
				fetchingPolicy(repositoryPolicyFile(noAllowedCallersPolicy))(api)
				api.policyReadRevocation = http.StatusInternalServerError
			},
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0]: repository policy lists no allowed callers",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationFailed + `}`,
		},
		{
			name:         "policy read token revocation failure keeps success",
			github:       func(api *githubAPI) { api.policyReadRevocation = http.StatusInternalServerError },
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `,` + auditPolicyReadRevocationFailed + `}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, log := invoke(t, enforcedEnv, readingPolicyOfRepositoryA(tt))
			if got, want := canonical(t, response), canonical(t, tt.wantResponse); got != want {
				t.Errorf("response =\n%s\nwant\n%s", got, want)
			}
			// ログが監査記録の 1 行だけで、ほかのログがないことも確かめる
			line, ok := strings.CutSuffix(log, "\n")
			if !ok || strings.Contains(line, "\n") {
				t.Fatalf("log is not a single line:\n%s", log)
			}
			if got, want := canonical(t, line), canonical(t, tt.wantAudit); got != want {
				t.Errorf("audit record =\n%s\nwant\n%s", got, want)
			}
		})
	}
}

// readingPolicyOfRepositoryA は、s の GitHub API の応答の前に、repo-a のポリシー読み取りトークンを発行し、repo-a に allowingPolicy を返し、ポリシー読み取りトークンの失効に 204 を返す応答を置く。
func readingPolicyOfRepositoryA(s scene) scene {
	github := s.github
	s.github = func(api *githubAPI) {
		readingPolicies(api, effectiveRepositoryA, map[string]githubResponse{"repo-a": repositoryPolicyFile(allowingPolicy)})
		api.policyReadRevocation = http.StatusNoContent
		if github != nil {
			github(api)
		}
	}
	return s
}

// readingPolicies は、ポリシー読み取りトークンの実効対象を effective の要素に、リポジトリポリシーの取得の応答を policies にする。
func readingPolicies(api *githubAPI, effective string, policies map[string]githubResponse) {
	api.policyReadIssuance = githubResponse{status: http.StatusCreated, body: strings.Replace(policyReadIssuanceOfRepositoryA, effectiveRepositoryA, effective, 1)}
	api.policies = policies
}

// issuingPolicyReadToken は、ポリシー読み取りトークンの発行応答の本文を issuance に書き換える。
func issuingPolicyReadToken(issuance string) func(*githubAPI) {
	return func(api *githubAPI) {
		api.policyReadIssuance = githubResponse{status: http.StatusCreated, body: issuance}
	}
}

// fetchingPolicy は、repo-a のリポジトリポリシーの取得の応答を response に書き換える。
func fetchingPolicy(response githubResponse) func(*githubAPI) {
	return func(api *githubAPI) { api.policies = map[string]githubResponse{"repo-a": response} }
}
