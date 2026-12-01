package handler

import (
	"encoding/json/v2"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// 保護対象の規則は protected、Authorization、Token Issuer が確かめる。
// ここでは、Handler が保持する一覧を事前認可と Grant に渡すことと、照合の一覧を持つ Token Issuer と組み合わせた発行処理の結果が、応答と監査記録に写ることを確かめる。

// protectingRepoB は、記録した発行応答の repo-b（Repository ID 1234567891）を保護し、callerClaimsSet の example-repo（Repository ID 1234567890）に contents:write までを許す一覧である。
const protectingRepoB = `repositories:
  - repository:
      id: "1234567891"
      name: repo-b
    policy:
      - claims:
          repository_id: "1234567890"
          repository: ` + allowedOwnerName + `/example-repo
          ref: refs/heads/main
        permissions:
          contents: write
`

// 許可 Caller の権限の上限より低い水準の要求で、発行 API に要求した水準を送り、要求した水準の実効権限を返すことを確かめる。
//
//trace:checks AC-AUTHZ-011
func TestHandle_AllowedCallerIsIssuedAtRequestedLevelBelowPermissionLimit(t *testing.T) {
	protectedRepositories := mustParseProtectedRepositories(t, protectingRepoB)
	tokenIssuer, issuanceBody := newTokenIssuerRecordingIssuance(t, protectedRepositories, recordedIssuance(), http.StatusNoContent)

	inv := handleWith(t, mustNewIssuablePermissions(t, "contents:write"), protectedRepositories, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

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
	if want := map[string]any{"contents": "read", "metadata": "read"}; !reflect.DeepEqual(inv.response["permissions"], want) {
		t.Errorf("response permissions = %v, want %v", inv.response["permissions"], want)
	}
}

// Claims Set の repository だけが許可 Caller の条件と異なる要求を、Token Issuer を呼ばずに拒否することを確かめる。
// Token Issuer は KMS Signer と GitHub Client を使う唯一の部品のため、呼ばれないことで両方が呼ばれないことを確かめる。
//
//trace:checks AC-AUTHZ-011
func TestHandle_ClaimsSetNotMatchingAllowedCallerRepositoryIsDeniedWithoutTokenIssuer(t *testing.T) {
	const repositoryMarker = "renamed-repository-marker"
	claimsSet := claimsSetOf(t, `{"repository_id":"1234567890","repository":"`+allowedOwnerName+`/`+repositoryMarker+`","ref":"refs/heads/main"}`)
	tokenIssuer := &tokenIssuerStub{}

	inv := handleWith(t, mustNewIssuablePermissions(t, "contents:read"), mustParseProtectedRepositories(t, protectingRepoB), &verifierStub{caller: verifiedCaller(t), claimsSet: claimsSet}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	if tokenIssuer.calls != 0 {
		t.Errorf("Token Issuer calls = %d, want 0", tokenIssuer.calls)
	}
	reason, _ := record["reason"].(string)
	// 許可 Caller の改名を示す理由が、監査記録の reason で読めることを確かめる（Lambda Design の「Audit Record」）
	if want := "policy[0] matches the repository id but not the repository full name"; !strings.Contains(reason, want) {
		t.Errorf("reason = %q, want it to contain %q", reason, want)
	}
	assertHidesProtectedRepositories(t, inv, reason, repositoryMarker, "example-repo")
}

// 保護対象の許可 Caller の Claim の条件を満たさない Claims Set の要求を拒否し、応答と reason に条件の名前と値が出ないことを確かめる。
// Claim の条件の規則は allowedcaller が検証する。ここでは、OIDC Verifier が返した署名検証済みの Claims Set が事前認可の照合に渡ることを確かめる。
//
//trace:checks AC-AUTHZ-018
func TestHandle_ClaimConditionsOfProtectedRepositories(t *testing.T) {
	document := strings.Replace(protectingRepoB, "          ref: refs/heads/main\n", "          ref: refs/heads/main\n          "+claimConditionNameMarker+": "+claimConditionValueMarker+"\n", 1)
	tokenIssuer := &tokenIssuerStub{}

	inv := handleWith(t, mustNewIssuablePermissions(t, "contents:read"), mustParseProtectedRepositories(t, document), &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

	record := inv.assertFailed(t, "authorization_denied")
	if tokenIssuer.calls != 0 {
		t.Errorf("Token Issuer calls = %d, want 0", tokenIssuer.calls)
	}
	reason, _ := record["reason"].(string)
	if want := "but none matches all claim conditions"; !strings.Contains(reason, want) {
		t.Errorf("reason = %q, want it to contain %q", reason, want)
	}
	assertHidesProtectedRepositories(t, inv, reason, claimConditionNameMarker, claimConditionValueMarker)
}

// 一覧を直さずに保護対象を改名した場合と、削除して同じ名前で作り直した場合に、トークンを返さず、失効の結果を監査記録に残すことを確かめる。
//
//trace:checks AC-AUTHZ-012 AC-ISSUANCE-004
func TestHandle_ProtectedRepositoryMismatchFailsVerificationAndRevokes(t *testing.T) {
	tests := []struct {
		name             string
		document         string
		revocationStatus int
		wantReason       string
		wantRevocation   string
	}{
		{
			// 改名前の名前 old-name で保護したまま、新しい名前 repo-b で要求する。名前が一致しないため、事前認可は保護対象として判定しない
			name: "renamed protected repository with successful revocation",
			document: `repositories:
  - repository:
      id: "1234567891"
      name: old-name
    policy: []
`,
			revocationStatus: http.StatusNoContent,
			wantReason:       "repositories[1]: protected repositories[0]",
			wantRevocation:   "succeeded",
		},
		{
			// 作り直す前の Repository ID 9990001 で保護したまま、許可 Caller から同じ名前 repo-b で要求する
			name: "recreated protected repository with failed revocation",
			document: `repositories:
  - repository:
      id: "9990001"
      name: repo-b
    policy:
      - claims:
          repository_id: "1234567890"
          repository: ` + allowedOwnerName + `/example-repo
        permissions:
          contents: read
`,
			revocationStatus: http.StatusInternalServerError,
			wantReason:       "repositories[1]: protected repositories[0]",
			wantRevocation:   "failed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			protectedRepositories := mustParseProtectedRepositories(t, tt.document)
			tokenIssuer, _ := newTokenIssuerRecordingIssuance(t, protectedRepositories, recordedIssuance(), tt.revocationStatus)

			inv := handleWith(t, mustNewIssuablePermissions(t, "contents:read"), protectedRepositories, &verifierStub{caller: verifiedCaller(t), claimsSet: callerClaimsSet(t)}, tokenIssuer, validPayload(t))

			record := inv.assertFailed(t, "issuance_verification_failed")
			if record["revocation"] != tt.wantRevocation {
				t.Errorf("revocation = %v, want %q", record["revocation"], tt.wantRevocation)
			}
			reason, _ := record["reason"].(string)
			if !strings.Contains(reason, tt.wantReason) {
				t.Errorf("reason = %q, want it to contain %q", reason, tt.wantReason)
			}
			assertHidesProtectedRepositories(t, inv, reason, "old-name", "9990001", "1234567891", "repo-b")
		})
	}
}

// assertHidesProtectedRepositories は、応答と監査記録の reason に、保護対象と許可 Caller の ID と名前、権限の上限の水準が入らないことを確かめる。
// 要求の対象は監査記録の request に入るため、ログ全体ではなく reason を調べる。
func assertHidesProtectedRepositories(t *testing.T, inv invocation, reason string, values ...string) {
	t.Helper()
	response := string(marshal(t, inv.response))
	for _, value := range append(values, "1234567890", "write") {
		if strings.Contains(response, value) {
			t.Errorf("response %s contains %q", response, value)
		}
		if strings.Contains(reason, value) {
			t.Errorf("reason %q contains %q", reason, value)
		}
	}
}
