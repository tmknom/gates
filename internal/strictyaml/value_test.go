package strictyaml

import (
	"slices"
	"testing"

	"github.com/tmknom/gates/internal/permission"
)

func TestReadRepositoryID(t *testing.T) {
	var c Conditions
	got, ok := ReadRepositoryID(value(t, "v: \"100\"\n"), "p", &c)
	if !ok || got.Int64() != 100 || len(c.List()) != 0 {
		t.Errorf("ReadRepositoryID = %d, %v with conditions %q, want 100", got.Int64(), ok, c.List())
	}
}

func TestReadRepositoryID_Invalid(t *testing.T) {
	const idFormat = "p must be a positive decimal integer without a sign or leading zeros that fits in int64"
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "unquoted id is not read", document: "v: 100\n", want: "p must be a quoted string"},
		{name: "zero id", document: "v: \"0\"\n", want: idFormat},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			if _, ok := ReadRepositoryID(value(t, tt.document), "p", &c); ok {
				t.Error("ReadRepositoryID ok = true, want false")
			}
			if want := []string{tt.want}; !slices.Equal(c.List(), want) {
				t.Errorf("conditions = %q, want %q", c.List(), want)
			}
		})
	}
}

func TestReadRepositoryName(t *testing.T) {
	var c Conditions
	got, ok := ReadRepositoryName(value(t, "v: deploy-tools\n"), "p", &c)
	if !ok || got != "deploy-tools" || len(c.List()) != 0 {
		t.Errorf("ReadRepositoryName = %q, %v with conditions %q, want %q", got, ok, c.List(), "deploy-tools")
	}
}

func TestReadRepositoryName_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "integer is not a string", document: "v: 1\n", want: "p must be a string"},
		{name: "name with owner", document: "v: secret/value\n", want: "p must consist of ASCII letters, digits, '-', '_', or '.'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			if _, ok := ReadRepositoryName(value(t, tt.document), "p", &c); ok {
				t.Error("ReadRepositoryName ok = true, want false")
			}
			if want := []string{tt.want}; !slices.Equal(c.List(), want) {
				t.Errorf("conditions = %q, want %q", c.List(), want)
			}
		})
	}
}

func TestReadLimit(t *testing.T) {
	var c Conditions
	limit := ReadLimit(value(t, "v: {contents: write, 'pull_requests': \"read\"}\n"), "p", &c)
	if len(c.List()) != 0 {
		t.Fatalf("conditions = %q, want none", c.List())
	}
	if !permission.UnionContains([]permission.Limit{limit}, mustNewPermissions(t, map[string]string{"contents": "write", "pull_requests": "read"})) {
		t.Error("limit does not contain contents:write and pull_requests:read")
	}
	if permission.UnionContains([]permission.Limit{limit}, mustNewPermissions(t, map[string]string{"pull_requests": "write"})) {
		t.Error("limit contains pull_requests:write")
	}
}

// 権限の上限は書かれた順の組の位置で誤りを示すため、YAML として読めない組があれば作らず、残りの組の誤りを報告しない
func TestReadLimit_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "sequence is not a mapping", document: "v: []\n", want: []string{"p must be a mapping"}},
		{name: "empty permissions", document: "v: {}\n", want: []string{"p: invalid permission limit: must have at least one permission entry"}},
		{name: "duplicate permission name differing only in quotes", document: "v: {contents: read, \"contents\": write}\n", want: []string{"p: invalid permission limit: entries[1] is a duplicate permission name"}},
		{name: "value that is not a string", document: "v: {contents: 1, issues: write, pull_requests: READ}\n", want: []string{"p: entries[0] has a value that is not a string"}},
		{name: "alias value", document: "a: &l write\nv: {contents: *l, issues: write}\n", want: []string{"line 2: must not be an alias"}},
		{name: "key that is not a string", document: "v: {1: write, issues: write}\n", want: []string{"p has a key that is not a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			limit := ReadLimit(value(t, tt.document), "p", &c)
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("conditions = %q, want %q", c.List(), tt.want)
			}
			if permission.UnionContains([]permission.Limit{limit}, mustNewPermissions(t, map[string]string{"issues": "write"})) {
				t.Error("limit was built from the readable pairs")
			}
		})
	}
}

