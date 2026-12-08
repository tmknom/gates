package handler

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/nonzero"
	"github.com/tmknom/gates/internal/revocation"
)

//trace:checks AC-ISSUANCE-001 AC-OPS-004 AC-OPS-009
func TestHandle_IssuesTokenAndWritesOneAuditRecordOfSuccess(t *testing.T) {
	verifier := &verifierStub{caller: verifiedCaller(t), claimsSet: signatureVerifiedClaimsSet(t)}
	inv := handle(t, verifier, newSessionStarter(t, recordedIssuance(), http.StatusNoContent), validPayload(t))

	if inv.response["ok"] != true || inv.response["token"] != tokenMarker || inv.response["request_id"] != lambdaRequestID {
		t.Errorf("response = %v, want the success response with the issued token and the request ID", inv.response)
	}
	record := inv.auditRecord(t)
	assertKeys(t, "audit record", record, auditKeys("claims_set", "caller", "request", "installation")...)
	if want := map[string]any{"head_ref": claimsSetMarker}; !reflect.DeepEqual(record["claims_set"], want) {
		t.Errorf("claims_set = %v, want %v", record["claims_set"], want)
	}
	if record["result"] != "success" {
		t.Errorf("result = %v, want success", record["result"])
	}
	if got, _ := record["caller"].(map[string]any); got["owner_id"] != float64(allowedOwnerID) {
		t.Errorf("caller = %v, want owner_id %d", record["caller"], allowedOwnerID)
	}
	wantRequest := map[string]any{
		"repositories": []any{allowedOwnerName + "/repo-b", allowedOwnerName + "/Example-Repo"},
		"permissions":  map[string]any{"contents": "read"},
	}
	if !reflect.DeepEqual(record["request"], wantRequest) {
		t.Errorf("request = %v, want %v", record["request"], wantRequest)
	}
	if want := map[string]any{"id": float64(installationID), "owner_id": float64(allowedOwnerID)}; !reflect.DeepEqual(record["installation"], want) {
		t.Errorf("installation = %v, want %v", record["installation"], want)
	}
}

// 要求と実効権限が、複数の権限と読み取り以外の水準でも、監査記録と成功応答にそのまま現れることを確かめる。
//
//trace:checks AC-ISSUANCE-010
func TestHandle_IssuesTokenForMultiplePermissions(t *testing.T) {
	issuance := recordedIssuance()
	issuance["permissions"] = map[string]any{"contents": "write", "issues": "read", "metadata": "read"}
	payload := marshal(t, map[string]any{
		"version":      1,
		"id_token":     oidcJWTMarker,
		"repositories": []string{allowedOwnerName + "/repo-b", allowedOwnerName + "/Example-Repo"},
		"permissions":  map[string]string{"contents": "write", "issues": "read"},
	})
	issuablePermissions := mustNewIssuablePermissions(t, "contents:write", "issues:read")

	inv := handleWith(t, issuablePermissions, noProtectedRepositories(t), &verifierStub{caller: verifiedCaller(t)}, newSessionStarter(t, issuance, http.StatusNoContent), payload)

	if inv.response["ok"] != true {
		t.Fatalf("response = %v, want the success response", inv.response)
	}
	if want := map[string]any{"contents": "write", "issues": "read", "metadata": "read"}; !reflect.DeepEqual(inv.response["permissions"], want) {
		t.Errorf("response permissions = %v, want %v", inv.response["permissions"], want)
	}
	request, _ := inv.auditRecord(t)["request"].(map[string]any)
	if want := map[string]any{"contents": "write", "issues": "read"}; !reflect.DeepEqual(request["permissions"], want) {
		t.Errorf("audit record request permissions = %v, want %v", request["permissions"], want)
	}
}

//trace:checks AC-AUTHZ-005
func TestHandle_InvalidRequestDoesNotAuthenticate(t *testing.T) {
	verifier := &verifierStub{caller: verifiedCaller(t)}
	session := &appSessionStub{}

	// GATES 用 OIDC JWT は正しい形のまま、対象だけを不正にし、拒否の理由に JWT が入らないことも確かめる
	inv := handle(t, verifier, session, marshal(t, map[string]any{
		"version":      1,
		"id_token":     oidcJWTMarker,
		"repositories": []string{},
		"permissions":  map[string]string{"contents": "read"},
	}))

	record := inv.assertFailed(t, "invalid_request")
	assertKeys(t, "audit record", record, auditKeys("reason")...)
	if verifier.calls != 0 || len(session.calls) != 0 {
		t.Errorf("Authenticate calls = %d, App session calls = %q, want neither called", verifier.calls, session.calls)
	}
}

