package handler

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/appsession"
	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/githubid"
	"github.com/tmknom/gates/internal/policydocument"
	"github.com/tmknom/gates/internal/repository"
	"github.com/tmknom/gates/internal/repositorypolicy"
	"github.com/tmknom/gates/internal/revocation"
)

// enforcedGitHub は、リポジトリポリシーを適用するデプロイの App セッションが呼ぶ GitHub API の代わりのサーバーの応答である。
// 発行の経路は、要求の本文が single_file の権限を含めばポリシー読み取りトークンの発行、含まなければ利用者に返すトークンの発行として応答する。
type enforcedGitHub struct {
	policyReadIssuance map[string]any
	issuance           map[string]any
	// policies は、リポジトリ名を小文字にした値から、Contents API の応答への対応である
	policies map[string]http.HandlerFunc
}

// 事前認可が件数の上限で拒否し、KMS と GitHub API を呼ぶ App セッションを作らないことを確かめる。
//
//trace:checks AC-AUTHZ-017 AC-ISSUANCE-011
func TestHandle_RepositoryCountOverLimitUnderEnforcementStartsNoAppSession(t *testing.T) {
	session := &appSessionStub{}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, session, payloadOfRepositories(t, 11))

	record := inv.assertFailed(t, "authorization_denied")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if reason, _ := record["reason"].(string); !strings.Contains(reason, "repositories count exceeds the limit under repository policy enforcement") {
		t.Errorf("reason = %q, want the repository count limit", reason)
	}
	if len(session.calls) != 0 {
		t.Errorf("App session calls = %q, want none", session.calls)
	}
}

func TestHandle_RepositoryCountOverLimitWithoutEnforcementStartsAppSession(t *testing.T) {
	session := &appSessionStub{startErr: failure.TransientFailure(failure.KMS, failure.NewReason(failure.NewCondition("request failed")))}

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, session, payloadOfRepositories(t, 11))

	inv.assertFailed(t, "signing_unavailable")
	if want := []string{operationStart}; !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
}

// 適用するデプロイでは、リポジトリポリシーの読み取りを発行と照合の前に呼び、適用しないデプロイでは呼ばない。
// Start には認可の固定設定の許可オーナーと保護対象の一覧を、各操作には直前の操作で得た値から確定した許可を渡す。
//
//trace:checks AC-AUTHZ-017 AC-ISSUANCE-011
func TestHandle_CallsAppSessionOperationsInStageOrder(t *testing.T) {
	for _, tc := range []struct {
		name           string
		enforcement    authz.RepositoryPolicyEnforcement
		want           []string
		wantReadIDs    []githubid.RepositoryID
		wantPolicyRead bool
		wantPolicyKeys []string
	}{
		{name: "without enforcement reads no repository policy", enforcement: authz.RepositoryPolicyNotEnforced, want: []string{operationStart, operationResolveInstallation, operationIssueAndVerify}},
		{
			name:           "under enforcement reads repository policies before issuance",
			enforcement:    authz.RepositoryPolicyEnforced,
			want:           []string{operationStart, operationResolveInstallation, operationReadRepositoryPolicies, operationIssueAndVerify},
			wantReadIDs:    []githubid.RepositoryID{mustRepositoryID(t, 1234567891), mustRepositoryID(t, 1234567890)},
			wantPolicyRead: true,
			wantPolicyKeys: []string{"policy_read_revocation"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			returnable, err := issueAndVerify(t, recordedIssuance(), http.StatusNoContent)
			if err != nil {
				t.Fatalf("IssueAndVerify returned error: %v", err)
			}
			session := &appSessionStub{installation: *installation(t, allowedOwnerID, false), readings: allowingReadings(t), readOutcome: revocation.Succeeded, returnable: returnable}

			inv := handleUnder(t, tc.enforcement, mustNewIssuablePermissions(t, "contents:read"), noProtectedRepositories(t), &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, session, validPayload(t))

			if inv.response["ok"] != true {
				t.Fatalf("response = %v, want the success response", inv.response)
			}
			assertKeys(t, "audit record", inv.auditRecord(t), auditKeys(append([]string{"claims_set", "caller", "request", "installation"}, tc.wantPolicyKeys...)...)...)
			if !reflect.DeepEqual(session.calls, tc.want) {
				t.Errorf("App session calls = %q, want %q", session.calls, tc.want)
			}
			if !reflect.DeepEqual(session.allowedOwner, allowedOwner(t)) || !reflect.DeepEqual(session.protectedRepositories, noProtectedRepositories(t)) {
				t.Errorf("Start received %+v and %+v, want the allowed owner and protected repositories of the authorization config", session.allowedOwner, session.protectedRepositories)
			}
			wantInstallationID := installation(t, allowedOwnerID, false).ID()
			if tc.wantPolicyRead && session.policyReadGrant.InstallationID() != wantInstallationID {
				t.Errorf("ReadRepositoryPolicies received installation ID %v, want %v of the resolved installation", session.policyReadGrant.InstallationID(), wantInstallationID)
			}
			if session.tokenGrant.InstallationID() != wantInstallationID {
				t.Errorf("IssueAndVerify received installation ID %v, want %v of the resolved installation", session.tokenGrant.InstallationID(), wantInstallationID)
			}
			// 適用するデプロイの発行許可は、読み取り結果の Repository ID を持つ
			gotReadIDs, _ := session.tokenGrant.ReadRepositoryIDs()
			if !reflect.DeepEqual(gotReadIDs, tc.wantReadIDs) {
				t.Errorf("IssueAndVerify received read repository IDs %v, want %v", gotReadIDs, tc.wantReadIDs)
			}
		})
	}
}

