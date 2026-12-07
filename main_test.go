package main

import (
	"bytes"
	"cmp"
	"crypto/x509"
	"encoding/json/jsontext"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/aws/aws-sdk-go-v2/aws"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"

	"github.com/tmknom/gates/internal/authn"
	"github.com/tmknom/gates/internal/config"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/handler"
	"github.com/tmknom/gates/internal/signer"
	"github.com/tmknom/gates/internal/tokenissuer"
)

const (
	allowedOwnerName = "allowed-owner"
	lambdaRequestID  = "c6af9ac6-7b61-11e6-9a41-93e8deadbeef"
	// responseBodyMarker は、外部の失敗の応答の本文である。応答と監査記録に現れないことは、期待する値との一致が確かめる。
	responseBodyMarker = "response-body-marker"
	// idTokenPlaceholder は、Payload の雛形で、署名した GATES 用 OIDC JWT を置く位置を示す。
	idTokenPlaceholder = "ID_TOKEN"
)

// now は、テストの時計である。発行応答の有効期限の 1 時間前で、GATES 用 OIDC JWT の iat の 30 秒後である。
var now = time.Unix(1793704728, 0).UTC()

// protectedRepositories は、許可 Caller の判定結果の区分ごとに、Caller がその区分に当たる保護対象を並べた一覧である。
// 最後の allowed は Caller を許し、保護対象との食い違いによる照合失敗の場面が使う。
const protectedRepositories = `repositories:
  - repository:
      id: "3001"
      name: no-callers
    policy: []
  - repository:
      id: "3002"
      name: limited
    policy:
      - claims:
          repository_id: "1234567890"
          repository: allowed-owner/caller-repo
        permissions:
          contents: read
  - repository:
      id: "3003"
      name: release-only
    policy:
      - claims:
          repository_id: "1234567890"
          repository: allowed-owner/caller-repo
          ref: refs/heads/release
        permissions:
          contents: write
  - repository:
      id: "3004"
      name: id-only
    policy:
      - claims:
          repository_id: "1234567890"
          repository: allowed-owner/old-caller-repo
        permissions:
          contents: write
  - repository:
      id: "3005"
      name: name-only
    policy:
      - claims:
          repository_id: "999"
          repository: allowed-owner/caller-repo
        permissions:
          contents: write
  - repository:
      id: "3006"
      name: unrelated
    policy:
      - claims:
          repository_id: "999"
          repository: allowed-owner/other-repo
        permissions:
          contents: write
  - repository:
      id: "3007"
      name: allowed
    policy:
      - claims:
          repository_id: "1234567890"
          repository: allowed-owner/caller-repo
        permissions:
          contents: write
`

// notEnforcedEnv は、リポジトリポリシーを適用しないデプロイの環境変数である。
var notEnforcedEnv = map[string]string{
	"GATES_ALLOWED_OWNER_ID":              "583231",
	"GATES_ALLOWED_OWNER_NAME":            allowedOwnerName,
	"GATES_ALLOWED_OWNER_TYPE":            "User",
	"GATES_GITHUB_APP_CLIENT_ID":          "Iv23liExample",
	"GATES_AUDIENCE":                      "gates-test-audience",
	"GATES_KMS_KEY_ARN":                   "arn:aws:kms:ap-northeast-1:123456789012:key/11111111-2222-3333-4444-555555555555",
	"GATES_ISSUABLE_PERMISSIONS":          "contents:write,issues:read",
	"GATES_PROTECTED_REPOSITORIES":        protectedRepositories,
	"GATES_REPOSITORY_POLICY_ENFORCEMENT": "false",
}

// defaultClaimsSet は、許可オーナーの Caller の GATES 用 OIDC JWT の Payload の雛形である。
const defaultClaimsSet = `{"iss":"ISSUER","aud":"gates-test-audience","exp":1793705028,"iat":1793704698,"nbf":1793704398,"jti":"example-jti","sub":"repo:allowed-owner@583231/caller-repo@1234567890:ref:refs/heads/main","repository":"allowed-owner/caller-repo","repository_owner":"allowed-owner","repository_owner_id":"583231","repository_id":"1234567890","run_id":"4004","run_attempt":"1","actor":"octocat","actor_id":"583231","event_name":"push","ref":"refs/heads/main","sha":"ffac537e6cbbf934b08745a378932722df287a53","workflow_ref":"allowed-owner/caller-repo/.github/workflows/ci.yml@refs/heads/main","job_workflow_ref":"allowed-owner/caller-repo/.github/workflows/ci.yml@refs/heads/main"}`

