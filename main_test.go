package main

import (
	"bytes"
	"cmp"
	"crypto/x509"
	"encoding/json/jsontext"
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

// invoke は、環境変数 env の固定設定と scene の外部の応答で部品を組み立て、相関 ID と Payload で Invoke を呼ぶ。
// 応答と、time を除いて Issuer の URL を issuerPlaceholder に戻したログを返す。
func invoke(t *testing.T, env map[string]string, s scene) (response, log string) {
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
	entry := newTestRuntimeEntry(t, env, issuer, newKMSConfig(t, kms), newGitHubClient(t, api), logger)

	payload := strings.ReplaceAll(cmp.Or(s.payload, defaultPayload), idTokenPlaceholder, issuer.token(t, cmp.Or(s.claimsSet, defaultClaimsSet)))
	ctx := lambdacontext.NewContext(t.Context(), &lambdacontext.LambdaContext{AwsRequestID: lambdaRequestID})
	got, err := entry.Invoke(ctx, []byte(payload))
	if err != nil {
		t.Fatalf("Invoke returned error: %v", err)
	}
	return string(got), strings.ReplaceAll(logs.String(), issuer.url(), issuerPlaceholder)
}

// newTestRuntimeEntry は、環境変数 env の固定設定で、newRuntimeEntry と同じ順で実際の部品を組み立て、Issuer、KMS、GitHub API の接続先と、時計と、ログの出力先だけを差し替える。
// Issuer はテスト用のサーバーの URL で、固定設定の Issuer と異なる。
func newTestRuntimeEntry(t *testing.T, env map[string]string, issuer *issuerStub, kmsConfig aws.Config, githubClient *github.Client, log *slog.Logger) runtimeEntry {
	t.Helper()
	clock := func() time.Time { return now }
	cfg, err := config.Load(func(key string) (string, bool) {
		value, ok := env[key]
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