//trace:checks AC-AUTHZ-014 AC-ISSUANCE-011
func TestHandle_IssuesTokenAllowedByRepositoryPolicies(t *testing.T) {
	starter, _ := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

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
	starter, issuanceBody := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, denyingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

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
	starter, issuanceBody := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": respond(t, http.StatusNotFound, map[string]any{"message": "Not Found"}), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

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
	protectedRepositories := mustReadProtectedRepositories(t, "repositories:\n  - repository:\n      id: \"1234567891\"\n      name: repo-b\n    policy:\n      - claims:\n          repository_id: \"1234567890\"\n          repository: "+allowedOwnerName+"/example-repo\n        permissions:\n          contents: read\n")
	starter, issuanceBody := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           recordedIssuance(),
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, denyingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleUnder(t, authz.RepositoryPolicyEnforced, mustNewIssuablePermissions(t, "contents:read"), protectedRepositories, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	if reason, want := fmt.Sprint(record["reason"]), "authorization denied: repositories[0]: repository policy "; !strings.HasPrefix(reason, want) {
		t.Errorf("reason = %q, want it to start with %q", reason, want)
	}
	if body := issuanceBody.Load(); body != nil {
		t.Errorf("the token to return was issued with %s, want no issuance", *body)
	}
}

// リポジトリポリシーの読み取りが失敗すれば、発行許可を確定せずにその失敗で終わり、ポリシー読み取りトークンの失効の結果を記録する。
//
//trace:checks AC-QUALITY-001 AC-ISSUANCE-011
func TestHandle_RepositoryPolicyFetchFailureWritesPolicyReadRevocation(t *testing.T) {
	err := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("request failed")))
	session := &appSessionStub{installation: *installation(t, allowedOwnerID, false), readErr: err, readOutcome: revocation.Failed}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	record := inv.assertFailed(t, "github_api_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation", "policy_read_revocation")...)
	if record["policy_read_revocation"] != "failed" {
		t.Errorf("policy_read_revocation = %v, want failed", record["policy_read_revocation"])
	}
	if want := []string{operationStart, operationResolveInstallation, operationReadRepositoryPolicies}; !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
}

// panic を回復した記録は App セッションの結果を受け取っていないため、ポリシー読み取りトークンの失効の結果を持たない。
func TestHandle_RecoveredPanicDoesNotWritePolicyReadRevocation(t *testing.T) {
	// 失効の結果のない照合失敗は、監査記録の結果を作るときに panic する
	err := failure.VerificationFailure(failure.NewReason(failure.NewCondition("repository_selection is not selected")))
	session := &appSessionStub{installation: *installation(t, allowedOwnerID, false), readErr: err, readOutcome: revocation.Succeeded}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	record := inv.assertFailed(t, "internal_error")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation")...)
	if record["reason"] != reasonPanicRecovered {
		t.Errorf("reason = %v, want %q", record["reason"], reasonPanicRecovered)
	}
}

