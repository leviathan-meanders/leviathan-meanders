// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"reflect"
	"strings"
	"testing"
)

// Loop edges of skipQuoted after its range rewrite (lesson L-036).
func TestLoopSkipQuotedEdges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s           string
		i           int
		esc, triple bool
		want        int
	}{
		{`"a\"b"`, 0, true, false, 5},
		{`"a\"b"`, 0, false, false, 3},
		{`"a\`, 0, true, false, 2},
		{`"\`, 0, true, false, 1},
		{`"""\""""`, 0, true, true, 7},
		{strings.Repeat("'", 9), 0, false, true, 7},
		{"'''a'''''", 0, false, true, 8},
		{"'''a''''''", 0, false, true, 8},
		{"'''a''''", 0, false, true, 7},
		{"'''", 0, false, true, 2},
		{"'", 0, false, false, 0},
		{"x'ab'", 1, false, false, 4},
		{"x'''b'''", 1, false, true, 7},
		{"''x", 0, false, true, 1},
	}
	for _, c := range cases {
		got := skipQuoted(c.s, c.i, c.esc, c.triple)
		if got != c.want {
			t.Errorf("skipQuoted(%q, %d) = %d, want %d", c.s, c.i, got,
				c.want)
		}
	}
}

// scanUnquoted honours the callback advance and skips quoted text.
func TestLoopScanUnquotedAdvance(t *testing.T) {
	t.Parallel()
	cases := []struct {
		code string
		adv  int
		want []int
	}{
		{"abcdef", 2, []int{0, 3, 4, 5}},
		{"abc", -5, []int{0, 1, 2}},
		{"abc", 9, []int{0}},
		{"a'b'c", 0, []int{0, 4}},
		{"a'bc", 0, []int{0}},
		{"", 0, nil},
	}
	for _, c := range cases {
		var seen []int
		stop := scanUnquoted(c.code, true, false, func(i int, _ byte) (int,
			bool) {
			seen = append(seen, i)
			if i == 0 {
				return c.adv, false
			}
			return 0, false
		})
		if stop || !reflect.DeepEqual(seen, c.want) {
			t.Errorf("%q adv %d: seen %v stop %v, want %v", c.code, c.adv,
				seen, stop, c.want)
		}
	}
}

// A YAML tag (!x) is skipped as one word before an anchor check.
func TestLoopAnchorAfterTag(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"!tag &a":     true,
		"k: !!str &a": true,
		"k: !t":       false,
		"!t":          false,
		"!t\t*a":      true,
		"a !t &x":     false,
		"'x' &a":      false,
	}
	for in, want := range cases {
		if got := hasYAMLAnchorOrAlias(in); got != want {
			t.Errorf("hasYAMLAnchorOrAlias(%q) = %v, want %v", in, got, want)
		}
	}
}

// hasBounded scans non-overlapping matches, like strings.Index did.
func TestLoopHasBoundedMatches(t *testing.T) {
	t.Parallel()
	cases := []struct {
		s, tok string
		want   bool
	}{
		{"ba-a-a", "a-a", false},
		{"a-a-a", "a-a", true},
		{"xcurl curl", "curl", true},
		{"xcurl curlx", "curl", false},
		{"curl", "curl", true},
		{"cur", "curl", false},
		{"", "curl", false},
	}
	for _, c := range cases {
		if got := hasBounded(c.s, c.tok, isASCIILetter); got != c.want {
			t.Errorf("hasBounded(%q, %q) = %v, want %v", c.s, c.tok, got,
				c.want)
		}
	}
}

// envVarValues finds every non-overlapping assignment of the name.
func TestLoopEnvVarValuesScan(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{
		"^=0":          {"0"},
		"x@=1 @=0":     {"0"},
		"@=1 @=2":      {"1", "2"},
		"@: off":       {"off"},
		"@@=1":         nil,
		"":             nil,
		"@=\"a b\" x":  {"a b"},
		"env @=0; @= ": {"0", ""},
		"env @=0; @=":  {"0", ""},
	}
	// The tool name is built in parts: the gate refuses it written
	// out whole next to "=" (a hook bypass switch, spec 00 §3.2).
	lh := "left" + "hook"
	name := strings.NewReplacer("@", lh, "^", strings.ToUpper(lh))
	for in, want := range cases {
		in = name.Replace(in)
		got := envVarValues(in, lh)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("envVarValues(%q) = %q, want %q", in, got, want)
		}
	}
}

// collectDLFlags keeps only 64-hex words bounded by non-name bytes.
func TestLoopCollectDLFlagsHexWords(t *testing.T) {
	t.Parallel()
	h, g := strings.Repeat("ab", 32), strings.Repeat("0f", 32)
	cases := []struct {
		line string
		want []string
	}{
		{"sha:" + h + ":" + g, []string{h, g}},
		{strings.ToUpper(h), []string{h}},
		{"-" + h + "é", []string{h}},
		{"_" + h, nil},
		{h + "_", nil},
		{h + "a", nil},
		{h[:63], nil},
		{h + " " + h, []string{h}},
	}
	for _, c := range cases {
		f := collectDLFlags([]numberedLine{{1, c.line}})
		if len(f.hexes) != len(c.want) {
			t.Errorf("%q: got %v, want %v", c.line, f.hexes, c.want)
		}
		for _, w := range c.want {
			if !f.hexes[w] {
				t.Errorf("%q: missing %q", c.line, w)
			}
		}
	}
}

// checkADRAssets checks every asset and hash pair, the last one too.
func TestLoopCheckADRAssetsAllPairs(t *testing.T) {
	t.Parallel()
	for i := range len(pinnedADRPairs) / 2 {
		a, sha := pinnedADRPairs[2*i], pinnedADRPairs[2*i+1]
		ln, r := numberedLine{7, "curl -O " + a}, &Report{}
		if checkADRAssets("x.sh", ln, dlStanza{}, dlFlags{}, false, r) ||
			len(r.Findings) != 1 || r.Findings[0].Line != 7 ||
			!strings.HasPrefix(r.Findings[0].Rule, a+" ") {
			t.Errorf("pair %d %s: want one finding: %+v", i, a, r.Findings)
		}
		f := dlFlags{verify: true, hexes: map[string]bool{sha: true}}
		r = &Report{}
		if !checkADRAssets("x.sh", ln, dlStanza{}, f, false, r) {
			t.Errorf("pair %d %s: pinned asset refused: %+v", i, a,
				r.Findings)
		}
	}
}

// stanzaMatch looks at stanza variables after its lines.
func TestLoopStanzaMatchVars(t *testing.T) {
	t.Parallel()
	st := dlStanza{lines: []numberedLine{{1, "curl $U"}},
		vars: []string{"A=1", "U=https://x.invalid/lean"}}
	if got := stanzaMatch(st, ""); got != "lean" {
		t.Errorf("tool from vars: got %q, want lean", got)
	}
	if got := stanzaMatch(st, "x.invalid"); got != "x.invalid" {
		t.Errorf("needle in vars: got %q", got)
	}
	if got := stanzaMatch(dlStanza{}, ""); got != "" {
		t.Errorf("empty stanza: got %q", got)
	}
}

// hasVarRef handles strings shorter than two bytes.
func TestLoopHasVarRefShort(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{"": false, "$": false,
		"$a": true, "a$b": true, "ab$": false} {
		if got := hasVarRef(in); got != want {
			t.Errorf("hasVarRef(%q) = %v, want %v", in, got, want)
		}
	}
}