//trace:checks AC-AUTHN-001 AC-QUALITY-001 AC-OPS-003
func TestHandle_AuthenticationFailureStopsBeforeAuthorization(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		code string
	}{
		{name: "rejected OIDC JWT returns invalid_id_token", err: failure.AuthenticationFailure(failure.NewReason(failure.NewCondition("signature mismatch"))), code: "invalid_id_token"},
		{name: "transient key retrieval failure returns identity_verification_unavailable", err: failure.TransientFailure(failure.Issuer, failure.NewReason(failure.NewCondition("JWKS timeout"))), code: "identity_verification_unavailable"},
		{name: "unexpected provider response returns internal_error", err: failure.InternalFailure(failure.NewReason(failure.NewCondition("issuer mismatch"))), code: "internal_error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := &appSessionStub{}

			inv := handle(t, &verifierStub{err: tc.err}, session, validPayload(t))

			record := inv.assertFailed(t, tc.code)
			assertKeys(t, "audit record", record, auditKeys("reason", "request")...)
			if record["reason"] != tc.err.Error() {
				t.Errorf("reason = %v, want %q", record["reason"], tc.err.Error())
			}
			if len(session.calls) != 0 {
				t.Errorf("App session calls = %q, want none", session.calls)
			}
		})
	}
}

// 署名検証の後に認証が失敗すると、Caller は記録せず、署名検証済みの Claims Set を記録する。
// Claims Set を許可 Caller の Claim の条件と照合する許可の確定には進まない。
//
//trace:checks AC-OPS-009
func TestHandle_AuthenticationFailureAfterSignatureVerificationWritesClaimsSet(t *testing.T) {
	verifier := &verifierStub{claimsSet: signatureVerifiedClaimsSet(t), err: failure.AuthenticationFailure(failure.NewReason(failure.NewCondition("sub mismatch")))}
	session := &appSessionStub{}

	inv := handleEnforced(t, verifier, session, validPayload(t))

	record := inv.assertFailed(t, "invalid_id_token")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "claims_set")...)
	if want := map[string]any{"head_ref": claimsSetMarker}; !reflect.DeepEqual(record["claims_set"], want) {
		t.Errorf("claims_set = %v, want %v", record["claims_set"], want)
	}
	if len(session.calls) != 0 {
		t.Errorf("App session calls = %q, want none", session.calls)
	}
}

