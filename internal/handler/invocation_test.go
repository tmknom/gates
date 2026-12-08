package handler

import (
	"bytes"
	"encoding/json/v2"
	"log/slog"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/authz"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/protected"
)

// invocation は、Handle の応答と、Handle が書いたログの行である。
type invocation struct {
	response map[string]any
	logs     []map[string]any
}

// handle は、発行上限を `contents:read` にし、保護対象のない一覧を持つ Handler で handleWith を呼ぶ。
func handle[S appSession](t *testing.T, verifier oidcVerifier, sessionStarter appSessionStarter[S], payload []byte) invocation {
	t.Helper()
	return handleWith(t, mustNewIssuablePermissions(t, "contents:read"), noProtectedRepositories(t), verifier, sessionStarter, payload)
}

// handleWith は、リポジトリポリシーを適用しない Handler で handleUnder を呼ぶ。
func handleWith[S appSession](t *testing.T, issuablePermissions permission.IssuablePermissions, protectedRepositories protected.Repositories, verifier oidcVerifier, sessionStarter appSessionStarter[S], payload []byte) invocation {
	t.Helper()
	return handleUnder(t, authz.RepositoryPolicyNotEnforced, issuablePermissions, protectedRepositories, verifier, sessionStarter, payload)
}

// handleEnforced は、リポジトリポリシーを適用し、発行上限を `contents:read` にし、保護対象のない一覧を持つ Handler で handleUnder を呼ぶ。
func handleEnforced[S appSession](t *testing.T, verifier oidcVerifier, sessionStarter appSessionStarter[S], payload []byte) invocation {
	t.Helper()
	return handleUnder(t, authz.RepositoryPolicyEnforced, mustNewIssuablePermissions(t, "contents:read"), noProtectedRepositories(t), verifier, sessionStarter, payload)
}

// handleUnder は Handle を呼び、応答とログの行を返す。
// どのケースでも、資格情報、リポジトリポリシーの内容、panic の値が成功応答の token 以外に現れないことを確かめる。
func handleUnder[S appSession](t *testing.T, enforcement authz.RepositoryPolicyEnforcement, issuablePermissions permission.IssuablePermissions, protectedRepositories protected.Repositories, verifier oidcVerifier, sessionStarter appSessionStarter[S], payload []byte) invocation {
	t.Helper()
	var log bytes.Buffer
	h := NewHandler(verifier, sessionStarter, authz.NewConfig(allowedOwner(t), issuablePermissions, protectedRepositories, enforcement), slog.New(slog.NewJSONHandler(&log, nil)))

	b := h.Handle(t.Context(), testRequestID(t), payload)

	decoded := decodeResponse(t, b)
	withoutToken := map[string]any{}
	for key, value := range decoded {
		if key != "token" {
			withoutToken[key] = value
		}
	}
	for name, output := range map[string]string{"response": string(marshal(t, withoutToken)), "log": log.String()} {
		for _, marker := range []string{oidcJWTMarker, tokenMarker, "secretMarker", policyReadTokenMarker, repositoryPolicyMarker, allowedCallerNameMarker, allowedCallerIDMarker, claimConditionNameMarker, claimConditionValueMarker} {
			if strings.Contains(output, marker) {
				t.Errorf("%s contains %q: %s", name, marker, output)
			}
		}
	}
	// 署名検証済みの Claims Set は監査記録にだけ書き、Caller への応答には出さない
	if response := string(b); strings.Contains(response, claimsSetMarker) {
		t.Errorf("response contains the signature-verified claims set: %s", response)
	}
	var logs []map[string]any
	for line := range strings.Lines(log.String()) {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("log line %q is not a JSON object: %v", line, err)
		}
		logs = append(logs, record)
	}
	return invocation{response: decoded, logs: logs}
}

// newTestHandler は、認証に成功する OIDC Verifier と session を持ち、発行上限を `contents:read` にし、保護対象のない一覧を持つ Handler を作る。ログは捨てる。
func newTestHandler(t *testing.T, enforcement authz.RepositoryPolicyEnforcement, session *appSessionStub) *Handler[*appSessionStub] {
	t.Helper()
	return NewHandler(&verifierStub{caller: verifiedCaller(t)}, session, authz.NewConfig(allowedOwner(t), mustNewIssuablePermissions(t, "contents:read"), noProtectedRepositories(t), enforcement), slog.New(slog.DiscardHandler))
}

func testRequestID(t *testing.T) RequestID {
	t.Helper()
	requestID, err := NewRequestID(lambdaRequestID)
	if err != nil {
		t.Fatalf("NewRequestID returned error: %v", err)
	}
	return requestID
}

// auditRecord は、ログの行のうち、ただ 1 行の監査記録を返す。
func (inv invocation) auditRecord(t *testing.T) map[string]any {
	t.Helper()
	var records []map[string]any
	for _, record := range inv.logs {
		if record["msg"] == "audit record" {
			records = append(records, record)
		}
	}
	if len(records) != 1 {
		t.Fatalf("audit records = %v, want exactly one", records)
	}
	if records[0]["request_id"] != lambdaRequestID {
		t.Errorf("audit record request_id = %v, want %q", records[0]["request_id"], lambdaRequestID)
	}
	return records[0]
}

// assertFailed は、失敗応答のエラーコードと相関 ID、監査記録の結果を確かめ、監査記録を返す。
func (inv invocation) assertFailed(t *testing.T, code string) map[string]any {
	t.Helper()
	if inv.response["ok"] != false {
		t.Errorf("ok = %v, want false", inv.response["ok"])
	}
	if got, _ := inv.response["error"].(map[string]any); got["code"] != code {
		t.Errorf("error = %v, want code %q", inv.response["error"], code)
	}
	if inv.response["request_id"] != lambdaRequestID {
		t.Errorf("request_id = %v, want %q", inv.response["request_id"], lambdaRequestID)
	}
	record := inv.auditRecord(t)
	if record["result"] != code {
		t.Errorf("audit record result = %v, want %q", record["result"], code)
	}
	return record
}

// auditKeys は、常に記録する項目と slog のキーに、記録する条件を満たした項目のキーを加える。
func auditKeys(keys ...string) []string {
	return append([]string{"time", "level", "msg", "request_id", "result"}, keys...)
}
