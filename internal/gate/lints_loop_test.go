// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"testing"
)

// TestLintsLoopTomlKeyEdges pins tomlKey at the loop edges: the empty
// key, a trailing dot, a leading dot, and a quoted dot.
func TestLintsLoopTomlKeyEdges(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", []string{""}},
		{"a", []string{"a"}},
		{"a.", []string{"a", ""}},
		{".a", []string{"", "a"}},
		{`"a.b".c`, []string{"a.b", "c"}},
		{`'x' . y`, []string{"x", "y"}},
		{`"open.`, []string{`"open.`}},
	}
	for _, c := range cases {
		if got := tomlKey(c.in); !slices.Equal(got, c.want) {
			t.Errorf("tomlKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestLintsLoopIndexAndBrackets pins the scan loops at the first and
// last byte and on empty input.
func TestLintsLoopIndexAndBrackets(t *testing.T) {
	idx := []struct {
		in   string
		want int
	}{
		{"", -1}, {"=", 0}, {"ab=", 2}, {`"=" =`, 4}, {`'=`, -1},
	}
	for _, c := range idx {
		if got := indexOutsideQuotes(c.in, '='); got != c.want {
			t.Errorf("indexOutsideQuotes(%q) = %d, want %d",
				c.in, got, c.want)
		}
	}
	br := []struct {
		in   string
		want int
	}{
		{"", 0}, {"[", 1}, {"]", -1}, {"[{", 2}, {`"[" }`, -1},
		{`'['`, 0},
	}
	for _, c := range br {
		if got := bracketDelta(c.in); got != c.want {
			t.Errorf("bracketDelta(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}
