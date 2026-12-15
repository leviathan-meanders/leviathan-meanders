// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// Pins the bounded loops in slug.go at their edges (L-036).
func TestSlugLoopFindSlugAtEdges(t *testing.T) {
	slug := []byte("acme/widget")
	cases := []struct {
		in   string
		from int
		want int
	}{
		{"xacme/widget acme/widget", 0, 13},
		{"acme/widgetx acme/widget", 0, 13},
		{"acme/widget", 1, -1},
		{"acme/widget", 11, -1},
		{"acme/widget", 12, -1},
		{"acme/widget", -1, -1},
		{"", 0, -1},
		{" acme/widget", 0, 1},
	}
	for _, c := range cases {
		got := findSlugAt([]byte(c.in), slug, c.from)
		if got != c.want {
			t.Errorf("findSlugAt(%q, %d) = %d, want %d",
				c.in, c.from, got, c.want)
		}
	}
	// An empty slug needs exactly len(lower)+2 passes; it must
	// still end with -1, not the fail-closed cap value.
	if got := findSlugAt([]byte("ab"), nil, 0); got != -1 {
		t.Errorf("empty slug = %d, want -1", got)
	}
}

func TestSlugLoopFindSlugAtLongInput(t *testing.T) {
	in := []byte(strings.Repeat("aacme/widget", 500) + " acme/widget")
	want := len(in) - len("acme/widget")
	if got := findSlugAt(in, []byte("acme/widget"), 0); got != want {
		t.Errorf("findSlugAt long = %d, want %d", got, want)
	}
}

func TestSlugLoopLineHasBadSlug(t *testing.T) {
	slugs := []string{"acme/widget"}
	cases := []struct {
		in   string
		want bool
	}{
		{"https://x/acme/widget https://y/acme/widget", false},
		{"https://x/acme/widget acme/widget", true},
		{"https://x/acme/widgetacme/widget", false},
		{"see (http://x/acme/widget)", true},
		{"[a](https://x/acme/widget) b", false},
		{"", false},
	}
	for _, c := range cases {
		if got := lineHasBadSlug([]byte(c.in), slugs); got != c.want {
			t.Errorf("lineHasBadSlug(%q) = %v, want %v",
				c.in, got, c.want)
		}
	}
	many := strings.Repeat("https://x/acme/widget ", 300)
	if lineHasBadSlug([]byte(many), slugs) {
		t.Error("many URL hits reported bad")
	}
}

func TestSlugLoopInHTTPSURL(t *testing.T) {
	cases := []struct {
		in   string
		at   int
		want bool
	}{
		{"a https://x/s", 12, true},
		{"https://a (b https://x/s", 23, true},
		{"https://x/a b/s", 13, false},
		{"https://", 8, true},
		{"x", 0, false},
		{"`https://x/s", 11, true},
	}
	for _, c := range cases {
		if got := inHTTPSURL([]byte(c.in), c.at); got != c.want {
			t.Errorf("inHTTPSURL(%q, %d) = %v, want %v",
				c.in, c.at, got, c.want)
		}
	}
}

func TestSlugLoopValidSlugPartEnds(t *testing.T) {
	cases := map[string]bool{
		"a": true, "a.b": true, "ab!": false, "!ab": false,
		"a b": false, "z9_-": true,
	}
	for in, want := range cases {
		if got := validSlugPart(in); got != want {
			t.Errorf("validSlugPart(%q) = %v, want %v", in, got, want)
		}
	}
}
