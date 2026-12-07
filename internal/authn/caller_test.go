package authn

import (
	"strings"
	"testing"

	"github.com/tmknom/gates/internal/caller"
	"github.com/tmknom/gates/internal/failure"
)

const maxInt64 = "9223372036854775807"

//trace:checks AC-AUTHZ-001
func TestCallerFromClaims(t *testing.T) {
	defaultCaller := newCaller(t, 11, 22, 33, 2, validAttributes())
	withAttributes := func(change func(*caller.WorkflowTriggerAttributes)) caller.Caller {
		attributes := validAttributes()
		change(&attributes)
		return newCaller(t, 11, 22, 33, 2, attributes)
	}
	tests := []struct {
		name   string
		claims map[string]any
		want   caller.Caller
	}{
		{
			name:   "valid claims return caller",
			claims: validClaims(),
			want:   defaultCaller,
		},
		{
			name:   "sub with environment returns caller",
			claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@22:environment:production"}),
			want:   defaultCaller,
		},
		{
			name:   "sub with pull_request returns caller",
			claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@22:pull_request"}),
			want:   defaultCaller,
		},
		{
			name:   "sub with nothing after colon returns caller",
			claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@22:"}),
			want:   defaultCaller,
		},
		{
			name:   "names in sub are not compared",
			claims: claimsWith(map[string]any{"sub": "repo:other@11/another@22:ref:refs/heads/main"}),
			want:   defaultCaller,
		},
		{
			// 認証は名前を照合しないため、区切りは最初の / と、その後の最初の : で決まる
			name:   "colon in owner name and slash in repository name return caller",
			claims: claimsWith(map[string]any{"sub": "repo:oc:to@11/ap/p@22:pull_request"}),
			want:   defaultCaller,
		},
		{
			name: "all workflow trigger attributes missing return caller",
			claims: claimsWithout("actor", "actor_id", "event_name", "ref", "sha",
				"workflow_ref", "job_workflow_ref", "environment"),
			want: newCaller(t, 11, 22, 33, 2, caller.WorkflowTriggerAttributes{}),
		},
		{
			name:   "null workflow trigger attribute is treated as missing",
			claims: claimsWith(map[string]any{"environment": nil}),
			want:   withAttributes(func(a *caller.WorkflowTriggerAttributes) { a.Environment = "" }),
		},
		{
			name:   "number workflow trigger attribute is treated as missing",
			claims: claimsWith(map[string]any{"environment": 42}),
			want:   withAttributes(func(a *caller.WorkflowTriggerAttributes) { a.Environment = "" }),
		},
		{
			name:   "workflow trigger attribute is kept without interpretation",
			claims: claimsWith(map[string]any{"environment": "line1\nline2\"quoted\""}),
			want:   withAttributes(func(a *caller.WorkflowTriggerAttributes) { a.Environment = "line1\nline2\"quoted\"" }),
		},
		{
			name:   "sub of 255 characters returns caller",
			claims: claimsWith(map[string]any{"sub": subjectOfLength(255)}),
			want:   defaultCaller,
		},
		{
			name: "ids at the int64 limit return caller",
			claims: claimsWith(map[string]any{
				"sub":                 "repo:octo@" + maxInt64 + "/app@" + maxInt64 + ":pull_request",
				"repository_owner_id": maxInt64,
				"repository_id":       maxInt64,
				"run_id":              maxInt64,
				"run_attempt":         maxInt64,
			}),
			want: newCaller(t, 1<<63-1, 1<<63-1, 1<<63-1, 1<<63-1, validAttributes()),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := callerFromClaims(marshalClaims(t, tt.claims))
			if err != nil {
				t.Fatalf("callerFromClaims returned error: %v", err)
			}
			if got != tt.want {
				t.Errorf("callerFromClaims() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

//trace:checks AC-AUTHN-002
func TestCallerFromClaims_InvalidClaims(t *testing.T) {
	tests := []struct {
		name   string
		claims map[string]any
	}{
		{name: "missing sub returns authentication failure", claims: claimsWithout("sub")},
		{name: "number sub returns authentication failure", claims: claimsWith(map[string]any{"sub": 11})},
		{name: "sub of 256 characters returns authentication failure", claims: claimsWith(map[string]any{"sub": subjectOfLength(256)})},
		// 255 バイトに収まる長さで、文字数ではなく文字種で拒否されることを確かめる
		{name: "sub with a non ASCII character returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@22:environment:é"})},
		{name: "name only sub returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo/app:ref:refs/heads/main"})},
		{name: "sub without repo prefix returns authentication failure", claims: claimsWith(map[string]any{"sub": "repository:octo@11/app@22:ref:refs/heads/main"})},
		{name: "sub without slash returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11:pull_request"})},
		{name: "sub without colon after repository part returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@22"})},
		{name: "sub with empty owner name returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:@11/app@22:pull_request"})},
		{name: "sub with empty repository name returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11/@22:pull_request"})},
		{name: "sub with empty owner id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@/app@22:pull_request"})},
		{name: "sub with empty repository id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@:pull_request"})},
		{name: "sub with two at signs in owner part returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@9@11/app@22:pull_request"})},
		{name: "sub with non numeric owner id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@abc/app@22:pull_request"})},
		{name: "sub with leading zero owner id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@011/app@22:pull_request"})},
		{name: "sub owner id different from repository_owner_id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@99/app@22:pull_request"})},
		{name: "sub repository id different from repository_id returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@11/app@99:pull_request"})},
		{name: "missing repository_owner_id returns authentication failure", claims: claimsWithout("repository_owner_id")},
		{name: "missing repository_id returns authentication failure", claims: claimsWithout("repository_id")},
		{name: "missing run_id returns authentication failure", claims: claimsWithout("run_id")},
		{name: "missing run_attempt returns authentication failure", claims: claimsWithout("run_attempt")},
		{name: "empty id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": ""})},
		{name: "negative id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "-1"})},
		{name: "signed id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "+11"})},
		{name: "leading zero id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "011"})},
		{name: "hexadecimal id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "0x1F"})},
		{name: "exponent id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "1e3"})},
		{name: "full width id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "１１"})},
		{name: "id over int64 returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": "9223372036854775808"})},
		{name: "number id returns authentication failure", claims: claimsWith(map[string]any{"repository_owner_id": 11})},
		{name: "number repository_id returns authentication failure", claims: claimsWith(map[string]any{"repository_id": 22})},
		{name: "number run_id returns authentication failure", claims: claimsWith(map[string]any{"run_id": 33})},
		{name: "number run_attempt returns authentication failure", claims: claimsWith(map[string]any{"run_attempt": 2})},
		{name: "zero id matching sub returns authentication failure", claims: claimsWith(map[string]any{"sub": "repo:octo@0/app@22:pull_request", "repository_owner_id": "0"})},
		{name: "upper case claim name is not read and returns authentication failure", claims: map[string]any{
			"sub": "repo:octo@11/app@22:pull_request", "REPOSITORY_OWNER_ID": "11", "repository_id": "22", "run_id": "33", "run_attempt": "2",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := callerFromClaims(marshalClaims(t, tt.claims))
			if !hasKind(err, failure.KindAuthenticationFailure) {
				t.Fatalf("callerFromClaims() error = %v, want %v", err, failure.KindAuthenticationFailure)
			}
			for name, value := range tt.claims {
				if s, ok := value.(string); ok && s != "" && strings.Contains(err.Error(), s) {
					t.Errorf("error %q contains the value of claim %s", err, name)
				}
			}
			for _, fragment := range []string{"octo", "app@", "abc"} {
				if strings.Contains(err.Error(), fragment) {
					t.Errorf("error %q contains the fragment %q of sub", err, fragment)
				}
			}
		})
	}
}

// 拒否の理由の条件は ID と sub の部分ごとに持つため、判定した ID や部分と、条件が名指すものが食い違えば失敗させる。
func TestCallerFromClaims_IDReasonNamesTheID(t *testing.T) {
	tests := []struct {
		name   string
		claims map[string]any
		want   string
	}{
		{name: "leading zero repository_owner_id", claims: map[string]any{"repository_owner_id": "011"}, want: "repository_owner_id must not have leading zeros"},
		{name: "non decimal repository_owner_id", claims: map[string]any{"repository_owner_id": "x"}, want: "repository_owner_id must be an unsigned decimal integer that fits in int64"},
		{name: "leading zero repository_id", claims: map[string]any{"repository_id": "022"}, want: "repository_id must not have leading zeros"},
		{name: "non decimal repository_id", claims: map[string]any{"repository_id": "x"}, want: "repository_id must be an unsigned decimal integer that fits in int64"},
		{name: "leading zero run_id", claims: map[string]any{"run_id": "033"}, want: "run_id must not have leading zeros"},
		{name: "non decimal run_id", claims: map[string]any{"run_id": "x"}, want: "run_id must be an unsigned decimal integer that fits in int64"},
		{name: "leading zero run_attempt", claims: map[string]any{"run_attempt": "02"}, want: "run_attempt must not have leading zeros"},
		{name: "non decimal run_attempt", claims: map[string]any{"run_attempt": "x"}, want: "run_attempt must be an unsigned decimal integer that fits in int64"},
		{name: "sub owner without at sign", claims: map[string]any{"sub": "repo:octo/app@22:pull_request"}, want: "sub owner must have exactly one at sign"},
		{name: "sub owner without name", claims: map[string]any{"sub": "repo:@11/app@22:pull_request"}, want: "sub owner must have a name"},
		{name: "leading zero sub owner id", claims: map[string]any{"sub": "repo:octo@011/app@22:pull_request"}, want: "sub owner id must not have leading zeros"},
		{name: "non decimal sub owner id", claims: map[string]any{"sub": "repo:octo@x/app@22:pull_request"}, want: "sub owner id must be an unsigned decimal integer that fits in int64"},
		{name: "sub repository without at sign", claims: map[string]any{"sub": "repo:octo@11/app:pull_request"}, want: "sub repository must have exactly one at sign"},
		{name: "sub repository without name", claims: map[string]any{"sub": "repo:octo@11/@22:pull_request"}, want: "sub repository must have a name"},
		{name: "leading zero sub repository id", claims: map[string]any{"sub": "repo:octo@11/app@022:pull_request"}, want: "sub repository id must not have leading zeros"},
		{name: "non decimal sub repository id", claims: map[string]any{"sub": "repo:octo@11/app@x:pull_request"}, want: "sub repository id must be an unsigned decimal integer that fits in int64"},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure naming it", func(t *testing.T) {
			_, err := callerFromClaims(marshalClaims(t, claimsWith(tt.claims)))

			if want := "authentication failure: " + tt.want; err == nil || err.Error() != want {
				t.Errorf("callerFromClaims() error = %v, want %q", err, want)
			}
		})
	}
}

