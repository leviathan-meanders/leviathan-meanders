// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"strings"
	"testing"
)

var cleanPathCases = []struct {
	name, in string
	ok       bool
}{
	{"file", "internal/coord/paths.go", true},
	{"folder", "internal/coord/", true},
	{"single", "README.md", true},
	{"max", strings.Repeat("a", MaxPathLen), true},
	{"empty", "", false},
	{"long", strings.Repeat("a", MaxPathLen+1), false},
	{"absolute", "/etc/passwd", false},
	{"backslash", "a\\b", false},
	{"drive", "C:x", false},
	{"control", "a\tb", false},
	{"del", "a\x7fb", false},
	{"dot", "./a", false},
	{"dotdot", "a/../b", false},
	{"empty segment", "a//b", false},
	{"two trailing", "a//", false},
	{"only slash", "/", false},
	{"dot folder", "a/./", false},
	{"trailing dot", "a/b.", false},
	{"trailing dot folder", "a./b", false},
	{"trailing space", "a/b ", false},
	{"trailing space folder", "a /", false},
	{"inner dot ok", "a/.github/b.go", true},
	{"inner space ok", "a/b c.md", true},
	{"short name", "PROGRA~1/x", false},
	{"short name end", "a/ABCDEF~2.GO", false},
	{"tilde letter ok", "a/~x.md", true},
	{"tilde end ok", "a/x~", true},
	{"con", "con", false},
	{"CON ext", "a/CON.txt", false},
	{"nul folder", "Nul/", false},
	{"prn two ext", "a/prn.tar.gz", false},
	{"aux", "aux/b", false},
	{"com1", "a/com1", false},
	{"COM9 ext", "a/COM9.log", false},
	{"lpt1", "LPT1", false},
	{"lpt9", "a/lpt9.x", false},
	{"com0 ok", "a/com0", true},
	{"lpt ok", "a/lpt", true},
	{"comx ok", "a/comx", true},
	{"console ok", "a/console.go", true},
	{"lpt10 ok", "a/lpt10", true},
	{"abc1 ok", "a/abc1", true},
	{"con suffix ok", "a/icon.png", true},
}

func TestCleanPath(t *testing.T) {
	for _, c := range cleanPathCases {
		t.Run(c.name, func(t *testing.T) {
			got, err := CleanPath(c.in)
			if c.ok {
				if err != nil || got != c.in {
					t.Fatalf("CleanPath(%q) = %q, %v", c.in, got, err)
				}
				return
			}
			if err == nil || got != "" {
				t.Fatalf("CleanPath(%q) = %q, nil; want error",
					c.in, got)
			}
			if !strings.Contains(err.Error(), "fix:") {
				t.Fatalf("error %q names no fix", err)
			}
		})
	}
}

func TestOverlaps(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"a/b.go", "a/b.go", true},
		{"A/B.go", "a/b.go", true},
		{"a/", "a/b.go", true},
		{"a/b.go", "A/", true},
		{"a/", "a/", true},
		{"a/", "ab/c", false},
		{"a/b.go", "a/c.go", false},
		{"a", "a/b", false},
		{"a/b/", "a/", true},
	}
	for _, c := range cases {
		if got := Overlaps(c.a, c.b); got != c.want {
			t.Errorf("Overlaps(%q, %q) = %v, want %v",
				c.a, c.b, got, c.want)
		}
	}
}

func TestIsProtected(t *testing.T) {
	cases := []struct {
		p    string
		want bool
	}{
		{"CLAUDE.md", true},
		{"claude.md", true},
		{"scripts/hooks/pre-commit.sh", true},
		{"scripts/", true},
		{"internal/coord/paths.go", true},
		{"docs/lessons.md", false},
		{"scripts/tier2.sh", false},
	}
	for _, c := range cases {
		if got := IsProtected(c.p); got != c.want {
			t.Errorf("IsProtected(%q) = %v, want %v", c.p, got, c.want)
		}
	}
}

// TestShortNameDigitEdges checks the digit range ends: "~0" and "~9"
// are short names; "~/" and "~:" (just outside) are not (issue #20).
func TestShortNameDigitEdges(t *testing.T) {
	for _, s := range []string{"a~0", "a~9"} {
		if !hasShortName(s) {
			t.Errorf("%q must be a short name", s)
		}
	}
	for _, s := range []string{"a~/", "a~:"} {
		if hasShortName(s) {
			t.Errorf("%q must not be a short name", s)
		}
	}
}

// TestPathShapeOneByte accepts a one-byte path, which has no drive
// letter to check (issue #20 mutation boundary).
func TestPathShapeOneByte(t *testing.T) {
	if err := pathShape("a"); err != nil {
		t.Fatalf("pathShape(a) = %v", err)
	}
}