func TestReadLimit_MissingValueHasNoCondition(t *testing.T) {
	var c Conditions
	ReadLimit(Node{}, "p", &c)
	if len(c.List()) != 0 {
		t.Errorf("conditions = %q, want none", c.List())
	}
}

func TestReadClaimCondition(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []ClaimConditionPair
	}{
		{name: "unquoted and quoted values are read in written order", document: "v: {repository_id: \"100\", repository: tmknom/deploy-tools, 'ref': \"refs/heads/main\"}\n", want: []ClaimConditionPair{{Name: "repository_id", Value: "100"}, {Name: "repository", Value: "tmknom/deploy-tools"}, {Name: "ref", Value: "refs/heads/main"}}},
		{name: "empty string value is read", document: "v: {environment: \"\"}\n", want: []ClaimConditionPair{{Name: "environment", Value: ""}}},
		{name: "upper case, symbols, and non-ASCII are read", document: "v: {Ref/Ä-é: \"Ünïcode/値 *\"}\n", want: []ClaimConditionPair{{Name: "Ref/Ä-é", Value: "Ünïcode/値 *"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			got, ok := ReadClaimCondition(value(t, tt.document), "p", &c)
			if !ok || !slices.Equal(got, tt.want) || len(c.List()) != 0 {
				t.Errorf("ReadClaimCondition = %q, %v with conditions %q, want %q", got, ok, c.List(), tt.want)
			}
		})
	}
}

func TestReadClaimCondition_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "value that is not a string hides the empty claims", document: "v: {ref: true}\n", want: []string{"p: entries[0] has a value that is not a string"}},
		{name: "empty claims", document: "v: {}\n", want: []string{"p must have at least one claim"}},
		{name: "duplicate name differing only in quotes", document: "v: {ref: main, x: a, \"ref\": dev}\n", want: []string{"p: entries[2] is a duplicate claim name"}},
		{name: "key that is not a string hides the duplicate", document: "v: {1: a, ref: main, ref: dev}\n", want: []string{"p has a key that is not a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			if _, ok := ReadClaimCondition(value(t, tt.document), "p", &c); ok {
				t.Error("ReadClaimCondition ok = true, want false")
			}
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("conditions = %q, want %q", c.List(), tt.want)
			}
		})
	}
}

func TestReadClaimCondition_MissingValueHasNoCondition(t *testing.T) {
	var c Conditions
	if _, ok := ReadClaimCondition(Node{}, "p", &c); ok {
		t.Error("ReadClaimCondition ok = true, want false")
	}
	if len(c.List()) != 0 {
		t.Errorf("conditions = %q, want none", c.List())
	}
}

// 書かれた順の組の位置で誤りを示すため、YAML として読めない組があれば、読めた組があっても ok に false を返す
func TestReadStringPairs_NotRead(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "integer value is not a string", document: "v: {repository_id: 100, ref: main}\n", want: []string{"p: entries[0] has a value that is not a string"}},
		{name: "key without a value is not a string", document: "v:\n  environment:\n", want: []string{"p: entries[0] has a value that is not a string"}},
		{name: "each value that is not a string shows its position", document: "v: {a: 1, b: x, c: true}\n", want: []string{"p: entries[0] has a value that is not a string", "p: entries[2] has a value that is not a string"}},
		{name: "position counts a pair whose key is not a string", document: "v: {1: a, ref: true}\n", want: []string{"p has a key that is not a string", "p: entries[1] has a value that is not a string"}},
		{name: "alias value", document: "a: &r main\nv: {ref: *r, x: y}\n", want: []string{"line 2: must not be an alias"}},
		{name: "key that is not a string", document: "v: {1: a, ref: main}\n", want: []string{"p has a key that is not a string"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			if _, ok := readStringPairs(value(t, tt.document), "p", &c); ok {
				t.Error("readStringPairs ok = true, want false")
			}
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("conditions = %q, want %q", c.List(), tt.want)
			}
		})
	}
}
