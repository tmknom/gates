package strictyaml

import (
	"strings"
	"unicode/utf8"
)

// scanText は、YAML として解析する前の文字列で、文字の符号化の条件と、構文木に残らないディレクティブを確かめる。
// UTF-8 として正しくなければ、以降の判定の位置が意味を持たないため false を返し、ほかの条件は集めて true を返す。
func scanText(document string, c *Conditions) bool {
	if !utf8.ValidString(document) {
		c.Add("must be valid UTF-8")
		return false
	}
	if strings.ContainsRune(document, '\uFEFF') {
		c.Add("must not contain a byte order mark")
	}
	if strings.ContainsAny(document, "\u0085\u2028\u2029") {
		c.Add("must not contain NEL, LS, or PS")
	}
	for i, line := range lines(document) {
		if strings.HasPrefix(line, "%") {
			c.Add("line %d: must not have a directive", i+1)
		}
	}
	return true
}

// lines は、YAML 1.2.2 の改行（CRLF、CR、LF）で行に分ける。NEL、LS、PS は改行として扱わず、文字の符号化の条件で拒否する。
func lines(document string) []string {
	return strings.Split(strings.ReplaceAll(strings.ReplaceAll(document, "\r\n", "\n"), "\r", "\n"), "\n")
}
