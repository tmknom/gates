package github_test

import (
	"crypto/tls"
	"net/http"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

func TestClient_OpensConnectionForEachRequest(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("GET /users/"+allowedOwnerName+"/installation", respondBody(marshal(t, recordedInstallation())))
	mux.Handle("POST /app/installations/{id}/access_tokens", respondIssuance(marshal(t, recordedIssuance())))
	stub := newAPIStub(t, mux.ServeHTTP)
	client := stub.client(t)

	if _, err := resolve(t, client); err != nil {
		t.Fatalf("ResolveInstallation returned error: %v", err)
	}
	if _, err := issue(t, client); err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	if got := stub.newConnections.Load(); got != 2 {
		t.Errorf("new connections = %d, want 2", got)
	}
}

func TestClient_RequestsOverTLS13(t *testing.T) {
	stub := newAPIStub(t, respondBody(marshal(t, recordedInstallation())))

	if _, err := resolve(t, stub.client(t)); err != nil {
		t.Fatalf("ResolveInstallation returned error: %v", err)
	}
	if got := stub.request.Load().TLS.Version; got != tls.VersionTLS13 {
		t.Errorf("TLS version = %x, want TLS 1.3", got)
	}
}

// TLS 1.3 を話さないサーバーには要求を送らない。TLS 1.2 の暗号スイートの選び方を BCP 195 に合わせる必要をなくすため。
func TestClient_ServerWithoutTLS13ReturnsErrTransientFailure(t *testing.T) {
	//nolint:gosec // G402: TLS 1.3 を話さないサーバーを作り、クライアントが接続しないことを確かめる
	stub := newAPIStubWithTLS(t, respondBody(marshal(t, recordedInstallation())), &tls.Config{MaxVersion: tls.VersionTLS12})

	got, err := resolve(t, stub.client(t))

	assertRejected(t, got, err, github.ErrTransientFailure)
	if request := stub.request.Load(); request != nil {
		t.Errorf("request = %s %s, want none", request.Method, request.URL.Path)
	}
}