// defaultPayload は、Payload の雛形である。
const defaultPayload = `{"version":1,"id_token":"ID_TOKEN","repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"}}`

const (
	installation          = `{"id":12345678,"account":{"id":583231},"suspended_at":null}`
	issuanceOfRepositoryA = `{"token":"ghs_issued-token-marker","expires_at":"2026-11-03T12:18:48Z","permissions":{"contents":"write"},"repository_selection":"selected","repositories":[{"id":1000000001,"full_name":"allowed-owner/repo-a","owner":{"id":583231}}]}`
)

// 期待する失敗の応答で、エラーコードごとに固定の message を持つ。
const (
	invalidRequestResponse                  = `{"ok":false,"error":{"code":"invalid_request","message":"The request payload is invalid."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	invalidIDTokenResponse                  = `{"ok":false,"error":{"code":"invalid_id_token","message":"The ID token is not accepted."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}` //nolint:gosec // 資格情報ではなく、invalid_id_token の失敗の応答である
	authorizationDeniedResponse             = `{"ok":false,"error":{"code":"authorization_denied","message":"The requested token is not permitted."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	identityVerificationUnavailableResponse = `{"ok":false,"error":{"code":"identity_verification_unavailable","message":"Identity verification is temporarily unavailable. Retry later."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	signingUnavailableResponse              = `{"ok":false,"error":{"code":"signing_unavailable","message":"Signing is temporarily unavailable. Retry later."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	installationUnavailableResponse         = `{"ok":false,"error":{"code":"installation_unavailable","message":"The GitHub App installation is not available for issuance."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	githubAPIUnavailableResponse            = `{"ok":false,"error":{"code":"github_api_unavailable","message":"The GitHub API is temporarily unavailable. Retry later."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	githubIssuanceRejectedResponse          = `{"ok":false,"error":{"code":"github_issuance_rejected","message":"GitHub rejected the token issuance."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	issuanceVerificationFailedResponse      = `{"ok":false,"error":{"code":"issuance_verification_failed","message":"The issued token did not pass verification and was not returned."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
	internalErrorResponse                   = `{"ok":false,"error":{"code":"internal_error","message":"An internal error occurred."},"request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef"}`
)

// 期待する監査記録の部分で、多くの場面に共通する。
const (
	auditOpening = `{"level":"INFO","msg":"audit record","request_id":"c6af9ac6-7b61-11e6-9a41-93e8deadbeef",`
	// auditClaimsSet は、defaultClaimsSet の署名検証済みの Claims Set である
	auditClaimsSet = `"claims_set":` + defaultClaimsSet
	auditCaller    = `"caller":{"owner_id":583231,"repository_id":1234567890,"run_id":4004,"run_attempt":1,"actor":"octocat","actor_id":"583231","event_name":"push","ref":"refs/heads/main","sha":"ffac537e6cbbf934b08745a378932722df287a53","workflow_ref":"allowed-owner/caller-repo/.github/workflows/ci.yml@refs/heads/main","job_workflow_ref":"allowed-owner/caller-repo/.github/workflows/ci.yml@refs/heads/main"}`
	// auditRequest は、defaultPayload の発行要求である
	auditRequest      = `"request":{"repositories":["allowed-owner/repo-a"],"permissions":{"contents":"write"}}`
	auditInstallation = `"installation":{"id":12345678,"owner_id":583231}`
)

// scene は、外部の応答と Payload を決めた一回の Invoke と、その応答と監査記録の期待する値である。
type scene struct {
	name string
	// claimsSet と payload は雛形で、空なら defaultClaimsSet と defaultPayload を使う
	claimsSet string
	payload   string
	// discovery と kms が nil なら、それぞれ正当な Discovery と署名を返す
	discovery http.HandlerFunc
	kms       http.HandlerFunc
	// github は、Installation を返し、issuanceOfRepositoryA を発行応答に返し、失効に 204 を返す応答を書き換える
	github func(api *githubAPI)

	wantResponse string
	// wantAudit は、time を除いた監査記録の行で、Issuer の URL を issuerPlaceholder で表す
	wantAudit string
}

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
			response, log := invoke(t, tt)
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

// invoke は、scene の外部の応答で部品を組み立て、相関 ID と Payload で Invoke を呼ぶ。
// 応答と、time を除いて Issuer の URL を issuerPlaceholder に戻したログを返す。
func invoke(t *testing.T, s scene) (response, log string) {
	t.Helper()
	issuer := newIssuerStub(t, s.discovery)
	api := githubAPI{
		installation: githubResponse{status: http.StatusOK, body: installation},
		issuance:     githubResponse{status: http.StatusCreated, body: issuanceOfRepositoryA},
		revocation:   http.StatusNoContent,
	}
	if s.github != nil {
		s.github(&api)
	}
	kms := s.kms
	if kms == nil {
		kms = respondKMSSignature
	}
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{ReplaceAttr: withoutTime}))
	entry := newTestRuntimeEntry(t, issuer, newKMSConfig(t, kms), newGitHubClient(t, api), logger)

	payload := strings.ReplaceAll(cmp.Or(s.payload, defaultPayload), idTokenPlaceholder, issuer.token(t, cmp.Or(s.claimsSet, defaultClaimsSet)))
	ctx := lambdacontext.NewContext(t.Context(), &lambdacontext.LambdaContext{AwsRequestID: lambdaRequestID})
	got, err := entry.Invoke(ctx, []byte(payload))
	if err != nil {
		t.Fatalf("Invoke returned error: %v", err)
	}
	return string(got), strings.ReplaceAll(logs.String(), issuer.url(), issuerPlaceholder)
}

// newTestRuntimeEntry は、newRuntimeEntry と同じ順で実際の部品を組み立て、Issuer、KMS、GitHub API の接続先と、時計と、ログの出力先だけを差し替える。
// Issuer はテスト用のサーバーの URL で、固定設定の Issuer と異なる。
func newTestRuntimeEntry(t *testing.T, issuer *issuerStub, kmsConfig aws.Config, githubClient *github.Client, log *slog.Logger) runtimeEntry {
	t.Helper()
	clock := func() time.Time { return now }
	cfg, err := config.Load(func(key string) (string, bool) {
		value, ok := notEnforcedEnv[key]
		return value, ok
	})
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	verifier, err := authn.NewVerifier(issuer.url(), cfg.Audience(), clock, log, authn.WithRootCAs(issuer.rootCAs()))
	if err != nil {
		t.Fatalf("NewVerifier returned error: %v", err)
	}
	kmsSigner, err := signer.NewSigner(cfg.ClientID(), cfg.KMSKeyARN(), signer.NewKMSClient(kmsConfig), clock)
	if err != nil {
		t.Fatalf("NewSigner returned error: %v", err)
	}
	tokenIssuer := tokenissuer.NewTokenIssuer(kmsSigner, githubClient, cfg.AllowedOwner(), cfg.ProtectedRepositories(), cfg.RepositoryPolicyEnforcement(), clock)
	return runtimeEntry{handler: handler.NewHandler(verifier, tokenIssuer, cfg.AllowedOwner(), cfg.IssuablePermissions(), cfg.ProtectedRepositories(), cfg.RepositoryPolicyEnforcement(), log)}
}

// newKMSConfig は、respond で応答する KMS の代わりの TLS のテスト用サーバーに接続する AWS SDK の設定を作る。
// LoadDefaultConfig が読み込む設定と同じく HTTP クライアントを BuildableClient にし、サーバーの証明書の信頼だけを重ねる。
func newKMSConfig(t *testing.T, respond http.HandlerFunc) aws.Config {
	t.Helper()
	server := httptest.NewTLSServer(respond)
	t.Cleanup(server.Close)
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(server.Certificate())
	return aws.Config{
		Region:       "ap-northeast-1",
		Credentials:  aws.AnonymousCredentials{},
		BaseEndpoint: aws.String(server.URL),
		HTTPClient: awshttp.NewBuildableClient().WithTransportOptions(func(transport *http.Transport) {
			transport.TLSClientConfig.RootCAs = rootCAs
		}),
	}
}

func respondStatus(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, responseBodyMarker)
	}
}

// issuing は、発行応答の本文を issuance に書き換える。
func issuing(issuance string) func(*githubAPI) {
	return func(api *githubAPI) { api.issuance = githubResponse{status: http.StatusCreated, body: issuance} }
}

// canonical は、JSON の文字列を RFC 8785 の正規形にする。
// 応答の permissions と監査記録の request.permissions は map から符号化され、メンバーの順序が実行ごとに変わる。
// 仕様はオブジェクトのメンバーの順序を定めないため、順序だけを揃え、名前と値は文字列として比べる。
func canonical(t *testing.T, s string) string {
	t.Helper()
	v := jsontext.Value(s)
	if err := v.Canonicalize(); err != nil {
		t.Fatalf("Canonicalize returned error for %s: %v", s, err)
	}
	return string(v)
}

// withoutTime は、ログの時刻を除く。slog が実時間を書き、監査記録の時刻は期待する値に固定できないためである。
func withoutTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}
