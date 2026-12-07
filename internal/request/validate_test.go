package request_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/failure"
	"github.com/tmknom/gates/internal/permission"
	"github.com/tmknom/gates/internal/request"
)

const maxPayloadBytes = 16 * 1024

func TestValidate(t *testing.T) {
	token, req, err := request.Validate([]byte(payloadWith("repositories", `["Example-Org/Repo-A","example-org/repo-b"]`)))
	if err != nil {
		t.Fatalf("Validate returned error: %v", err)
	}
	if got, want := token.Expose(), "header.payload.signature"; got != want {
		t.Errorf("UnverifiedOIDCJWT.Expose() = %q, want %q", got, want)
	}
	assertRepositories(t, req.Repositories(), []string{"Example-Org/Repo-A", "example-org/repo-b"})
	assertPermissions(t, req.Permissions(), map[string]string{"contents": "read"})
}

// 許可権限と発行上限に含まれるかは事前認可が判定するため、形式検証は形式を満たす Permissions をそのまま保つ。
func TestValidate_KeepsPermissionsWithoutAuthorizing(t *testing.T) {
	tests := []struct {
		name        string
		payload     string
		permissions map[string]string
	}{
		{name: "multiple permissions with write levels are kept", payload: payloadWith("permissions", `{"contents":"write","issues":"write","metadata":"read"}`), permissions: map[string]string{"contents": "write", "issues": "write", "metadata": "read"}},
		{name: "permission name outside allowed permissions is kept", payload: payloadWith("permissions", `{"members":"read"}`), permissions: map[string]string{"members": "read"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, req, err := request.Validate([]byte(tt.payload))
			if err != nil {
				t.Fatalf("Validate returned error: %v", err)
			}
			assertPermissions(t, req.Permissions(), tt.permissions)
		})
	}
}

func TestValidate_AcceptsBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{name: "payload of exactly 16 KiB is accepted", payload: payloadOfSize(maxPayloadBytes)},
		{name: "500 repositories are accepted", payload: payloadWith("repositories", repositoriesJSON(500))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := request.Validate([]byte(tt.payload)); err != nil {
				t.Errorf("Validate returned error: %v", err)
			}
		})
	}
}

