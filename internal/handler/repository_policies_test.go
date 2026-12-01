package handler

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/protected"
	"github.com/tmknom/gates/internal/revocation"
	"github.com/tmknom/gates/internal/tokenissuer"
)

// enforcedGitHub は、リポジトリポリシーを適用するデプロイの Token Issuer が呼ぶ GitHub API の代わりのサーバーの応答である。
// 発行の経路は、要求の本文が single_file の権限を含めばポリシー読み取りトークンの発行、含まなければ利用者に返すトークンの発行として応答する。
type enforcedGitHub struct {
	policyReadIssuance map[string]any
	issuance           map[string]any
	// policies は、リポジトリ名を小文字にした値から、Contents API の応答への対応である
	policies map[string]http.HandlerFunc
}

// 事前認可が件数の上限で拒否し、KMS と GitHub API を呼ぶ Token Issuer に進まないことを確かめる。
//
//trace:checks AC-AUTHZ-017 AC-ISSUANCE-011
func TestHandle_RepositoryCountOverLimitUnderEnforcementDoesNotCallTokenIssuer(t *testing.T) {
	tokenIssuer := &tokenIssuerStub{}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, payloadOfRepositories(t, 11))

	record := inv.assertFailed(t, "authorization_denied")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if reason, _ := record["reason"].(string); !strings.Contains(reason, "repositories count exceeds the limit under repository policy enforcement") {
		t.Errorf("reason = %q, want the repository count limit", reason)
	}
	if tokenIssuer.calls != 0 {
		t.Errorf("Token Issuer calls = %d, want 0", tokenIssuer.calls)
	}
}

func TestHandle_RepositoryCountOverLimitWithoutEnforcementCallsTokenIssuer(t *testing.T) {
	tokenIssuer := &tokenIssuerStub{err: github.ErrTransientFailure}

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, payloadOfRepositories(t, 11))

	inv.assertFailed(t, "github_api_unavailable")
	if tokenIssuer.calls != 1 {
		t.Errorf("Token Issuer calls = %d, want 1", tokenIssuer.calls)
	}
}

//trace:checks AC-AUTHZ-014 AC-ISSUANCE-011
func TestHandle_IssuesTokenAllowedByRepositoryPolicies(t *testing.T) {
	tokenIssuer, _ := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	if inv.response["ok"] != true || inv.response["token"] != tokenMarker {
		t.Fatalf("response = %v, want the success response with the token to return", inv.response)
	}
	record := inv.auditRecord(t)
	assertKeys(t, "audit record", record, auditKeys("claims_set", "caller", "request", "installation", "policy_read_revocation")...)
	if record["policy_read_revocation"] != "succeeded" {
		t.Errorf("policy_read_revocation = %v, want succeeded", record["policy_read_revocation"])
	}
}

// リポジトリポリシーが許す対象を混ぜても全体を拒否し、利用者に返すトークンの発行 API を呼ばないことを確かめる。
//
//trace:checks AC-AUTHZ-014 AC-ISSUANCE-011
func TestHandle_RepositoryPolicyDenialIssuesNoToken(t *testing.T) {
	tokenIssuer, issuanceBody := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, denyingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "claims_set", "caller", "installation", "policy_read_revocation")...)
	// 拒否の理由の区別と文言は repositorypolicy が検証する。ここでは拒否した対象の位置とリポジトリポリシーによる拒否であることを確かめる
	if reason, want := fmt.Sprint(record["reason"]), "authorization denied: repositories[1]: repository policy "; !strings.HasPrefix(reason, want) {
		t.Errorf("reason = %q, want it to start with %q", reason, want)
	}
	if record["policy_read_revocation"] != "succeeded" {
		t.Errorf("policy_read_revocation = %v, want succeeded", record["policy_read_revocation"])
	}
	if body := issuanceBody.Load(); body != nil {
		t.Errorf("the token to return was issued with %s, want no issuance", *body)
	}
}

//trace:checks AC-AUTHZ-015
func TestHandle_MissingRepositoryPolicyIssuesNoToken(t *testing.T) {
	tokenIssuer, issuanceBody := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": respond(t, http.StatusNotFound, map[string]any{"message": "Not Found"}), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	if reason, want := fmt.Sprint(record["reason"]), "authorization denied: repositories[0]: repository policy "; !strings.HasPrefix(reason, want) {
		t.Errorf("reason = %q, want it to start with %q", reason, want)
	}
	if body := issuanceBody.Load(); body != nil {
		t.Errorf("the token to return was issued with %s, want no issuance", *body)
	}
}

