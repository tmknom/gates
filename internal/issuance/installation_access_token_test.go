package issuance_test

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/issuance"
)

// TestInstallationAccessToken_IsRedactedInOutput は、credential.Redacted のメソッドが Installation Access Token に昇格していることを確かめる。
// 書式指定や出力先ごとの網羅は credential package のテストが確かめる。
//
//trace:checks AC-QUALITY-002
func TestInstallationAccessToken_IsRedactedInOutput(t *testing.T) {
	token := issuance.NewInstallationAccessToken(tokenMarker)
	tests := []struct {
		name   string
		output func(t *testing.T) string
	}{
		{name: "%v does not show the value", output: func(*testing.T) string { return fmt.Sprintf("%v", token) }},
		// slog の handler は LogValue がなくても MarshalJSON や Format で伏せた表記を出すため、解決した値の種類で LogValue を確かめる
		{name: "slog value resolves to the redacted notation", output: func(t *testing.T) string {
			resolved := slog.AnyValue(token).Resolve()
			if resolved.Kind() != slog.KindString {
				t.Errorf("slog value kind = %v, want %v", resolved.Kind(), slog.KindString)
			}
			return resolved.String()
		}},
		{name: "encoding/json/v2 does not show the value", output: func(t *testing.T) string {
			b, err := json.Marshal(struct{ Credential any }{Credential: token})
			if err != nil {
				t.Fatalf("encoding/json/v2 Marshal returned error: %v", err)
			}
			return string(b)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.output(t)
			if strings.Contains(got, tokenMarker) {
				t.Errorf("output %q contains the Installation Access Token", got)
			}
			if !strings.Contains(got, "[REDACTED]") {
				t.Errorf("output %q does not contain the redacted notation", got)
			}
		})
	}
}

// TestInstallationAccessToken_UnexportedFieldDoesNotShowValue は、fmt が Format を呼べない非公開フィールドに置かれても、値が出ないことを確かめる。
func TestInstallationAccessToken_UnexportedFieldDoesNotShowValue(t *testing.T) {
	holder := struct {
		credential issuance.InstallationAccessToken
	}{credential: issuance.NewInstallationAccessToken(tokenMarker)}

	for _, verb := range []string{"%v", "%#v"} {
		t.Run(verb+" does not show the value", func(t *testing.T) {
			if got := fmt.Sprintf(verb, holder); strings.Contains(got, tokenMarker) {
				t.Errorf("output %q contains %q", got, tokenMarker)
			}
		})
	}
}

func TestInstallationAccessToken_ExposeReturnsValueAsIs(t *testing.T) {
	if got := issuance.NewInstallationAccessToken(tokenMarker).Expose(); got != tokenMarker {
		t.Errorf("Expose() = %q, want %q", got, tokenMarker)
	}
}
