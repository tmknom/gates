package strictyaml

import (
	"slices"
	"testing"

	yaml "go.yaml.in/yaml/v3"
)

func TestDecodeDocument(t *testing.T) {
	var c Conditions
	if _, ok := decodeDocument("repositories: []\n", &c); !ok || len(c.List()) != 0 {
		t.Errorf("decodeDocument = %v with conditions %q, want true without conditions", ok, c.List())
	}
}

func TestDecodeDocument_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		ok       bool
		want     []string
	}{
		{name: "empty string is not a mapping", document: "", want: []string{"document must be a mapping"}},
		{name: "comment only is not a mapping", document: "# repositories: []\n", want: []string{"document must be a mapping"}},
		{name: "syntax error returns its line without the library message", document: "repositories: []\nsecret: [\n", want: []string{"line 2: is not valid YAML"}},
		{name: "syntax error without a line returns no position", document: "repositories: \x00\n", want: []string{"is not valid YAML"}},
		{name: "second document returns the condition", document: "repositories: []\n---\nrepositories: []\n", ok: true, want: []string{"must be a single document"}},
		{name: "empty second document returns the condition", document: "repositories: []\n---\n", ok: true, want: []string{"must be a single document"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			_, ok := decodeDocument(tt.document, &c)
			if ok != tt.ok {
				t.Errorf("decodeDocument(%q) = %v, want %v", tt.document, ok, tt.ok)
			}
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("decodeDocument(%q) conditions = %q, want %q", tt.document, c.List(), tt.want)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	var c Conditions
	root, ok := Decode("v: a\n", &c)
	if !ok || len(c.List()) != 0 {
		t.Fatalf("Decode = %v with conditions %q, want true without conditions", ok, c.List())
	}
	if fields := ReadFields(root, "", []string{"v"}, &c); len(fields) != 1 || len(c.List()) != 0 {
		t.Errorf("ReadFields of the decoded root = %d fields with conditions %q, want the top-level mapping", len(fields), c.List())
	}
}

func TestDecode_Invalid(t *testing.T) {
	tests := []struct {
		name     string
		document string
		ok       bool
		want     []string
	}{
		{name: "invalid UTF-8 stops before decoding", document: "v: \xff [\n", want: []string{"must be valid UTF-8"}},
		{name: "unreadable document stops", document: "v: [\n", want: []string{"line 1: is not valid YAML"}},
		{name: "text, document count, and tag conditions are all kept", document: "\uFEFFv: !x a\n---\n", ok: true, want: []string{"must not contain a byte order mark", "must be a single document", "line 1: must not have an explicit tag"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			if _, ok := Decode(tt.document, &c); ok != tt.ok {
				t.Errorf("Decode(%q) = %v, want %v", tt.document, ok, tt.ok)
			}
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("Decode(%q) conditions = %q, want %q", tt.document, c.List(), tt.want)
			}
		})
	}
}

// 非特定タグ `!` の付いた値の型とマージキーは、読み取りの関数が確かめる。
func TestScanTags(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []string
	}{
		{name: "untagged scalar has no condition", document: "k: a\n", want: nil},
		{name: "secondary tag on a scalar returns the condition", document: "k: !!str a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "secondary tag on a quoted scalar returns the condition", document: "k: !!int \"1\"\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "local tag returns the condition", document: "k: !x a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "verbatim tag returns the condition", document: "k: !<tag:yaml.org,2002:str> a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on a flow mapping returns the condition", document: "k: !!map {a: b}\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on a flow sequence returns the condition", document: "k: !!seq [a]\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on a block mapping returns the line of the tag", document: "k: !!map\n  a: b\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on a block sequence returns the line of the tag", document: "k: !!seq\n  - a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on the top-level mapping returns the condition", document: "!!map\nk: a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag on a key returns the condition", document: "!!str k: a\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "tag in a nested sequence returns its line", document: "a: b\nc:\n  - d: [e, !x f]\n", want: []string{"line 3: must not have an explicit tag"}},
		{name: "tag after a quoted space and number sign returns the condition", document: "k: {a: \"x #\", b: !!str y}\n", want: []string{"line 1: must not have an explicit tag"}},
		{name: "each line with a tag returns the condition", document: "a: !x b\nc: d\ne: !!str f\n", want: []string{"line 1: must not have an explicit tag", "line 3: must not have an explicit tag"}},
		{name: "non-specific tag on a scalar has no condition", document: "k: ! a\n", want: nil},
		{name: "non-specific tag on an integer has no condition", document: "k: ! 1\n", want: nil},
		{name: "non-specific tag on a quoted scalar has no condition", document: "k: ! \"a\"\n", want: nil},
		{name: "non-specific tag on a flow mapping has no condition", document: "k: ! {a: b}\n", want: nil},
		{name: "non-specific tag on a flow sequence has no condition", document: "k: ! [a]\n", want: nil},
		{name: "non-specific tag on a block mapping has no condition", document: "k: !\n  a: b\n", want: nil},
		{name: "non-specific tag on a block sequence has no condition", document: "k: !\n  - a\n", want: nil},
		{name: "non-specific tag on a key has no condition", document: "! k: a\n", want: nil},
		{name: "verbatim non-specific tag has no condition", document: "k: !<!> a\n", want: nil},
		{name: "non-specific tag after a quoted space and number sign has no condition", document: "k: {a: \"x #\", b: ! y}\n", want: nil},
		{name: "non-specific tag after an anchor has no condition", document: "k: &x ! a\n", want: nil},
		{name: "non-specific tag after multibyte characters has no condition", document: "k: {a: \"あい\", b: ! y}\n", want: nil},
		{name: "exclamation mark in a double-quoted scalar has no condition", document: "k: \"a!b\"\n", want: nil},
		{name: "exclamation mark in a single-quoted scalar has no condition", document: "k: 'a!b'\n", want: nil},
		{name: "exclamation mark inside a plain scalar has no condition", document: "k: a!b\n", want: nil},
		{name: "space, number sign, and exclamation mark in one quoted scalar have no condition", document: "k: \"a #b !c\"\n", want: nil},
		{name: "tag in a comment has no condition", document: "k: a # !!str\n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var root yaml.Node
			if err := yaml.Unmarshal([]byte(tt.document), &root); err != nil {
				t.Fatalf("yaml.Unmarshal(%q) = %v", tt.document, err)
			}
			var c Conditions
			scanTags(&root, &c)
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("scanTags(%q) conditions = %q, want %q", tt.document, c.List(), tt.want)
			}
		})
	}
}