// 保護対象の一覧が許す要求も、リポジトリポリシーが許さなければ拒否することを確かめる。
//
//trace:checks AC-AUTHZ-016
func TestHandle_ProtectedRepositoryAllowedOnlyByProtectedRepositoriesIsDenied(t *testing.T) {
	protectedRepositories := mustParseProtectedRepositories(t, "repositories:\n  - id: \"1234567891\"\n    name: repo-b\n    callers:\n      - repository_id: \"1234567890\"\n        repository_name: example-repo\n        permissions:\n          contents: read\n")
	tokenIssuer, issuanceBody := newEnforcedTokenIssuer(t, protectedRepositories, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, denyingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleUnder(t, authz.RepositoryPolicyEnforced, mustNewIssuablePermissions(t, "contents:read"), protectedRepositories, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	if reason, want := fmt.Sprint(record["reason"]), "authorization denied: repositories[0]: repository policy "; !strings.HasPrefix(reason, want) {
		t.Errorf("reason = %q, want it to start with %q", reason, want)
	}
	if body := issuanceBody.Load(); body != nil {
		t.Errorf("the token to return was issued with %s, want no issuance", *body)
	}
}

//trace:checks AC-QUALITY-001 AC-ISSUANCE-011
func TestHandle_RepositoryPolicyFetchFailureWritesPolicyReadRevocation(t *testing.T) {
	err := fmt.Errorf("fetch repository policy: repositories[0]: %w", github.ErrTransientFailure)
	tokenIssuer := &tokenIssuerStub{err: err, policyReadRevocation: revocation.Failed}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "github_api_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "policy_read_revocation")...)
	if record["policy_read_revocation"] != "failed" {
		t.Errorf("policy_read_revocation = %v, want failed", record["policy_read_revocation"])
	}
}

// panic を回復した記録は Token Issuer の結果を受け取っていないため、ポリシー読み取りトークンの失効の結果を持たない。
func TestHandle_RecoveredPanicDoesNotWritePolicyReadRevocation(t *testing.T) {
	// 失効の結果のない照合失敗は、監査記録の結果を作るときに panic する
	err := fmt.Errorf("issue: %w", tokenissuer.ErrVerificationFailure)
	tokenIssuer := &tokenIssuerStub{err: err, policyReadRevocation: revocation.Succeeded}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "internal_error")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if record["reason"] != reasonPanicRecovered {
		t.Errorf("reason = %v, want %q", record["reason"], reasonPanicRecovered)
	}
}

//trace:checks AC-ISSUANCE-011
func TestHandle_PolicyReadTokenVerificationFailureWritesBothRevocations(t *testing.T) {
	policyReadIssuance := recordedPolicyReadIssuance()
	policyReadIssuance["single_file_paths"] = []any{"README.md"}
	tokenIssuer, issuanceBody := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
		policyReadIssuance: policyReadIssuance,
		issuance:           recordedIssuance(),
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "issuance_verification_failed")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation", "revocation", "policy_read_revocation")...)
	if reason, _ := record["reason"].(string); !strings.HasPrefix(reason, "issue policy read token: ") {
		t.Errorf("reason = %q, want the stage of the policy read token", reason)
	}
	if record["revocation"] != "not_attempted" || record["policy_read_revocation"] != "succeeded" {
		t.Errorf("revocation = %v, policy_read_revocation = %v, want not_attempted and succeeded", record["revocation"], record["policy_read_revocation"])
	}
	if body := issuanceBody.Load(); body != nil {
		t.Errorf("the token to return was issued with %s, want no issuance", *body)
	}
}

//trace:checks AC-ISSUANCE-012
func TestHandle_RepositoryIDDifferentFromReadTargetFailsVerification(t *testing.T) {
	issuance := recordedIssuance()
	repositories, _ := issuance["repositories"].([]any)
	repositories[1] = map[string]any{"id": 1234567892, "full_name": allowedOwnerName + "/repo-b", "owner": map[string]any{"id": allowedOwnerID}}
	tokenIssuer, _ := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           issuance,
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "issuance_verification_failed")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "claims_set", "caller", "installation", "revocation", "policy_read_revocation")...)
	if reason, _ := record["reason"].(string); !strings.Contains(reason, "id does not match the repository whose repository policy was read") {
		t.Errorf("reason = %q, want the mismatch with the repository whose repository policy was read", reason)
	}
	if record["revocation"] != "succeeded" || record["policy_read_revocation"] != "succeeded" {
		t.Errorf("revocation = %v, policy_read_revocation = %v, want both succeeded", record["revocation"], record["policy_read_revocation"])
	}
}