//trace:checks AC-AUTHN-002 AC-AUTHZ-002 AC-AUTHZ-004 AC-AUTHZ-005 AC-AUTHZ-007
func TestValidate_Invalid(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    string
	}{
		// Payload 全体
		{name: "payload over 16 KiB is rejected", payload: payloadOfSize(maxPayloadBytes + 1), want: `invalid request: payload is too large: must be at most 16384 bytes`},
		{name: "empty payload is rejected", payload: ``, want: `invalid request: malformed payload`},
		{name: "truncated JSON is rejected", payload: `{"version":1,`, want: `invalid request: malformed payload`},
		{name: "invalid JSON is rejected", payload: `x`, want: `invalid request: malformed payload`},
		{name: "top-level null is rejected", payload: `null`, want: `invalid request: malformed payload: payload must be a JSON object`},
		{name: "top-level array is rejected", payload: `[1]`, want: `invalid request: malformed payload: payload must be a JSON object`},
		{name: "top-level string is rejected", payload: `"x"`, want: `invalid request: malformed payload: payload must be a JSON object`},
		{name: "top-level number is rejected", payload: `1`, want: `invalid request: malformed payload: payload must be a JSON object`},
		{name: "duplicate top-level key is rejected", payload: `{"version":1,"version":1,"id_token":"t","repositories":["org/repo"],"permissions":{"contents":"read"}}`, want: `invalid request: malformed payload`},
		{name: "duplicate key in permissions is rejected", payload: payloadWith("permissions", `{"contents":"write","contents":"read"}`), want: `invalid request: malformed payload`},
		{name: "invalid UTF-8 is rejected", payload: payloadWith("repositories", "[\"org/repo\xff\"]"), want: `invalid request: malformed payload`},
		{name: "data after the object is rejected", payload: payloadWith("version", `1`) + ` {}`, want: `invalid request: malformed payload`},
		{name: "unknown caller field is rejected", payload: payloadWith("caller", `"org/repo"`), want: `invalid request: payload has an unknown field`},
		{name: "unknown owner_id field is rejected", payload: payloadWith("owner_id", `1`), want: `invalid request: payload has an unknown field`},
		{name: "unknown installation_id field is rejected", payload: payloadWith("installation_id", `1`), want: `invalid request: payload has an unknown field`},
		{name: "unknown api_host field is rejected", payload: payloadWith("api_host", `"https://api.example.com"`), want: `invalid request: payload has an unknown field`},
		{name: "unknown protected_repositories field is rejected", payload: payloadWith("protected_repositories", `"repositories: []\n"`), want: `invalid request: payload has an unknown field`},
		{name: "unknown repository_policy_enforcement field is rejected", payload: payloadWith("repository_policy_enforcement", `false`), want: `invalid request: payload has an unknown field`},
		{name: "unknown repository_policy_path field is rejected", payload: payloadWith("repository_policy_path", `"gates.yaml"`), want: `invalid request: payload has an unknown field`},
		{name: "unknown ref field is rejected", payload: payloadWith("ref", `"main"`), want: `invalid request: payload has an unknown field`},
		{name: "repository_selection for all repositories is rejected", payload: payloadWith("repository_selection", `"all"`), want: `invalid request: payload has an unknown field`},
		{name: "field name in different case is rejected", payload: payloadWith("Version", `1`), want: `invalid request: payload has an unknown field`},

		// version
		{name: "missing version is rejected", payload: payloadWithout("version"), want: `invalid request: version must be the integer 1`},
		{name: "null version is rejected", payload: payloadWith("version", `null`), want: `invalid request: version must be the integer 1`},
		{name: "version 0 is rejected", payload: payloadWith("version", `0`), want: `invalid request: version must be the integer 1`},
		{name: "version 2 is rejected", payload: payloadWith("version", `2`), want: `invalid request: version must be the integer 1`},
		{name: "version 1.0 is rejected", payload: payloadWith("version", `1.0`), want: `invalid request: version must be the integer 1: cannot be decoded as the expected type`},
		{name: "version string is rejected", payload: payloadWith("version", `"1"`), want: `invalid request: version must be the integer 1: cannot be decoded as the expected type`},
		{name: "version boolean is rejected", payload: payloadWith("version", `true`), want: `invalid request: version must be the integer 1: cannot be decoded as the expected type`},

		// id_token
		{name: "missing id_token is rejected", payload: payloadWithout("id_token"), want: `invalid request: id_token must be a non-empty string`},
		{name: "null id_token is rejected", payload: payloadWith("id_token", `null`), want: `invalid request: id_token must be a non-empty string`},
		{name: "non-string id_token is rejected", payload: payloadWith("id_token", `5`), want: `invalid request: id_token must be a non-empty string: cannot be decoded as the expected type`},
		{name: "empty id_token is rejected", payload: payloadWith("id_token", `""`), want: `invalid request: id_token must be a non-empty string`},

		// repositories
		{name: "missing repositories is rejected", payload: payloadWithout("repositories"), want: `invalid request: invalid repositories: must have 1 to 500 items`},
		{name: "null repositories is rejected", payload: payloadWith("repositories", `null`), want: `invalid request: invalid repositories: must have 1 to 500 items`},
		{name: "non-array repositories is rejected", payload: payloadWith("repositories", `"org/repo"`), want: `invalid request: invalid repositories: cannot be decoded as the expected type`},
		{name: "empty repositories is rejected", payload: payloadWith("repositories", `[]`), want: `invalid request: invalid repositories: must have 1 to 500 items`},
		{name: "non-string element is rejected", payload: payloadWith("repositories", `[7]`), want: `invalid request: invalid repositories: cannot be decoded as the expected type`},
		{name: "null element is rejected", payload: payloadWith("repositories", `[null]`), want: `invalid request: invalid repositories: repositories[0]: invalid full name: must be in the form owner/repo`},
		{name: "element without slash is rejected", payload: payloadWith("repositories", `["repo"]`), want: `invalid request: invalid repositories: repositories[0]: invalid full name: must be in the form owner/repo`},
		{name: "empty owner name is rejected", payload: payloadWith("repositories", `["/repo"]`), want: `invalid request: invalid repositories: repositories[0]: invalid full name: invalid owner name: must not be empty`},
		{name: "owner name with underscore is rejected", payload: payloadWith("repositories", `["org/repo","ex_ample/repo"]`), want: `invalid request: invalid repositories: repositories[1]: invalid full name: invalid owner name: must consist of ASCII letters, digits, or '-'`},
		{name: "repository name with a second slash is rejected", payload: payloadWith("repositories", `["org/re/po"]`), want: `invalid request: invalid repositories: repositories[0]: invalid full name: repository name must consist of ASCII letters, digits, '-', '_', or '.'`},
		{name: "empty repository name is rejected", payload: payloadWith("repositories", `["org/"]`), want: `invalid request: invalid repositories: repositories[0]: invalid full name: repository name must be 1 to 100 characters`},
		{name: "501 repositories is rejected", payload: payloadWith("repositories", repositoriesJSON(501)), want: `invalid request: invalid repositories: must have 1 to 500 items`},
		{name: "duplicate full names is rejected", payload: payloadWith("repositories", `["org/repo","org/repo"]`), want: `invalid request: invalid repositories: repositories[1] duplicates repositories[0]`},
		{name: "full names differing only in case is rejected", payload: payloadWith("repositories", `["org/repo","ORG/REPO"]`), want: `invalid request: invalid repositories: repositories[1] duplicates repositories[0]`},

		// permissions
		{name: "missing permissions is rejected", payload: payloadWithout("permissions"), want: `invalid request: invalid permissions: malformed permissions: must not be empty`},
		{name: "null permissions is rejected", payload: payloadWith("permissions", `null`), want: `invalid request: invalid permissions: malformed permissions: must not be empty`},
		{name: "non-object permissions is rejected", payload: payloadWith("permissions", `["contents"]`), want: `invalid request: invalid permissions: cannot be decoded as the expected type`},
		{name: "empty permissions is rejected", payload: payloadWith("permissions", `{}`), want: `invalid request: invalid permissions: malformed permissions: must not be empty`},
		{name: "uppercase permission name is rejected", payload: payloadWith("permissions", `{"Contents":"read"}`), want: `invalid request: invalid permissions: malformed permissions: permission name must be 1 to 64 lowercase ASCII letters or '_'`},
		{name: "non-string level is rejected", payload: payloadWith("permissions", `{"contents":1}`), want: `invalid request: invalid permissions: cannot be decoded as the expected type`},
		{name: "null level is rejected", payload: payloadWith("permissions", `{"contents":null}`), want: `invalid request: invalid permissions: malformed permissions: permission level must be 1 to 64 lowercase ASCII letters or '_'`},
		{name: "empty level is rejected", payload: payloadWith("permissions", `{"contents":""}`), want: `invalid request: invalid permissions: malformed permissions: permission level must be 1 to 64 lowercase ASCII letters or '_'`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := request.Validate([]byte(tt.payload))
			// どの規則で拒否しても、失敗の種別は入力不正である
			f, ok := errors.AsType[failure.Failure](err)
			if !ok || f.Kind() != failure.KindInvalidRequest {
				t.Fatalf("Validate error = %v, want a failure of %v", err, failure.KindInvalidRequest)
			}
			if got := f.Error(); got != tt.want {
				t.Errorf("Validate error = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestValidate_ErrorDoesNotContainPayload は、資格情報の非記録（QR-004）のため、Payload の断片がエラー文言に出ないことを確かめる。
func TestValidate_ErrorDoesNotContainPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{name: "id_token is not in error message", payload: strings.Replace(payloadWith("id_token", `"secret"`), `"version":1`, `"version":2`, 1)},
		{name: "unknown field name is not in error message", payload: payloadWith("secret", `1`)},
		{name: "duplicate key name is not in error message", payload: payloadWith("permissions", `{"secret":"read","secret":"read"}`)},
		{name: "permission name with wrong type is not in error message", payload: payloadWith("permissions", `{"secret":1}`)},
		{name: "invalid repository element is not in error message", payload: payloadWith("repositories", `["secret!/repo"]`)},
		{name: "invalid character is not in error message", payload: payloadWith("version", `1`) + ` secret`},
		{name: "number literal is not in error message", payload: payloadWith("version", `12345.5`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := request.Validate([]byte(tt.payload))
			if err == nil {
				t.Fatalf("Validate(%s) returned no error", tt.payload)
			}
			for _, fragment := range []string{"secret", "12345"} {
				if strings.Contains(err.Error(), fragment) {
					t.Errorf("error message %q contains the payload fragment %q", err.Error(), fragment)
				}
			}
		})
	}
}

// payloadWithout は、正当な Payload から name のフィールドを除く。
func payloadWithout(name string) string {
	members := make([]string, 0, len(payloadFields))
	for _, f := range payloadFields {
		if f.name != name {
			members = append(members, member(f.name, f.value))
		}
	}
	return "{" + strings.Join(members, ",") + "}"
}

// repositoriesJSON は、org/repo-0 から始まる n 件の完全名の配列を返す。
func repositoriesJSON(n int) string {
	names := make([]string, n)
	for i := range n {
		names[i] = fmt.Sprintf(`"org/repo-%d"`, i)
	}
	return "[" + strings.Join(names, ",") + "]"
}

// payloadOfSize は、id_token の長さを調整して size バイトちょうどの正当な形の Payload を返す。
func payloadOfSize(size int) string {
	padding := size - len(payloadWith("id_token", `""`))
	return payloadWith("id_token", `"`+strings.Repeat("a", padding)+`"`)
}

func assertPermissions(t *testing.T, got permission.Permissions, want map[string]string) {
	t.Helper()
	w, err := permission.NewPermissions(want)
	if err != nil {
		t.Fatalf("NewPermissions(%v) returned error: %v", want, err)
	}
	if !got.Equal(w) {
		t.Errorf("Permissions() is not equal to %v", want)
	}
}
