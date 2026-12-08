package main

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestRuntimeEntry_Invoke_WithoutRepositoryPolicyEnforcement は、リポジトリポリシーを適用しないデプロイで、Payload と相関 ID から実際の部品を通して作る応答と監査記録を固定する。
// 構造を変える変更の前後で、外から見える振る舞いが変わらないことを確かめる基準である。
// 期待する値は、現行のコードで観測した値を Request and Response と Lambda Design の規定と照合して固定した。
func TestRuntimeEntry_Invoke_WithoutRepositoryPolicyEnforcement(t *testing.T) {
	tests := []scene{
		// 成功
		{
			name:         "one repository returns success",
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "two repositories return success in the order of the issuance response",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}}`,
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write"},"repository_selection":"selected","repositories":[{"id":1000000002,"full_name":"allowed-owner/repo-b","owner":{"id":583231}},{"id":1000000001,"full_name":"allowed-owner/repo-a","owner":{"id":583231}}]}`),
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-b","allowed-owner/repo-a"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","allowed-owner/repo-b"],"permissions":{"contents":"write"}},` + auditInstallation + `}`,
		},
		{
			name:         "protected repository allowing a claim condition with an exclamation mark returns success",
			claimsSet:    onExclaimedBranch(defaultClaimsSet),
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/exclaimed"],"permissions":{"contents":"write"}}`,
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write"},"repository_selection":"selected","repositories":[{"id":3008,"full_name":"allowed-owner/exclaimed","owner":{"id":583231}}]}`),
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/exclaimed"],"permissions":{"contents":"write"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + onExclaimedBranch(auditClaimsSet) + `,` + onExclaimedBranch(auditCaller) + `,"request":{"repositories":["allowed-owner/exclaimed"],"permissions":{"contents":"write"}},` + auditInstallation + `}`,
		},
		{
			name:         "issuance with metadata:read added returns success with metadata:read",
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write","metadata":"read"},"repository_selection":"selected","repositories":[{"id":1000000001,"full_name":"allowed-owner/repo-a","owner":{"id":583231}}]}`),
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write","metadata":"read"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "level lower than issuable permissions returns success",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"read"}}`,
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"read","metadata":"read"},"repository_selection":"selected","repositories":[{"id":1000000001,"full_name":"allowed-owner/repo-a","owner":{"id":583231}}]}`),
			wantResponse: `{"ok":true,"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"read","metadata":"read"},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`,
			wantAudit:    auditOpening + `"result":"success",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a"],"permissions":{"contents":"read"}},` + auditInstallation + `}`,
		},

		// 入力不正
		{
			name:         "unsupported version returns invalid_request",
			payload:      `{"version":2,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"}}`,
			wantResponse: invalidRequestResponse,
			wantAudit:    auditOpening + `"result":"invalid_request","reason":"invalid request: version must be the integer 1"}`,
		},
		{
			name:         "unknown field returns invalid_request without the field name",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"},"repository_selection":"all"}`,
			wantResponse: invalidRequestResponse,
			wantAudit:    auditOpening + `"result":"invalid_request","reason":"invalid request: payload has an unknown field"}`,
		},
		{
			name:         "empty repositories returns invalid_request",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":[],"permissions":{"contents":"write"}}`,
			wantResponse: invalidRequestResponse,
			wantAudit:    auditOpening + `"result":"invalid_request","reason":"invalid request: invalid repositories: must have 1 to 500 items"}`,
		},
		{
			name:         "repository without an owner returns invalid_request",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["repo-a"],"permissions":{"contents":"write"}}`,
			wantResponse: invalidRequestResponse,
			wantAudit:    auditOpening + `"result":"invalid_request","reason":"invalid request: invalid repositories: repositories[0]: invalid full name: must be in the form owner/repo"}`,
		},

		// 認証失敗
		{
			name:         "malformed JWT returns invalid_id_token without the claims set",
			payload:      `{"version":1,"id_token":"not-a-jwt","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"}}`,
			wantResponse: invalidIDTokenResponse,
			wantAudit:    auditOpening + `"result":"invalid_id_token","reason":"authentication failure: jwt must be a JWS compact serialization signed with RS256",` + auditRequest + `}`,
		},
		{
			name:         "expired JWT returns invalid_id_token with the claims set",
			claimsSet:    strings.Replace(defaultClaimsSet, `"exp":1793705028`, `"exp":1793704728`, 1),
			wantResponse: invalidIDTokenResponse,
			wantAudit:    auditOpening + `"result":"invalid_id_token","reason":"authentication failure: exp must be later than the current time",` + strings.Replace(auditClaimsSet, `"exp":1793705028`, `"exp":1793704728`, 1) + `,` + auditRequest + `}`,
		},
		{
			name:         "audience of another service returns invalid_id_token with the claims set",
			claimsSet:    strings.Replace(defaultClaimsSet, `"aud":"gates-test-audience"`, `"aud":"another-audience"`, 1),
			wantResponse: invalidIDTokenResponse,
			wantAudit:    auditOpening + `"result":"invalid_id_token","reason":"authentication failure: key selection, signature, issuer, audience, or time condition is not satisfied",` + strings.Replace(auditClaimsSet, `"aud":"gates-test-audience"`, `"aud":"another-audience"`, 1) + `,` + auditRequest + `}`,
		},

		// 一時的な障害
		{
			name:         "unavailable discovery returns identity_verification_unavailable",
			discovery:    respondStatus(http.StatusServiceUnavailable),
			wantResponse: identityVerificationUnavailableResponse,
			wantAudit:    auditOpening + `"result":"identity_verification_unavailable","reason":"retrieve discovery: transient failure: status 503",` + auditRequest + `}`,
		},
		{
			name:         "KMS throttling returns signing_unavailable",
			kms:          respondKMSError(http.StatusBadRequest, "ThrottlingException"),
			wantResponse: signingUnavailableResponse,
			wantAudit:    auditOpening + `"result":"signing_unavailable","reason":"transient failure: kms sign failed: code \"ThrottlingException\", status 400, request id \"0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `}`,
		},
		{
			name: "unavailable installation API returns github_api_unavailable",
			github: func(api *githubAPI) {
				api.installation = githubResponse{status: http.StatusServiceUnavailable, body: responseBodyMarker}
			},
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"resolve installation: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `}`,
		},
		{
			name: "unavailable issuance API returns github_api_unavailable",
			github: func(api *githubAPI) {
				api.issuance = githubResponse{status: http.StatusServiceUnavailable, body: responseBodyMarker}
			},
			wantResponse: githubAPIUnavailableResponse,
			wantAudit:    auditOpening + `"result":"github_api_unavailable","reason":"issue: transient failure: status 503, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},

		// 内部障害
		{
			name:         "disabled KMS key returns internal_error",
			kms:          respondKMSError(http.StatusBadRequest, "DisabledException"),
			wantResponse: internalErrorResponse,
			wantAudit:    auditOpening + `"result":"internal_error","reason":"internal failure: kms sign failed: code \"DisabledException\", status 400, request id \"0f1e2d3c-4b5a-6978-8796-a5b4c3d2e1f0\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `}`,
		},
		{
			name: "discovery that is not JSON returns internal_error",
			discovery: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, responseBodyMarker)
			},
			wantResponse: internalErrorResponse,
			wantAudit:    auditOpening + `"result":"internal_error","reason":"internal failure: discovery cannot be decoded",` + auditRequest + `}`,
		},

		// 認可拒否
		{
			name:         "caller of another owner returns authorization_denied",
			claimsSet:    strings.NewReplacer(`allowed-owner@583231`, `other-owner@999`, `"repository_owner_id":"583231"`, `"repository_owner_id":"999"`).Replace(defaultClaimsSet),
			wantResponse: authorizationDeniedResponse,
			wantAudit: auditOpening + `"result":"authorization_denied","reason":"authorization denied: caller owner id does not match allowed owner id",` +
				strings.NewReplacer(`allowed-owner@583231`, `other-owner@999`, `"repository_owner_id":"583231"`, `"repository_owner_id":"999"`).Replace(auditClaimsSet) + `,` +
				strings.Replace(auditCaller, `"owner_id":583231`, `"owner_id":999`, 1) + `,` + auditRequest + `}`,
		},
		{
			name:         "repository of another owner name returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","other-owner/repo-b"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[1] owner name does not match allowed owner name",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","other-owner/repo-b"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "permission outside allowed permissions returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"members":"read"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: permissions are not within allowed permissions",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a"],"permissions":{"members":"read"}}}`,
		},
		{
			name:         "permission beyond issuable permissions returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"issues":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: permissions are not within issuable permissions",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a"],"permissions":{"issues":"write"}}}`,
		},

		// 保護対象の認可拒否
		{
			name:         "protected repository without allowed callers returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a","allowed-owner/no-callers"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[1] matches protected repositories[0]: no allowed callers are listed",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/repo-a","allowed-owner/no-callers"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "permission beyond the permission limits of matching allowed callers returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/limited"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[1]: allowed callers match all claim conditions, but permissions are not within the union of their permission limits",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/limited"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "allowed caller unmatched in other claim conditions returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/release-only"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[2]: an allowed caller matches the repository id and full name, but none matches all claim conditions",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/release-only"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "allowed caller matching only repository_id returns authorization_denied with its position",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/id-only"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[3]: policy[0] matches the repository id but not the repository full name",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/id-only"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "allowed caller matching only repository returns authorization_denied with its position",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/name-only"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[4]: policy[0] matches the repository full name but not the repository id",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/name-only"],"permissions":{"contents":"write"}}}`,
		},
		{
			name:         "allowed caller matching neither repository_id nor repository returns authorization_denied",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/unrelated"],"permissions":{"contents":"write"}}`,
			wantResponse: authorizationDeniedResponse,
			wantAudit:    auditOpening + `"result":"authorization_denied","reason":"authorization denied: repositories[0] matches protected repositories[5]: no allowed caller matches the repository id or the repository full name",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/unrelated"],"permissions":{"contents":"write"}}}`,
		},

		// Installation 利用不可
		{
			name: "installation not found returns installation_unavailable",
			github: func(api *githubAPI) {
				api.installation = githubResponse{status: http.StatusNotFound, body: responseBodyMarker}
			},
			wantResponse: installationUnavailableResponse,
			wantAudit:    auditOpening + `"result":"installation_unavailable","reason":"resolve installation: installation unavailable: status 404, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `}`,
		},
		{
			name: "suspended installation returns installation_unavailable with the installation",
			github: func(api *githubAPI) {
				api.installation = githubResponse{status: http.StatusOK, body: `{"id":12345678,"account":{"id":583231},"suspended_at":"2026-11-01T00:00:00Z"}`}
			},
			wantResponse: installationUnavailableResponse,
			wantAudit:    auditOpening + `"result":"installation_unavailable","reason":"installation unavailable: installation is suspended",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name: "installation of another owner ID returns installation_unavailable with the installation",
			github: func(api *githubAPI) {
				api.installation = githubResponse{status: http.StatusOK, body: `{"id":12345678,"account":{"id":999},"suspended_at":null}`}
			},
			wantResponse: installationUnavailableResponse,
			wantAudit:    auditOpening + `"result":"installation_unavailable","reason":"installation unavailable: installation owner id does not match allowed owner id",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,"installation":{"id":12345678,"owner_id":999}}`,
		},

		// GitHub 発行拒否
		{
			name: "issuance API 422 returns github_issuance_rejected",
			github: func(api *githubAPI) {
				api.issuance = githubResponse{status: http.StatusUnprocessableEntity, body: responseBodyMarker}
			},
			wantResponse: githubIssuanceRejectedResponse,
			wantAudit:    auditOpening + `"result":"github_issuance_rejected","reason":"issue: github issuance rejected: status 422, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},

		// 照合失敗
		{
			name:         "effective repository different from the request returns issuance_verification_failed and revokes the token",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `allowed-owner/repo-a`, `allowed-owner/repo-z`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repositories[0] full_name does not match token grant, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name: "revocation failure keeps issuance_verification_failed and adds the revocation failure to the reason",
			github: func(api *githubAPI) {
				api.issuance = githubResponse{status: http.StatusCreated, body: strings.Replace(issuanceOfRepositoryA, `allowed-owner/repo-a`, `allowed-owner/repo-z`, 1)}
				api.revocation = http.StatusInternalServerError
			},
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repositories[0] full_name does not match token grant, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"; revocation returned status 500, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"failed",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "effective permissions different from the request returns issuance_verification_failed",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `"contents":"write"`, `"contents":"read"`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: permissions do not equal token grant permissions except implied permissions, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "repository_selection all returns issuance_verification_failed",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `"selected"`, `"all"`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repository_selection is not selected, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "effective repository with the ID of a renamed protected repository returns issuance_verification_failed",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/renamed-repo"],"permissions":{"contents":"write"}}`,
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write"},"repository_selection":"selected","repositories":[{"id":3007,"full_name":"allowed-owner/renamed-repo","owner":{"id":583231}}]}`),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repositories[0]: protected repositories[6] matches the repository id but not the repository name, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/renamed-repo"],"permissions":{"contents":"write"}},` + auditInstallation + `}`,
		},
		{
			name:         "effective repository with the name of a recreated protected repository returns issuance_verification_failed",
			payload:      `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/allowed"],"permissions":{"contents":"write"}}`,
			github:       issuing(`{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write"},"repository_selection":"selected","repositories":[{"id":4999,"full_name":"allowed-owner/allowed","owner":{"id":583231}}]}`),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: repositories[0]: protected repositories[6] matches the repository name but not the repository id, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,"request":{"repositories":["allowed-owner/allowed"],"permissions":{"contents":"write"}},` + auditInstallation + `}`,
		},
		{
			name:         "unreadable permissions returns issuance_verification_failed and revokes the token",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `{"contents":"write"}`, `"contents:write"`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: permissions are unreadable, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"succeeded",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
		{
			name:         "unreadable token returns issuance_verification_failed without revocation",
			github:       issuing(strings.Replace(issuanceOfRepositoryA, `"token":"ghs_issued-token-marker"`, `"token":""`, 1)),
			wantResponse: issuanceVerificationFailedResponse,
			wantAudit:    auditOpening + `"result":"issuance_verification_failed","reason":"verification failure: token is unreadable, github request id \"E7A1:3B2C:1D4E5F:2A3B4C:6789ABCD\"","revocation":"not_attempted",` + auditClaimsSet + `,` + auditCaller + `,` + auditRequest + `,` + auditInstallation + `}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, log := invoke(t, notEnforcedEnv, tt)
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

func respondStatus(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBodyMarker)
	}
}