// ポリシー読み取り許可の確定で拒否しても、Installation の解決には成功しているため、Installation を記録する。
func TestHandle_PolicyReadGrantRejectionKeepsResolvedInstallation(t *testing.T) {
	tokenIssuer := &tokenIssuerStub{installation: installation(t, allowedOwnerID, true), enforced: true}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "installation_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation")...)
}

// Claim の条件の規則は allowedcaller が検証する。ここでは、OIDC Verifier が返した署名検証済みの Claims Set が照合に渡ることを確かめる。
//
//trace:checks AC-AUTHZ-018
func TestHandle_ClaimConditionsOfRepositoryPolicies(t *testing.T) {
	tests := []struct {
		name      string
		policy    string
		wantIssue bool
	}{
		{name: "claims set with a different ref is denied", policy: repositoryPolicyOf(strings.Replace(callerAllowedCaller(""), "refs/heads/main", "refs/heads/"+claimConditionValueMarker, 1))},
		{name: "claim condition on a claim absent from the JWT is denied", policy: repositoryPolicyOf(callerAllowedCaller("      " + claimConditionNameMarker + ": " + claimConditionValueMarker + "\n"))},
		{name: "claim condition on a claim whose value is not a string is denied", policy: repositoryPolicyOf(callerAllowedCaller("      exp: \"1700000300\"\n"))},
		{
			name:      "allowed caller meeting all claim conditions after one not meeting them is issued",
			policy:    repositoryPolicyOf(callerAllowedCaller("      "+claimConditionNameMarker+": "+claimConditionValueMarker+"\n"), callerAllowedCaller("      event_name: push\n"), callerAllowedCaller("")),
			wantIssue: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokenIssuer, issuanceBody := newEnforcedTokenIssuer(t, noProtectedRepositories(t), enforcedGitHub{
				policyReadIssuance: recordedPolicyReadIssuance(),
				issuance:           recordedIssuance(),
				policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, tt.policy), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
			})

			inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

			if tt.wantIssue {
				if inv.response["ok"] != true || inv.response["token"] != tokenMarker {
					t.Fatalf("response = %v, want the success response with the token to return", inv.response)
				}
				return
			}
			record := inv.assertFailed(t, "authorization_denied")
			if reason, want := fmt.Sprint(record["reason"]), "authorization denied: repositories[0]: repository policy "; !strings.HasPrefix(reason, want) {
				t.Errorf("reason = %q, want it to start with %q", reason, want)
			}
			if body := issuanceBody.Load(); body != nil {
				t.Errorf("the token to return was issued with %s, want no issuance", *body)
			}
		})
	}
}

// payloadOfRepositories は、許可オーナーの n 件の対象に contents:read を要求する Payload である。
func payloadOfRepositories(t *testing.T, n int) []byte {
	t.Helper()
	repositories := make([]string, n)
	for i := range repositories {
		repositories[i] = fmt.Sprintf("%s/repo-%d", allowedOwnerName, i)
	}
	return marshal(t, map[string]any{
		"version":      1,
		"id_token":     oidcJWTMarker,
		"repositories": repositories,
		"permissions":  map[string]string{"contents": "read"},
	})
}

