package authn

import (
	"encoding/json/v2"
	"errors"
	"reflect"
	"testing"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/claimsset"
	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/oidcjwt"
)

// TestVerifierAuthenticate_ClaimsSet は、成功した認証が、Caller に読まない Claim を含む Payload 全体だけを署名検証済みの Claims Set として返すことを確かめる。値の一致は、署名や JWT の文字列が加わらないことも確かめる。
//
//trace:checks AC-OPS-009
func TestVerifierAuthenticate_ClaimsSet(t *testing.T) {
	stub := newIssuerStub(t)
	payload := marshalClaims(t, stub.claims(map[string]any{"head_ref": "feature", "base_ref": "main", "repo_property_tier": "gold"}))

	_, got, err := stub.verifier(t).Authenticate(t.Context(), oidcjwt.NewUnverified(sign(t, testKey(t), payload)))
	if err != nil {
		t.Fatalf("Authenticate returned error: %v", err)
	}

	var want map[string]any
	if err := json.Unmarshal(payload, &want); err != nil {
		t.Fatalf("Unmarshal returned error: %v", err)
	}
	if decoded := decodedClaimsSet(t, got); !reflect.DeepEqual(decoded, want) {
		t.Errorf("claims set = %v, want %v", decoded, want)
	}
}

// TestVerifierAuthenticate_AuthenticatedCallerPairsTheClaimsOfTheSameJWT は、認証済みの Caller が、Caller と、その Caller を確定した JWT の文字列の Claim の集合を組にすることを確かめる。
// Caller に読まない Claim（head_ref）で確かめ、照合に Caller の外の Claim を使えることも確かめる。
func TestVerifierAuthenticate_AuthenticatedCallerPairsTheClaimsOfTheSameJWT(t *testing.T) {
	stub := newIssuerStub(t)
	token := sign(t, testKey(t), marshalClaims(t, stub.claims(map[string]any{"head_ref": "feature"})))

	got, _, err := stub.verifier(t).Authenticate(t.Context(), oidcjwt.NewUnverified(token))
	if err != nil {
		t.Fatalf("Authenticate returned error: %v", err)
	}

	if want := newCaller(t, 11, 22, 33, 2, validAttributes()); got.Caller() != want {
		t.Errorf("Caller() = %+v, want %+v", got.Caller(), want)
	}
	if value, ok := got.StringClaims().StringClaim("head_ref"); value != "feature" || !ok {
		t.Errorf("StringClaims().StringClaim(head_ref) = (%q, %v), want (%q, true)", value, ok, "feature")
	}
}

// TestVerifierAuthenticate_ClaimsSetOfRejectedToken は、署名検証の後に拒否した JWT が署名検証済みの Claims Set を返し、Caller を返さないことを確かめる。
// 署名検証の後の拒否は、登録済みの Claim の判定と Caller の確定の判定から 1 つずつ選ぶ。
//
//trace:checks AC-OPS-009
func TestVerifierAuthenticate_ClaimsSetOfRejectedToken(t *testing.T) {
	tests := []struct {
		name   string
		claims map[string]any
	}{
		{name: "different iss rejected after signature verification returns the claims set", claims: map[string]any{"iss": "https://other.example"}},
		{name: "sub rejected by caller rules returns the claims set", claims: map[string]any{"sub": "repo:octo@99/app@22:ref:refs/heads/main"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stub := newIssuerStub(t)
			payload := marshalClaims(t, stub.claims(tt.claims))

			authenticated, got, err := stub.verifier(t).Authenticate(t.Context(), oidcjwt.NewUnverified(sign(t, testKey(t), payload)))

			if !hasKind(err, failure.KindAuthenticationFailure) {
				t.Fatalf("Authenticate error = %v, want authentication failure", err)
			}
			if authenticated.Caller() != (caller.Caller{}) {
				t.Errorf("Authenticate = %+v, want zero Caller", authenticated.Caller())
			}
			var want map[string]any
			if err := json.Unmarshal(payload, &want); err != nil {
				t.Fatalf("Unmarshal returned error: %v", err)
			}
			if got.IsZero() {
				t.Fatalf("claims set is zero, want %v", want)
			}
			if decoded := decodedClaimsSet(t, got); !reflect.DeepEqual(decoded, want) {
				t.Errorf("claims set = %v, want %v", decoded, want)
			}
		})
	}
}

// 標準仕様に沿う検証が返した Issuer の障害を包み直さずに返し、Claims Set も Caller も返さないことを確かめる。
// 期待する error は、同じ Issuer と JWT で標準仕様に沿う検証を直接呼んで得る。障害の分類は標準仕様に沿う検証の規則のため
func TestVerifierAuthenticate_IssuerFailureIsReturnedAsIs(t *testing.T) {
	stub := newIssuerStub(t)
	stub.jwksStatus = 500
	token := sign(t, testKey(t), marshalClaims(t, stub.claims(nil)))
	_, want := stub.tokens(t).Verify(t.Context(), token)
	if want == nil {
		t.Fatal("Verify returned nil error, want an issuer failure")
	}

	authenticated, got, err := stub.verifier(t).Authenticate(t.Context(), oidcjwt.NewUnverified(token))

	if err == nil || err.Error() != want.Error() || !hasKind(err, kindOf(t, want)) {
		t.Fatalf("Authenticate error = %v, want %v", err, want)
	}
	if authenticated.Caller() != (caller.Caller{}) {
		t.Errorf("Authenticate = %+v, want zero Caller", authenticated.Caller())
	}
	if !got.IsZero() {
		t.Errorf("claims set = %v, want zero", decodedClaimsSet(t, got))
	}
}

// 標準仕様に沿う検証は JSON オブジェクトでない Payload を署名検証の前に拒否するため、Authenticate からは届かない経路を直接確かめる。
func TestInterpret_RejectsPayloadThatIsNotClaimsSet(t *testing.T) {
	authenticated, got, err := interpret([]byte(`[]`), nil)

	if !hasKind(err, failure.KindAuthenticationFailure) {
		t.Errorf("interpret error = %v, want authentication failure", err)
	}
	if authenticated.Caller() != (caller.Caller{}) {
		t.Errorf("interpret = %+v, want zero Caller", authenticated.Caller())
	}
	if !got.IsZero() {
		t.Errorf("claims set is not zero for a payload that is not a claims set")
	}
}

// kindOf は、失敗の値 err の種別を返す。
func kindOf(t *testing.T, err error) failure.Kind {
	t.Helper()
	f, ok := errors.AsType[failure.Failure](err)
	if !ok {
		t.Fatalf("error %v is not a failure", err)
	}
	return f.Kind()
}

// decodedClaimsSet は、署名検証済みの Claims Set の JSON を、Payload と比べられる値に復号する。
func decodedClaimsSet(t *testing.T, claimsSet claimsset.SignatureVerified) map[string]any {
	t.Helper()
	b, err := claimsSet.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("Unmarshal returned error: %v; claims set = %s", err, b)
	}
	return got
}
