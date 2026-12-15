// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"testing"
)

// Loop-edge tests for the hookspath scanners. The loops range over
// finite input so mutation cannot make them run forever (L-036);
// these cases pin the exact results at each loop edge.

func TestHooksPathOddTrailingBackslash(t *testing.T) {
	cases := map[string]bool{
		"": false, `\`: true, `\\`: false, `\\\`: true,
		`a\\\`: true, `\a`: false, `a\\`: false, "a": false,
	}
	for s, want := range cases {
		if got := hasOddTrailingBackslash(s); got != want {
			t.Fatalf("%q: got %v want %v", s, got, want)
		}
	}
}

func TestHooksPathStripConfigCommentEdges(t *testing.T) {
	cases := []struct {
		in      string
		inQ     bool
		out     string
		outQ    bool
		comment string
	}{
		{`x = "a\"#b" # c`, false, `x = "a\"#b" `, false, "escaped q"},
		{`a\`, true, `a\`, true, "escape at end"},
		{`\"# x`, true, `\"# x`, true, "escaped quote in q"},
		{`"\\"# x`, false, `"\\"`, false, "escaped bs then close"},
		{`x ; y`, false, `x `, false, "semicolon"},
		{`a # b`, true, `a # b`, true, "hash inside quote"},
		{"", true, "", true, "empty"},
	}
	for _, c := range cases {
		out, q := stripConfigComment(c.in, c.inQ)
		if out != c.out || q != c.outQ {
			t.Fatalf("%s: got %q %v want %q %v", c.comment, out, q,
				c.out, c.outQ)
		}
	}
}

func TestHooksPathJoinShellLine(t *testing.T) {
	lines := []string{`a \`, `b \`, "c", `  \`, `# x \`, "y", `z \`}
	cases := []struct {
		i    int
		raw  string
		last int
	}{
		{0, "a b c", 2}, {2, "c", 2}, {3, `  # x \`, 4},
		{4, `# x \`, 4}, {6, `z \`, 6},
	}
	for _, c := range cases {
		raw, last := joinShellLine(lines, c.i)
		if raw != c.raw || last != c.last {
			t.Fatalf("%d: got %q %d want %q %d", c.i, raw, last,
				c.raw, c.last)
		}
	}
}

func TestHooksPathJoinConfigLine(t *testing.T) {
	lines := []string{`x = "a\`, `# b" \`, "c", `d # \`, "e", `f \`}
	cases := []struct {
		i    int
		line string
		last int
	}{
		{0, `x = "a# b" c`, 2}, {2, "c", 2}, {3, "d ", 3},
		{5, `f \`, 5},
	}
	for _, c := range cases {
		line, last := joinConfigLine(lines, c.i)
		if line != c.line || last != c.last {
			t.Fatalf("%d: got %q %d want %q %d", c.i, line, last,
				c.line, c.last)
		}
	}
}

func TestHooksPathReadTokensEdges(t *testing.T) {
	cases := []struct {
		in   string
		toks []string
		ok   bool
	}{
		{`git config --\get `, []string{"git", "config", "--get"}, true},
		{`a\`, []string{`a\`}, true},
		{`a "b\`, nil, false},
		{`a "b\"c" d`, []string{"a", `b"c`, "d"}, true},
		{`a $(`, nil, true},
		{`a $(b) c`, []string{"a", "x", "c"}, true},
		{`a "$(b)" c`, []string{"a", "x", "c"}, true},
		{"config `x` y", nil, false},
	}
	for _, c := range cases {
		toks, ok := hpReadTokens(c.in, false, false)
		if ok != c.ok || !slices.Equal(toks, c.toks) {
			t.Fatalf("%q: got %q %v want %q %v", c.in, toks, ok,
				c.toks, c.ok)
		}
	}
}

// TestHooksPathLastLineWrap pins a trailing "\" on the last line: the
// joins stop at the end of input and keep the first line's number.
func TestHooksPathLastLineWrap(t *testing.T) {
	hp, _, _, _ := hpForms()
	runHPCases(t, []hpCase{
		{"shell last line wrap", "a.sh",
			"echo a\ngit config " + hp + " x \\", 2},
		{"config last line wrap", ".gitconfig",
			"[core]\n  hooksPath = x \\", 2},
		{"config skip joined", ".gitconfig",
			"[core]\n  b = \\\n  c \\\n  hooksPath = x\n", 0},
		{"shell skip joined", "a.sh",
			"echo \\\ngit config " + hp + " x\n", 1},
	})
}
