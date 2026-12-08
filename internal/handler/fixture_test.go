package handler

import (
	"context"
	"crypto/x509"
	"encoding/json/v2"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/request"
	"github.com/tmknom/gates/internal/tokenissuer"
)

const (
	allowedOwnerID   = 583231
	allowedOwnerName = "allowed-owner"
	installationID   = 12345678

	// tokenMarker は、記録した発行応答のトークンで、成功応答に値がそのまま入ることを確かめる目印である。
	tokenMarker = "ghs_token-marker" //nolint:gosec // 資格情報ではなく、値を確かめるための目印である
	// oidcJWTMarker は、Payload の GATES 用 OIDC JWT で、応答と監査記録に現れないことを確かめる目印である。
	oidcJWTMarker = "id-token-header.id-token-payload.id-token-signature"
	// claimsSetMarker は、署名検証済みの Claims Set の Claim の値で、監査記録にだけ現れ、応答に現れないことを確かめる目印である。
	claimsSetMarker = "claims-set-marker"
	// policyReadTokenMarker は、ポリシー読み取りトークンで、応答と監査記録に現れないことを確かめる目印である。
	policyReadTokenMarker = "ghs_policy-read-token-marker" //nolint:gosec // 資格情報ではなく、値を確かめるための目印である
	// repositoryPolicyMarker、allowedCallerNameMarker、allowedCallerIDMarker は、リポジトリポリシーの内容で、応答と監査記録に現れないことを確かめる目印である。
	repositoryPolicyMarker  = "repository-policy-marker"
	allowedCallerNameMarker = "allowed-caller-marker"
	allowedCallerIDMarker   = "987654321098"
	// claimConditionNameMarker と claimConditionValueMarker は、リポジトリポリシーと保護対象の一覧の Claim の条件の名前と値で、JWT の Claims Set にない。応答と監査記録に現れないことを確かめる目印である。
	claimConditionNameMarker  = "claim_condition_name_marker"
	claimConditionValueMarker = "claim-condition-value-marker"
)

// lambdaRequestID は、Lambda の request ID の形をした相関 ID である。
const lambdaRequestID = "c6af9ac6-7b61-11e6-9a41-93e8deadbeef"

// now は、記録した発行応答の有効期限の 1 時間前である。
var now = time.Date(2026, 11, 3, 11, 18, 48, 0, time.UTC)

// recordedIssuance は、調査記録の発行応答の形を、ケースごとに書き換えられる形で返す。
// 実効対象は要求と異なる順序で、一方は要求と大文字小文字だけが異なる表記にする。
func recordedIssuance() map[string]any {
	return map[string]any{
		"token":                tokenMarker,
		"expires_at":           "2026-11-03T12:18:48Z",
		"permissions":          map[string]any{"contents": "read", "metadata": "read"},
		"repository_selection": "selected",
		"repositories": []any{
			map[string]any{"id": 1234567890, "full_name": allowedOwnerName + "/example-repo", "owner": map[string]any{"id": allowedOwnerID}},
			map[string]any{"id": 1234567891, "full_name": allowedOwnerName + "/repo-b", "owner": map[string]any{"id": allowedOwnerID}},
		},
	}
}

// issueInstallationAccessToken は、返却可能な発行結果を Token Issuer の照合からしか作れないため、GitHub API の代わりのサーバーに対して Token Issuer を呼ぶ。
func issueInstallationAccessToken(t *testing.T, issuance map[string]any, revocationStatus int) (tokenissuer.ReturnableIssuanceResult, error) {
	t.Helper()
	returnable, _, err := newTokenIssuer(t, issuance, revocationStatus).IssueInstallationAccessToken(t.Context(), notEnforcedAuthorization{t: t})
	return returnable, err
}

// notEnforcedAuthorization は、リポジトリポリシーを適用しないデプロイの Authorization で、Handler を通さずに Token Issuer を呼ぶテストが使う。
type notEnforcedAuthorization struct {
	t *testing.T
}