// newEnforcedTokenIssuer は、リポジトリポリシーを適用する Token Issuer を作り、利用者に返すトークンの発行 API が受け取った本文の記録を返す。
// 失効の要求には、どちらのトークンにも 204 で応答する。
func newEnforcedTokenIssuer(t *testing.T, protectedRepositories protected.Repositories, gitHub enforcedGitHub) (*tokenissuer.TokenIssuer, *atomic.Pointer[[]byte]) {
	t.Helper()
	var issuanceBody atomic.Pointer[[]byte]
	respondPolicyReadIssuance := respond(t, http.StatusCreated, gitHub.policyReadIssuance)
	respondIssuance := respond(t, http.StatusCreated, gitHub.issuance)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/"+allowedOwnerName+"/installation", respond(t, http.StatusOK, map[string]any{"id": installationID, "account": map[string]any{"id": allowedOwnerID}, "suspended_at": nil}))
	mux.HandleFunc("POST /app/installations/12345678/access_tokens", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the issuance request body returned error: %v", err)
		}
		if bytes.Contains(b, []byte(`"single_file"`)) {
			respondPolicyReadIssuance(w, r)
			return
		}
		issuanceBody.Store(&b)
		respondIssuance(w, r)
	})
	mux.HandleFunc("GET /repos/"+allowedOwnerName+"/{repo}/contents/gates.yaml", func(w http.ResponseWriter, r *http.Request) {
		policy, ok := gitHub.policies[strings.ToLower(r.PathValue("repo"))]
		if !ok {
			t.Errorf("repository policy of %q was read, but the test has no response for it", r.PathValue("repo"))
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		policy(w, r)
	})
	mux.HandleFunc("DELETE /installation/token", respond(t, http.StatusNoContent, nil))
	client := newGitHubClient(t, mux)
	return tokenissuer.NewTokenIssuer(signerStub{}, client, allowedOwner(t), protectedRepositories, authz.RepositoryPolicyEnforced, func() time.Time { return now }), &issuanceBody
}

// recordedPolicyReadIssuance は、ポリシー読み取りトークンの発行応答の形で、実効対象を recordedIssuance と同じにする。
func recordedPolicyReadIssuance() map[string]any {
	body := recordedIssuance()
	body["token"] = policyReadTokenMarker
	body["permissions"] = map[string]any{"single_file": "read", "metadata": "read"}
	body["single_file"] = "gates.yaml"
	body["has_multiple_single_files"] = false
	body["single_file_paths"] = []any{"gates.yaml"}
	return body
}

// repositoryPolicyFile は、Contents API のファイルの応答の形で document を返す。
func repositoryPolicyFile(t *testing.T, document string) http.HandlerFunc {
	t.Helper()
	return respond(t, http.StatusOK, map[string]any{
		"type":     "file",
		"encoding": "base64",
		"size":     len(document),
		"name":     "gates.yaml",
		"path":     "gates.yaml",
		"content":  base64.StdEncoding.EncodeToString([]byte(document)),
	})
}

// allowingRepositoryPolicy は、callerClaimsSet の Claims Set に contents:read までを許すリポジトリポリシーの文書である。
func allowingRepositoryPolicy() string {
	return repositoryPolicyOf(callerAllowedCaller(""))
}

// denyingRepositoryPolicy は、callerClaimsSet の Claims Set を許さないリポジトリポリシーの文書である。
func denyingRepositoryPolicy() string {
	return repositoryPolicyOf()
}

// repositoryPolicyOf は、allowedCallers の許可 Caller の後に、目印の許可 Caller とコメントを置いたリポジトリポリシーの文書を作る。
// 目印は、応答とログにリポジトリポリシーの内容が出ないことを確かめるために置く。
func repositoryPolicyOf(allowedCallers ...string) string {
	return "version: v1alpha1\npolicy:\n" + strings.Join(allowedCallers, "") +
		"  - claims:\n      repository_id: \"" + allowedCallerIDMarker + "\"\n      repository: " + allowedOwnerName + "/" + allowedCallerNameMarker + "\n    permissions:\n      contents: read\n" +
		"# " + repositoryPolicyMarker + "\n"
}

// callerAllowedCaller は、callerClaimsSet の repository_id、repository、ref の Claim を条件に持ち、contents:read までを許す許可 Caller に、extraClaims の Claim の条件の行を加える。
func callerAllowedCaller(extraClaims string) string {
	return "  - claims:\n      repository_id: \"1234567890\"\n      repository: " + allowedOwnerName + "/example-repo\n      ref: refs/heads/main\n" + extraClaims + "    permissions:\n      contents: read\n"
}

// callerClaimsSet は、verifiedCaller を確定した JWT の署名検証済みの Claims Set である。値が数値の exp を持つ。
func callerClaimsSet(t *testing.T) claimsset.SignatureVerified {
	t.Helper()
	return claimsSetOf(t, `{"repository_id":"1234567890","repository":"`+allowedOwnerName+`/example-repo","ref":"refs/heads/main","exp":1700000300}`)
}