// App セッションを作らないことで、KMS と GitHub API に進まないことを確かめる。
//
//trace:checks AC-AUTHN-001 AC-AUTHZ-001 AC-OPS-004
func TestHandle_AuthorizationDeniedStartsNoAppSession(t *testing.T) {
	session := &appSessionStub{}

	inv := handle(t, &verifierStub{caller: callerOf(t, allowedOwnerID+1)}, session, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if len(session.calls) != 0 {
		t.Errorf("App session calls = %q, want none", session.calls)
	}
}

// Handler が保持する発行上限で事前認可することを確かめる。
//
//trace:checks AC-AUTHZ-009
func TestHandle_RequestOutsideIssuablePermissionsStartsNoAppSession(t *testing.T) {
	session := &appSessionStub{}

	inv := handleWith(t, mustNewIssuablePermissions(t, "issues:write"), noProtectedRepositories(t), &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	inv.assertFailed(t, "authorization_denied")
	if len(session.calls) != 0 {
		t.Errorf("App session calls = %q, want none", session.calls)
	}
}

// 発行上限が高い水準だけを含む権限名の低い水準の要求で、発行 API に要求した水準を送り、上限の水準に上げないことを確かめる。
//
//trace:checks AC-AUTHZ-009
func TestHandle_LowerLevelThanIssuableLevelIsIssuedAtRequestedLevel(t *testing.T) {
	starter, issuanceBody := newSessionStarterRecordingIssuance(t, recordedIssuance(), http.StatusNoContent)

	inv := handleWith(t, mustNewIssuablePermissions(t, "contents:write"), noProtectedRepositories(t), &verifierStub{caller: verifiedCaller(t)}, starter, validPayload(t))

	if inv.response["ok"] != true {
		t.Fatalf("response = %v, want the success response", inv.response)
	}
	var sent struct {
		Permissions map[string]string `json:"permissions"`
	}
	if err := json.Unmarshal(*issuanceBody.Load(), &sent); err != nil {
		t.Fatalf("issuance request body is not a JSON object: %v", err)
	}
	if want := map[string]string{"contents": "read"}; !reflect.DeepEqual(sent.Permissions, want) {
		t.Errorf("issuance request permissions = %v, want %v", sent.Permissions, want)
	}
}

// 発行上限の水準で発行された応答は、要求した水準と一致しないため、照合失敗にすることを確かめる。
//
//trace:checks AC-AUTHZ-009
func TestHandle_IssuanceAtIssuableLevelAboveRequestedLevelFailsVerification(t *testing.T) {
	issuance := recordedIssuance()
	issuance["permissions"] = map[string]any{"contents": "write", "metadata": "read"}

	inv := handleWith(t, mustNewIssuablePermissions(t, "contents:write"), noProtectedRepositories(t), &verifierStub{caller: verifiedCaller(t)}, newSessionStarter(t, issuance, http.StatusNoContent), validPayload(t))

	record := inv.assertFailed(t, "issuance_verification_failed")
	if record["revocation"] != "succeeded" {
		t.Errorf("revocation = %v, want %q", record["revocation"], "succeeded")
	}
}

// Grant がどの条件で拒否するかは認可が決めるため、ここでは拒否されても解決した Installation が監査記録に残り、発行に進まないことだけを確かめる。
// Grant の認可拒否は、Authorize と同じ認可条件を判定し直すため、Authorize を通った要求では起きない。
func TestHandle_GrantRejectionKeepsResolvedInstallation(t *testing.T) {
	// インストール先 Owner ID が許可オーナーと異なり、監査記録の owner_id が許可オーナーの値と見分けられる
	session := &appSessionStub{installation: *installation(t, allowedOwnerID+1, false)}

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	record := inv.assertFailed(t, "installation_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation")...)
	if want := map[string]any{"id": float64(installationID), "owner_id": float64(allowedOwnerID + 1)}; !reflect.DeepEqual(record["installation"], want) {
		t.Errorf("installation = %v, want %v", record["installation"], want)
	}
	if want := []string{operationStart, operationResolveInstallation}; !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
}

// Installation の解決に失敗すれば、許可の確定と発行に進まず、Installation を記録しない。
func TestHandle_InstallationResolutionFailureStopsBeforeGrant(t *testing.T) {
	err := failure.InstallationUnavailable(failure.NewReason(failure.NewCondition("resolve installation: not found")))
	session := &appSessionStub{resolveErr: err}

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, session, validPayload(t))

	record := inv.assertFailed(t, "installation_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if want := []string{operationStart, operationResolveInstallation}; !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
}

// 失敗の種別とエラーコードの対応は classify が決めるため、ここでは写したエラーコードが応答と監査記録の両方に出て、拒否の理由が失敗の値の表記であることだけを確かめる。
//
//trace:checks AC-QUALITY-001
func TestHandle_AppSessionFailureWritesErrorCodeAndReason(t *testing.T) {
	err := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("secondary rate limit")))

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, &appSessionStub{startErr: err}, validPayload(t))

	record := inv.assertFailed(t, "github_api_unavailable")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller")...)
	if record["reason"] != err.Error() {
		t.Errorf("reason = %v, want %q", record["reason"], err.Error())
	}
}

// 失敗の値の拒否の理由は、包んだ部品が足した文言ではなく、失敗の値の表記を書く。
func TestHandle_FailureWritesItsOwnNotationAsReason(t *testing.T) {
	f := failure.InstallationUnavailable(failure.NewReason(failure.NewCondition("installation is suspended")))

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, &appSessionStub{startErr: fmt.Errorf("outer text: %w", f)}, validPayload(t))

	record := inv.assertFailed(t, "installation_unavailable")
	if want := "installation unavailable: installation is suspended"; record["reason"] != want {
		t.Errorf("reason = %v, want %q", record["reason"], want)
	}
}

