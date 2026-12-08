package strictyaml

import (
	"slices"
	"testing"
)

func TestReadStringPairs(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     []StringPair
	}{
		{name: "unquoted and quoted values are read in written order", document: "v: {repository_id: \"100\", repository: tmknom/deploy-tools, 'ref': \"refs/heads/main\"}\n", want: []StringPair{{Key: "repository_id", Value: "100"}, {Key: "repository", Value: "tmknom/deploy-tools"}, {Key: "ref", Value: "refs/heads/main"}}},
		{name: "empty string value is read", document: "v: {environment: \"\"}\n", want: []StringPair{{Key: "environment", Value: ""}}},
		{name: "exclamation marks in quoted keys and values are read", document: "v: {\"a!b\": \"!x #y !!str\", 'c!': 'd!'}\n", want: []StringPair{{Key: "a!b", Value: "!x #y !!str"}, {Key: "c!", Value: "d!"}}},
		{name: "upper case, symbols, and non-ASCII are read", document: "v: {Ref/Ä-é: \"Ünïcode/値 *\"}\n", want: []StringPair{{Key: "Ref/Ä-é", Value: "Ünïcode/値 *"}}},
		{name: "duplicate keys differing only in quotes are read as written", document: "v: {ref: main, \"ref\": dev}\n", want: []StringPair{{Key: "ref", Value: "main"}, {Key: "ref", Value: "dev"}}},
		{name: "empty mapping is read as no pairs", document: "v: {}\n", want: []StringPair{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c Conditions
			got, ok := ReadStringPairs(value(t, tt.document), "p", &c)
			if !ok || !slices.Equal(got, tt.want) || len(c.List()) != 0 {
				t.Errorf("ReadStringPairs = %q, %v with conditions %q, want %q", got, ok, c.List(), tt.want)
			}
		})
	}
}

func TestReadStringPairs_MissingValueHasNoCondition(t *testing.T) {
	var c Conditions
	if _, ok := ReadStringPairs(Node{}, "p", &c); ok {
		t.Error("ReadStringPairs ok = true, want false")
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
			if _, ok := ReadStringPairs(value(t, tt.document), "p", &c); ok {
				t.Error("ReadStringPairs ok = true, want false")
			}
			if !slices.Equal(c.List(), tt.want) {
				t.Errorf("conditions = %q, want %q", c.List(), tt.want)
			}
		})
	}
}