func (a notEnforcedAuthorization) GrantPolicyRead(authz.Installation) (authz.PolicyReadGrant, error) {
	a.t.Error("GrantPolicyRead was called without repository policy enforcement")
	return authz.PolicyReadGrant{}, nil
}

func (a notEnforcedAuthorization) GrantWithRepositoryPolicies(authz.Installation, []repositorypolicy.FetchResult) (authz.TokenGrant, error) {
	a.t.Error("GrantWithRepositoryPolicies was called without repository policy enforcement")
	return authz.TokenGrant{}, nil
}

func (a notEnforcedAuthorization) Grant(installation authz.Installation) (authz.TokenGrant, error) {
	return authz.Grant(authz.NewAuthenticatedTokenRequest(caller.NewAuthenticated(verifiedCaller(a.t), callerClaimsSet(a.t).StringClaims()), tokenRequest(a.t)), authz.NewConfig(allowedOwner(a.t), mustNewIssuablePermissions(a.t, "contents:read"), noProtectedRepositories(a.t), authz.RepositoryPolicyNotEnforced), installation)
}

// signerStub は KMS Signer のテストダブルである。
type signerStub struct{}

func (signerStub) Sign(context.Context) (github.AppJWT, error) {
	return github.NewAppJWT("app-jwt"), nil
}

// newTokenIssuer は、GitHub API の代わりのサーバーに接続する Token Issuer を作る。
// サーバーは許可オーナーの停止していない Installation を返し、issuance を発行応答として返し、失効の要求に revocationStatus で応答する。
func newTokenIssuer(t *testing.T, issuance map[string]any, revocationStatus int) *tokenissuer.TokenIssuer {
	t.Helper()
	tokenIssuer, _ := newTokenIssuerRecordingIssuance(t, noProtectedRepositories(t), issuance, revocationStatus)
	return tokenIssuer
}

// newTokenIssuerRecordingIssuance は、newTokenIssuer と同じ Token Issuer を、保護対象の一覧を指定して作り、発行 API が受け取った本文の記録を返す。
// サーバーのハンドラは別の goroutine で動くため、記録を atomic.Pointer で持つ。
func newTokenIssuerRecordingIssuance(t *testing.T, protectedRepositories protected.Repositories, issuance map[string]any, revocationStatus int) (*tokenissuer.TokenIssuer, *atomic.Pointer[[]byte]) {
	t.Helper()
	var issuanceBody atomic.Pointer[[]byte]
	respondIssuance := respond(t, http.StatusCreated, issuance)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/"+allowedOwnerName+"/installation", respond(t, http.StatusOK, map[string]any{"id": installationID, "account": map[string]any{"id": allowedOwnerID}, "suspended_at": nil}))
	mux.HandleFunc("POST /app/installations/12345678/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the issuance request body returned error: %v", err)
		}
		issuanceBody.Store(&b)
		respondIssuance(w, r)
	})
	mux.HandleFunc("DELETE /installation/token", respond(t, revocationStatus, nil))
	client := newGitHubClient(t, mux)
	return tokenissuer.NewTokenIssuer(signerStub{}, client, authz.NewConfig(allowedOwner(t), mustNewIssuablePermissions(t, "contents:read"), protectedRepositories, authz.RepositoryPolicyNotEnforced), func() time.Time { return now }), &issuanceBody
}

// callerClaimsSet は、verifiedCaller を確定した JWT の署名検証済みの Claims Set である。値が数値の exp を持つ。
func callerClaimsSet(t *testing.T) claimsset.SignatureVerified {
	t.Helper()
	return claimsSetOf(t, `{"repository_id":"1234567890","repository":"`+allowedOwnerName+`/example-repo","ref":"refs/heads/main","exp":1700000300}`)
}