// ちょうど一つの種別に当たらない失敗も、型で限った失敗の値の表記だけを書き、包んだ文言と失敗の値でないエラーの文言を書かない。
func TestHandle_FailureNotOfExactlyOneKindWritesOnlyFailureNotations(t *testing.T) {
	installation := failure.InstallationUnavailable(failure.NewReason(failure.NewCondition("installation is suspended")))
	transient := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("request failed")))
	bothNotations := "installation unavailable: installation is suspended\ntransient failure: request failed"
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "error without a failure writes the fixed reason", err: errors.New("unexpected failure " + tokenMarker), want: "error without a failure value"},
		{name: "two failures write both notations", err: errors.Join(installation, transient), want: bothNotations},
		{name: "two wrapped failures write both notations without the wrapping text", err: fmt.Errorf("outer text %s: %w", tokenMarker, errors.Join(installation, transient)), want: bothNotations},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, &appSessionStub{startErr: tt.err}, validPayload(t))

			record := inv.assertFailed(t, "internal_error")
			if record["reason"] != tt.want {
				t.Errorf("reason = %v, want %q", record["reason"], tt.want)
			}
		})
	}
}

//trace:checks AC-ISSUANCE-004 AC-OPS-004
func TestHandle_VerificationFailureWritesRevocationOutcome(t *testing.T) {
	allRepositories := recordedIssuance()
	allRepositories["repository_selection"] = "all"

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, newSessionStarter(t, allRepositories, http.StatusNoContent), validPayload(t))

	record := inv.assertFailed(t, "issuance_verification_failed")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation", "revocation")...)
	if record["revocation"] != "succeeded" {
		t.Errorf("revocation = %v, want %q", record["revocation"], "succeeded")
	}
}

// 失効の結果を持たない照合失敗は App セッションの誤りで、試みなかったとも試みたとも記録できないため、internal_error で終える。
func TestHandle_VerificationFailureWithoutRevocationOutcomeReturnsInternalError(t *testing.T) {
	err := failure.VerificationFailure(failure.NewReason(failure.NewCondition("effective repositories do not match")))

	inv := handle(t, &verifierStub{caller: verifiedCaller(t)}, &appSessionStub{installation: *installation(t, allowedOwnerID, false), issueErr: err}, validPayload(t))

	record := inv.assertFailed(t, "internal_error")
	assertKeys(t, "audit record", record, auditKeys("reason", "request", "caller", "installation")...)
	if record["reason"] != reasonPanicRecovered {
		t.Errorf("reason = %v, want %q", record["reason"], reasonPanicRecovered)
	}
}

// 要求の ctx を別の期限で包まずに、App セッションの作成と各操作に渡す。
// 適用しないデプロイは発行と照合まで、適用するデプロイはリポジトリポリシーの読み取りまでを通す。
func TestHandle_PassesRequestContextToAppSession(t *testing.T) {
	err := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("request failed")))
	for _, tc := range []struct {
		name        string
		enforcement authz.RepositoryPolicyEnforcement
		session     *appSessionStub
		want        []string
	}{
		{name: "without enforcement", enforcement: authz.RepositoryPolicyNotEnforced, session: &appSessionStub{installation: *installation(t, allowedOwnerID, false), issueErr: err}, want: []string{operationStart, operationResolveInstallation, operationIssueAndVerify}},
		{name: "under enforcement", enforcement: authz.RepositoryPolicyEnforced, session: &appSessionStub{installation: *installation(t, allowedOwnerID, false), readErr: err, readOutcome: revocation.Succeeded}, want: []string{operationStart, operationResolveInstallation, operationReadRepositoryPolicies}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithDeadline(t.Context(), now)
			defer cancel()

			newTestHandler(t, tc.enforcement, tc.session).Handle(ctx, testRequestID(t), validPayload(t))

			if !reflect.DeepEqual(tc.session.calls, tc.want) {
				t.Fatalf("App session calls = %q, want %q", tc.session.calls, tc.want)
			}
			for i, got := range tc.session.contexts {
				if got != ctx {
					t.Errorf("%s received ctx %v, want the request ctx %v", tc.session.calls[i], got, ctx)
				}
			}
		})
	}
}

