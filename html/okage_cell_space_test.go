package html

import (
	"strings"
	"testing"
)

// This file ports no test of tinyhtml5. It tests the white space of a table
// cell and of a caption (D126).

// TestSpaceInCell compares the tree of a cell and of a caption with the tree
// of the HTML standard, which Chromium gives too: the newline right after
// <pre>, <listing> and <textarea> is dropped, and only that newline, and
// white space opens the formatting elements again.
func TestSpaceInCell(t *testing.T) {
	const table = "<table><tr>"
	for _, tt := range []struct {
		name, input, want string
	}{
		{"pre", table + "<td><pre>\nab\n\nc", "<td>\n  <pre>\n    \"ab\n\nc\""},
		{"pre in th", table + "<th><pre>\nab", "<th>\n  <pre>\n    \"ab\""},
		{"two newlines", table + "<td><pre>\n\nab", "<td>\n  <pre>\n    \"\nab\""},
		{"spaces", table + "<td><pre>\n  ab", "<td>\n  <pre>\n    \"  ab\""},
		{"no newline", table + "<td><pre> \nab", "<td>\n  <pre>\n    \" \nab\""},
		{"only a newline", table + "<td><pre>\n</pre>x", "<td>\n  <pre>\n  \"x\""},
		{"a later newline", table + "<td><pre><b>\nab", "<td>\n  <pre>\n    <b>\n      \"\nab\""},
		{"listing", table + "<td><listing>\nab", "<td>\n  <listing>\n    \"ab\""},
		{"textarea", table + "<td><textarea>\nab</textarea>", "<td>\n  <textarea>\n    \"ab\""},
		{"a newline outside pre", table + "<td>\nab", "<td>\n  \"\nab\""},
		{"formatting", table + "<td><p><b>x</p> <p>y", "<td>\n  <p>\n    <b>\n      \"x\"\n  <b>\n    \" \"\n    <p>\n      \"y\""},
		{"caption", "<table><caption><pre>\nab", "<caption>\n  <pre>\n    \"ab\""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := outline(parseTestInput(tt.input, ""))
			name, _, _ := strings.Cut(tt.want, "\n")
			i := strings.Index(out, name)
			if i < 0 {
				t.Fatalf("the tree has no %s:\n%s", name, out)
			}
			// Take the indent of the cell from each line of the tree.
			indent := i - strings.LastIndex(out[:i], "\n") - 1
			got := strings.ReplaceAll(out[i:], "\n"+strings.Repeat(" ", indent), "\n")
			if got != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}