// claimsSetOf は、payload の JSON オブジェクトから署名検証済みの Claims Set を作る。
func claimsSetOf(t *testing.T, payload string) claimsset.SignatureVerified {
	t.Helper()
	c, err := claimsset.NewSignatureVerified([]byte(payload))
	if err != nil {
		t.Fatalf("NewSignatureVerified returned error: %v", err)
	}
	return c
}

// newGitHubClient は、mux で応答するサーバーに接続する GitHub Client を作る。
func newGitHubClient(t *testing.T, mux *http.ServeMux) *github.Client {
	t.Helper()
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	apiHost, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	rootCAs := x509.NewCertPool()
	rootCAs.AddCert(server.Certificate())
	return github.NewClient(github.WithAPIHost(apiHost), github.WithRootCAs(rootCAs))
}

func respond(t *testing.T, status int, body any) http.HandlerFunc {
	t.Helper()
	var b []byte
	if body != nil {
		b = marshal(t, body)
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(b)
	}
}

func marshal(t *testing.T, value any) []byte {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
	return b
}

func allowedOwner(t *testing.T) authz.AllowedOwner {
	t.Helper()
	owner, err := authz.NewAllowedOwner(allowedOwnerID, allowedOwnerName, authz.OwnerTypeUser)
	if err != nil {
		t.Fatalf("NewAllowedOwner returned error: %v", err)
	}
	return owner
}

func mustNewIssuablePermissions(t *testing.T, notations ...string) permission.IssuablePermissions {
	t.Helper()
	p, err := permission.NewIssuablePermissions(notations)
	if err != nil {
		t.Fatalf("NewIssuablePermissions(%v) returned error: %v", notations, err)
	}
	return p
}

func mustReadProtectedRepositories(t *testing.T, document string) protected.Repositories {
	t.Helper()
	r, err := policydocument.ReadProtectedRepositories(document)
	if err != nil {
		t.Fatalf("ReadProtectedRepositories returned error: %v", err)
	}
	return r
}

// noProtectedRepositories は、保護対象のない一覧である。保護対象のない一覧のデプロイで、既存の要求の結果が変わらないことを確かめるため、既定にする。
func noProtectedRepositories(t *testing.T) protected.Repositories {
	t.Helper()
	return mustReadProtectedRepositories(t, "repositories: []\n")
}

func verifiedCaller(t *testing.T) caller.Caller {
	t.Helper()
	return callerOf(t, allowedOwnerID)
}

func callerOf(t *testing.T, ownerID int64) caller.Caller {
	t.Helper()
	c, err := caller.NewCaller(ownerID, 1234567890, 4004, 1, caller.WorkflowTriggerAttributes{})
	if err != nil {
		t.Fatalf("NewCaller returned error: %v", err)
	}
	return c
}

// validPayload は、記録した発行応答の実効対象と一致する対象を要求する Payload である。
func validPayload(t *testing.T) []byte {
	t.Helper()
	return marshal(t, map[string]any{
		"version":      1,
		"id_token":     oidcJWTMarker,
		"repositories": []string{allowedOwnerName + "/repo-b", allowedOwnerName + "/Example-Repo"},
		"permissions":  map[string]string{"contents": "read"},
	})
}

func tokenRequest(t *testing.T) request.TokenRequest {
	t.Helper()
	_, req, err := request.Validate(validPayload(t))
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	return req
}

func decodeResponse(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal(b, &decoded); err != nil {
		t.Fatalf("response %s is not a JSON object: %v", b, err)
	}
	return decoded
}

func assertKeys(t *testing.T, name string, object map[string]any, want ...string) {
	t.Helper()
	if got := slices.Sorted(maps.Keys(object)); !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Errorf("%s keys = %q, want %q", name, got, want)
	}
}

func installation(t *testing.T, installationOwnerID int64, suspended bool) *authz.Installation {
	t.Helper()
	inst, unmet, ok := authz.NewInstallation(installationID, installationOwnerID, suspended)
	if !ok {
		t.Fatalf("NewInstallation returned %v", unmet)
	}
	return &inst
}