// App セッションは一回の発行処理で一つだけ作り、要求をまたいで使わない。
func TestHandle_StartsAppSessionForEachIssuance(t *testing.T) {
	err := failure.TransientFailure(failure.GitHubAPI, failure.NewReason(failure.NewCondition("request failed")))
	session := &appSessionStub{installation: *installation(t, allowedOwnerID, false), issueErr: err}
	h := newTestHandler(t, authz.RepositoryPolicyNotEnforced, session)

	h.Handle(t.Context(), testRequestID(t), validPayload(t))
	h.Handle(t.Context(), testRequestID(t), validPayload(t))

	want := []string{operationStart, operationResolveInstallation, operationIssueAndVerify, operationStart, operationResolveInstallation, operationIssueAndVerify}
	if !reflect.DeepEqual(session.calls, want) {
		t.Errorf("App session calls = %q, want %q", session.calls, want)
	}
}

func TestHandle_RecoversPanicOfComponent(t *testing.T) {
	for _, tc := range []struct {
		name     string
		verifier *verifierStub
		session  *appSessionStub
		keys     []string
	}{
		{name: "panic of OIDC Verifier keeps the token request", verifier: &verifierStub{panics: true}, session: &appSessionStub{}, keys: auditKeys("reason", "request")},
		{name: "panic of App session keeps the values settled before it", verifier: &verifierStub{caller: verifiedCaller(t)}, session: &appSessionStub{installation: *installation(t, allowedOwnerID, false), panicsIn: operationIssueAndVerify}, keys: auditKeys("reason", "request", "caller", "installation")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv := handle(t, tc.verifier, tc.session, validPayload(t))

			record := inv.assertFailed(t, "internal_error")
			assertKeys(t, "audit record", record, tc.keys...)
			if record["reason"] != reasonPanicRecovered {
				t.Errorf("reason = %v, want the fixed reason %q", record["reason"], reasonPanicRecovered)
			}
		})
	}
}

//trace:checks AC-QUALITY-002
func TestHandle_LogsRecoveredPanicWithoutItsValue(t *testing.T) {
	inv := handle(t, &verifierStub{panics: true}, &appSessionStub{}, validPayload(t))

	var errorLogs []map[string]any
	for _, record := range inv.logs {
		if record["level"] == slog.LevelError.String() {
			errorLogs = append(errorLogs, record)
		}
	}
	if len(errorLogs) != 1 {
		t.Fatalf("ERROR logs = %v, want exactly one", errorLogs)
	}
	assertKeys(t, "panic log", errorLogs[0], "time", "level", "msg", "request_id", "stack")
	if errorLogs[0]["msg"] != "panic recovered" || errorLogs[0]["request_id"] != lambdaRequestID {
		t.Errorf("panic log = %v, want msg %q and request_id %q", errorLogs[0], "panic recovered", lambdaRequestID)
	}
	if stack, _ := errorLogs[0]["stack"].(string); !strings.Contains(stack, "Authenticate") {
		t.Errorf("stack = %q, want the stack trace through the panicking Authenticate", stack)
	}
}

func TestPanicWithSecret_ValueContainsMarker(t *testing.T) {
	defer func() {
		if got := fmt.Sprint(recover()); !strings.Contains(got, "secretMarker") {
			t.Errorf("panic value = %q, want it to contain secretMarker", got)
		}
	}()

	panicWithSecret()
}

//trace:checks AC-AUTHZ-013 AC-AUTHZ-017
func TestNewHandler_ZeroAuthorizationConfigPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("NewHandler did not panic for the zero authorization config")
		}
	}()

	_ = NewHandler(&verifierStub{}, &appSessionStub{}, authz.Config{}, slog.New(slog.DiscardHandler))
}

// secretMarker は、nonzero.Require の panic の値に型名として入る目印である。
// panic の値が応答、監査記録、ログのどれにも現れないことを、この名前が現れないことで確かめる。
// forbidigo がテストでも panic を禁じるため、目印を値に入れるのは nonzero.Require の文言に頼る。頼れることは TestPanicWithSecret_ValueContainsMarker が確かめる。
type secretMarker struct{}

func (secretMarker) IsZero() bool {
	return true
}

func panicWithSecret() {
	nonzero.Require(secretMarker{})
}

func signatureVerifiedClaimsSet(t *testing.T) claimsset.SignatureVerified {
	t.Helper()
	return claimsSetOf(t, `{"head_ref":"`+claimsSetMarker+`"}`)
}