//trace:checks AC-ISSUANCE-011
func TestHandle_PolicyReadTokenVerificationFailureWritesBothRevocations(t *testing.T) {
	policyReadIssuance := recordedPolicyReadIssuance()
	policyReadIssuance["single_file_paths"] = []any{"README.md"}
	starter, issuanceBody := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: policyReadIssuance,
		issuance:           recordedIssuance(),
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, starter, validPayload(t))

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
func TestHandle_RepositoryIDDifferentFromReadRepositoryFailsVerification(t *testing.T) {
	issuance := recordedIssuance()
	repositories, _ := issuance["repositories"].([]any)
	repositories[1] = map[string]any{"id": 1234567892, "full_name": allowedOwnerName + "/repo-b", "owner": map[string]any{"id": allowedOwnerID}}
	starter, _ := newEnforcedSessionStarter(t, enforcedGitHub{
		policyReadIssuance: recordedPolicyReadIssuance(),
		issuance:           issuance,
		policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, allowingRepositoryPolicy()), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
	})

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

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
// ポリシー読み取りトークンを発行しないため、リポジトリポリシーの読み取りと、その失効の結果の記録に進まない。
//
//trace:checks AC-ISSUANCE-011
func TestHandle_PolicyReadGrantRejectionKeepsResolvedInstallation(t *testing.T) {
	session := &appSessionStub{installation: *installation(t, allowedOwnerID, true)}

	inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	record := inv.assertFailed(t, "installation_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation")...)
	if want := []string{operationStart, operationResolveInstallation}; !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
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
			starter, issuanceBody := newEnforcedSessionStarter(t, enforcedGitHub{
				policyReadIssuance: recordedPolicyReadIssuance(),
				issuance:           recordedIssuance(),
				policies:           map[string]http.HandlerFunc{"repo-b": repositoryPolicyFile(t, tt.policy), "example-repo": repositoryPolicyFile(t, allowingRepositoryPolicy())},
			})

			inv := handleEnforced(t, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, starter, validPayload(t))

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

// newEnforcedSessionStarter は、リポジトリポリシーを適用するデプロイの GitHub API の代わりのサーバーに接続する Starter を作り、利用者に返すトークンの発行 API が受け取った本文の記録を返す。
// 失効の要求には、どちらのトークンにも 204 で応答する。
func newEnforcedSessionStarter(t *testing.T, gitHub enforcedGitHub) (*appsession.Starter, *atomic.Pointer[[]byte]) {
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
	return appsession.NewStarter(signerStub{}, newGitHubClient(t, mux), policydocument.ReadRepositoryPolicy, func() time.Time { return now }), &issuanceBody
}

// allowingReadings は、validPayload の対象の順に、callerClaimsSet の Claims Set に contents:read までを許すリポジトリポリシーを、
// 記録した発行応答の実効対象と同じ Repository ID のリポジトリから読んだ読み取り結果である。
func allowingReadings(t *testing.T) []authz.RepositoryPolicyReading {
	t.Helper()
	state := policydocument.ReadRepositoryPolicy(repositorypolicy.Document(allowingRepositoryPolicy()))
	return []authz.RepositoryPolicyReading{
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/repo-b"), mustRepositoryID(t, 1234567891), state),
		authz.NewRepositoryPolicyReading(mustParseFullName(t, allowedOwnerName+"/Example-Repo"), mustRepositoryID(t, 1234567890), state),
	}
}

func mustParseFullName(t *testing.T, s string) repository.FullName {
	t.Helper()
	fullName, err := repository.ParseFullName(s)
	if err != nil {
		t.Fatalf("ParseFullName returned error: %v", err)
	}
	return fullName
}

func mustRepositoryID(t *testing.T, id int64) githubid.RepositoryID {
	t.Helper()
	repositoryID, err := githubid.NewRepositoryID(id)
	if err != nil {
		t.Fatalf("NewRepositoryID returned error: %v", err)
	}
	return repositoryID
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
