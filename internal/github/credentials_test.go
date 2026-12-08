package github_test

import (
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/github"
)

// TestCredentials_AreRedactedInOutput は、credential.Redacted のメソッドが GitHub Client の資格情報の型に昇格していることを確かめる。
// 書式指定や出力先ごとの網羅は credential package のテストが確かめる。
//
//trace:checks AC-QUALITY-002
func TestCredentials_AreRedactedInOutput(t *testing.T) {
	tests := []struct {
		name   string
		output func(t *testing.T, value any) string
	}{
		{name: "%v does not show the value", output: func(_ *testing.T, value any) string { return fmt.Sprintf("%v", value) }},
		// slog の handler は LogValue がなくても MarshalJSON や Format で伏せた表記を出すため、解決した値の種類で LogValue を確かめる
		{name: "slog value resolves to the redacted notation", output: func(t *testing.T, value any) string {
			resolved := slog.AnyValue(value).Resolve()
			if resolved.Kind() != slog.KindString {
				t.Errorf("slog value kind = %v, want %v", resolved.Kind(), slog.KindString)
			}
			return resolved.String()
		}},
		{name: "encoding/json/v2 does not show the value", output: func(t *testing.T, value any) string {
			b, err := json.Marshal(struct{ Credential any }{Credential: value})
			if err != nil {
				t.Fatalf("encoding/json/v2 Marshal returned error: %v", err)
			}
			return string(b)
		}},
	}
	for _, c := range credentials(t) {
		for _, tt := range tests {
			t.Run(c.name+" "+tt.name, func(t *testing.T) {
				got := tt.output(t, c.output)
				if strings.Contains(got, c.value) {
					t.Errorf("output %q contains the %s", got, c.name)
				}
				if !strings.Contains(got, "[REDACTED]") {
					t.Errorf("output %q does not contain the redacted notation", got)
				}
			})
		}
	}
}

// TestCredentials_UnexportedFieldDoesNotShowValue は、fmt が Format を呼べない非公開フィールドに置かれても、値が出ないことを確かめる。
func TestCredentials_UnexportedFieldDoesNotShowValue(t *testing.T) {
	appJWT, ok := github.NewAppJWT(appJWTValue).(github.AppJWT)
	if !ok {
		t.Fatalf("NewAppJWT() is %T, want github.AppJWT", github.NewAppJWT(appJWTValue))
	}
	appJWTHolder := struct{ credential github.AppJWT }{credential: appJWT}
	token, ok := issuedPolicyReadToken(t).(github.PolicyReadToken)
	if !ok {
		t.Fatalf("PolicyReadToken() is %T, want github.PolicyReadToken", issuedPolicyReadToken(t))
	}
	policyReadTokenHolder := struct {
		credential github.PolicyReadToken
	}{credential: token}

	for _, holder := range []any{appJWTHolder, policyReadTokenHolder} {
		for _, verb := range []string{"%v", "%#v"} {
			t.Run(fmt.Sprintf("%T %s does not show the value", holder, verb), func(t *testing.T) {
				got := fmt.Sprintf(verb, holder)
				for _, value := range []string{appJWTValue, tokenMarker} {
					if strings.Contains(got, value) {
						t.Errorf("output %q contains %q", got, value)
					}
				}
			})
		}
	}
}

// credentialCase は、値を伏せて出力する資格情報と、その値である。
type credentialCase struct {
	name   string
	output any
	value  string
}

// credentials は、値を取り出せるのが GitHub Client だけの資格情報を返す。ポリシー読み取りトークンは発行応答からしか作れないため、発行で読み取る。
func credentials(t *testing.T) []credentialCase {
	t.Helper()
	return []credentialCase{
		{name: "GitHub App JWT", output: github.NewAppJWT(appJWTValue), value: appJWTValue},
		{name: "policy read token", output: issuedPolicyReadToken(t), value: tokenMarker},
	}
}
