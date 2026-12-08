package github_test

import (
	"io"
	"net/http"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/github"
	"github.com/tmknom/gates/internal/issuance"
)

func TestRevoke_SendsTokenItselfAsCredential(t *testing.T) {
	sent := sentRevocationRequest(t)

	if sent.Method != http.MethodDelete || sent.URL.String() != "https://api.github.com/installation/token" {
		t.Errorf("request = %s %s, want DELETE https://api.github.com/installation/token", sent.Method, sent.URL)
	}
	wantHeader := map[string]string{
		"Authorization":        "Bearer " + tokenMarker,
		"Accept":               "application/vnd.github+json",
		"X-GitHub-Api-Version": "2026-03-10",
		"User-Agent":           "gates",
	}
	for name, want := range wantHeader {
		if got := sent.Header.Values(name); len(got) != 1 || got[0] != want {
			t.Errorf("request header %s = %q, want [%q]", name, got, want)
		}
	}
	if sent.Body != nil && sent.Body != http.NoBody {
		t.Error("request has a body")
	}
}

// revocationTimeout は Lambda Design の Call Time Budget が定める値である。
const revocationTimeout = 5 * time.Second

func TestRevoke_WaitsAtMostRevocationTimeout(t *testing.T) {
	deadline, ok := sentRevocationRequest(t).Context().Deadline()
	if !ok {
		t.Fatal("request has no deadline")
	}
	if remaining := time.Until(deadline); remaining > revocationTimeout || remaining < revocationTimeout/2 {
		t.Errorf("remaining time until the deadline = %v, want about %v", remaining, revocationTimeout)
	}
}

func TestRevoke_Status(t *testing.T) {
	t.Run("status 204 is not failed", func(t *testing.T) {
		if reason, failed := newAPIStub(t, respondRevocation(http.StatusNoContent)).client(t).Revoke(t.Context(), issuedToken(t)); failed {
			t.Errorf("Revoke failed: %s", reason)
		}
	})
	// 失効の成否は 204 との一致だけで決まるため、成功に見える 200 で失敗の側を確かめる
	t.Run("status 200 is failed with the status and the github request id", func(t *testing.T) {
		reason, failed := newAPIStub(t, respondRevocation(http.StatusOK)).client(t).Revoke(t.Context(), issuedToken(t))

		assertRevocationFailed(t, reason, failed)
		if want := "revocation returned status 200, " + labeledRequestID; reason.String() != want {
			t.Errorf("reason = %q, want %q", reason, want)
		}
	})
}

func TestRevoke_CommunicationFailureIsFailed(t *testing.T) {
	closeConnection := func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("Hijack returned error: %v", err)
			return
		}
		_ = conn.Close()
	}

	stub := newAPIStub(t, closeConnection)

	reason, failed := stub.client(t).Revoke(t.Context(), issuedToken(t))

	assertRevocationFailed(t, reason, failed)
	// 通信の失敗の後ろの文言は HTTP クライアントが作るため、要求のメソッドと URL までを確かめる
	if want := `revocation request failed: Delete "` + stub.server.URL + `/installation/token": `; !strings.HasPrefix(reason.String(), want) {
		t.Errorf("reason = %q, want prefix %q", reason, want)
	}
}

func TestRevoke_ZeroTokenPanicsWithoutRequest(t *testing.T) {
	stub := newAPIStub(t, respondRevocation(http.StatusNoContent))
	client := stub.client(t)
	defer func() {
		got := recover()
		if got == nil {
			t.Error("Revoke did not panic for the zero InstallationAccessToken")
		}
		// nil の参照外しではなく、ゼロ値の検査で止めることを確かめる
		if _, ok := got.(runtime.Error); ok {
			t.Errorf("Revoke panicked with a runtime error: %v", got)
		}
		if stub.request.Load() != nil {
			t.Error("Revoke sent a request for the zero InstallationAccessToken")
		}
	}()

	_, _ = client.Revoke(t.Context(), issuance.InstallationAccessToken{})
}