// 拒否の理由の条件は定数の文字列のため、Caller の不変条件の違反の文言を写している。どの ID が違反したかを取り違えるか、文言が食い違えば失敗させる
func TestCallerFromClaims_InvalidCallerReasonMatchesCallerError(t *testing.T) {
	tests := []struct {
		name   string
		claims map[string]any
		ids    [4]int64
	}{
		{name: "zero owner id", claims: map[string]any{"sub": "repo:octo@0/app@22:pull_request", "repository_owner_id": "0"}, ids: [4]int64{0, 22, 33, 2}},
		{name: "zero repository id", claims: map[string]any{"sub": "repo:octo@11/app@0:pull_request", "repository_id": "0"}, ids: [4]int64{11, 0, 33, 2}},
		{name: "zero run_id", claims: map[string]any{"run_id": "0"}, ids: [4]int64{11, 22, 0, 2}},
		{name: "zero run_attempt", claims: map[string]any{"run_attempt": "0"}, ids: [4]int64{11, 22, 33, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name+" returns authentication failure with the caller error", func(t *testing.T) {
			_, callerErr := caller.NewCaller(tt.ids[0], tt.ids[1], tt.ids[2], tt.ids[3], validAttributes())
			if callerErr == nil {
				t.Fatal("NewCaller returned no error")
			}

			_, err := callerFromClaims(marshalClaims(t, claimsWith(tt.claims)))

			if !hasKind(err, failure.KindAuthenticationFailure) {
				t.Fatalf("callerFromClaims() error = %v, want kind %v", err, failure.KindAuthenticationFailure)
			}
			if want := "authentication failure: " + callerErr.Error(); err.Error() != want {
				t.Errorf("callerFromClaims() error = %q, want %q", err.Error(), want)
			}
		})
	}
}

func TestCallerFromClaims_AttributeOutOfNumberRangeIsTreatedAsMissing(t *testing.T) {
	attributes := validAttributes()
	attributes.Environment = ""
	want := newCaller(t, 11, 22, 33, 2, attributes)
	raw := strings.Replace(string(marshalClaims(t, validClaims())), `"environment":"production"`, `"environment":1e999`, 1)
	got, err := callerFromClaims([]byte(raw))
	if err != nil {
		t.Fatalf("callerFromClaims returned error: %v", err)
	}
	if got != want {
		t.Errorf("callerFromClaims() = %+v, want %+v", got, want)
	}
}

func TestCallerFromClaims_UndecodableClaims(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "array returns authentication failure", raw: `[]`},
		{name: "malformed json returns authentication failure", raw: `{"sub":`},
		{name: "invalid utf-8 in an unread claim returns authentication failure", raw: validClaimsAnd(t, "\"other\":\"\xff\"")},
		{name: "duplicate id claim returns authentication failure", raw: validClaimsAnd(t, `"repository_owner_id":"11"`)},
		{name: "duplicate unread claim returns authentication failure", raw: validClaimsAnd(t, `"secret":1,"secret":2`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := callerFromClaims([]byte(tt.raw))
			if !hasKind(err, failure.KindAuthenticationFailure) {
				t.Fatalf("callerFromClaims() error = %v, want %v", err, failure.KindAuthenticationFailure)
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("error %q contains a fragment of the claims", err)
			}
		})
	}
}

// subjectOfLength は、validClaims の ID と一致する不変形式の sub を、ref を伸ばして length 文字にする。
func subjectOfLength(length int) string {
	const prefix = "repo:octo@11/app@22:ref:refs/heads/"
	return prefix + strings.Repeat("a", length-len(prefix))
}