// ポリシー読み取りトークンも、利用者に返すトークンと同じ失効 API に、そのトークン自身で認証して送る。
//
//trace:checks AC-ISSUANCE-011
func TestRevokePolicyReadToken_SendsTokenItselfAsCredential(t *testing.T) {
	stub := newAPIStub(t, respondRevocation(http.StatusNoContent))

	if reason, failed := stub.client(t).RevokePolicyReadToken(t.Context(), issuedPolicyReadToken(t)); failed {
		t.Fatalf("RevokePolicyReadToken failed: %s", reason)
	}

	sent := stub.request.Load()
	if sent.Method != http.MethodDelete || sent.URL.Path != "/installation/token" {
		t.Errorf("request = %s %s, want DELETE /installation/token", sent.Method, sent.URL.Path)
	}
	if got := sent.Header.Get("Authorization"); got != "Bearer "+tokenMarker {
		t.Errorf("request header Authorization = %q, want the policy read token", got)
	}
}

func TestRevokePolicyReadToken_ZeroTokenPanicsWithoutRequest(t *testing.T) {
	stub := newAPIStub(t, respondRevocation(http.StatusNoContent))
	client := stub.client(t)
	defer func() {
		if recover() == nil {
			t.Error("RevokePolicyReadToken did not panic for the zero PolicyReadToken")
		}
		if stub.request.Load() != nil {
			t.Error("RevokePolicyReadToken sent a request for the zero PolicyReadToken")
		}
	}()

	_, _ = client.RevokePolicyReadToken(t.Context(), github.PolicyReadToken{})
}

// foreignPolicyReadToken は、GitHub Client の型でないポリシー読み取りトークンである。
type foreignPolicyReadToken struct{}

func (foreignPolicyReadToken) MarkPolicyReadToken() {}

// GitHub Client が発行応答から読んだ型でないポリシー読み取りトークンは、送る値がないものとして止まる。
func TestRevokePolicyReadToken_ForeignTokenPanicsWithoutRequest(t *testing.T) {
	stub := newAPIStub(t, respondRevocation(http.StatusNoContent))
	client := stub.client(t)
	defer func() {
		if recover() == nil {
			t.Error("RevokePolicyReadToken did not panic for a policy read token of another type")
		}
		if stub.request.Load() != nil {
			t.Error("RevokePolicyReadToken sent a request for a policy read token of another type")
		}
	}()

	_, _ = client.RevokePolicyReadToken(t.Context(), foreignPolicyReadToken{})
}

// issuedToken は、発行応答から読み取った Installation Access Token を返す。
func issuedToken(t *testing.T) issuance.InstallationAccessToken {
	t.Helper()
	token, ok := issueBody(t, marshal(t, recordedIssuance())).Token()
	if !ok {
		t.Fatal("Token() is not read from the recorded issuance response")
	}
	return token
}

func respondRevocation(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-GitHub-Request-Id", requestID)
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			_, _ = io.WriteString(w, `{"message":"`+responseMarker+`"}`)
		}
	}
}

// sentRevocationRequest は、既定の API Host のまま Revoke を呼び、外へ送らずに受け取った要求を返す。
func sentRevocationRequest(t *testing.T) *http.Request {
	t.Helper()
	token := issuedToken(t)
	var sent *http.Request
	transport := roundTripperFunc(func(request *http.Request) (*http.Response, error) {
		sent = request
		return &http.Response{StatusCode: http.StatusNoContent, Header: http.Header{}, Body: http.NoBody}, nil
	})
	if reason, failed := github.NewClient(github.WithTransport(transport)).Revoke(t.Context(), token); failed {
		t.Fatalf("Revoke failed: %s", reason)
	}
	return sent
}

// assertRevocationFailed は、失効が失敗し、その理由がトークンと応答本文を含まないことを確かめる。
func assertRevocationFailed(t *testing.T, reason failure.Reason, failed bool) {
	t.Helper()
	if !failed {
		t.Fatal("Revoke did not fail")
	}
	for _, value := range []string{tokenMarker, responseMarker} {
		if strings.Contains(reason.String(), value) {
			t.Errorf("reason %q contains %q", reason, value)
		}
	}
}
