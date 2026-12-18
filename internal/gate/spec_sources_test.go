// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// srcSpec returns goodSpec with its source row replaced by rows.
func srcSpec(rows ...string) string {
	return strings.Replace(goodSpec, goodSrc, strings.Join(rows, "\n"),
		1)
}

const srcWords = " | REQ-00-001 | The hook contract says when the gate " +
	"runs and how it stops |"

var srcPaths = map[string]bool{"CLAUDE.md": true}

// TC-271, REQ-00-166: a requirement with no source blocks, and one
// good row of each kind backs it.
func TestSpecSourcesNeedsSource(t *testing.T) {
	t.Parallel()
	got := SpecSources([]byte(srcSpec("")), srcPaths)
	if len(got) != 1 || !strings.Contains(got[0].text,
		"REQ-00-001 has no valid source row") {
		t.Fatalf("an unbacked requirement must block: %+v", got)
	}
	for _, row := range []string{
		"| SRC-00-001 | patent | US10599740B1" + srcWords,
		"| SRC-00-001 | paper | arXiv:2104.08663v2" + srcWords,
		"| SRC-00-001 | paper | doi:10.1137/0117039" + srcWords,
		"| SRC-00-001 | doc | https://git-scm.com/docs/githooks" +
			srcWords,
		"| SRC-00-001 | decision | CLAUDE.md" + srcWords,
	} {
		if got := SpecSources([]byte(srcSpec(row)), srcPaths); len(got) != 0 {
			t.Errorf("%s: a good source must pass: %+v", row, got)
		}
	}
	if got := SpecSources([]byte(goodSpec), srcPaths); len(got) != 0 {
		t.Fatalf("goodSpec must pass: %+v", got)
	}
}

// TC-272, REQ-00-166, E-181: each faulty source row is refused, and a
// requirement it alone backed is then unbacked.
func TestSpecSourcesRowFaults(t *testing.T) {
	t.Parallel()
	cases := []struct{ row, want string }{
		{"| SRC-00-001 | blog | https://x.example/a" + srcWords,
			"is not patent, paper, doc, or decision"},
		{"| SRC-00-001 | patent | 10599740" + srcWords,
			"not a valid patent identifier"},
		{"| SRC-00-001 | paper | arXiv:21.1" + srcWords,
			"not a valid paper identifier"},
		{"| SRC-00-001 | doc | http://x.example/a" + srcWords,
			"not a valid doc identifier"},
		{"| SRC-00-001 | decision | docs/notes.md" + srcWords,
			"not a valid decision identifier"},
		{"| SRC-00-001 | decision | docs/adr/0099-gone.md" + srcWords,
			"is not tracked"},
		{"| SRC-00-001 | doc | https://git-scm.com/docs/githooks | " +
			"REQ-00-" + "999 | The hook contract says when the gate runs |",
			"no trace row"},
		{"| SRC-00-001 | doc | https://git-scm.com/docs/githooks | " +
			"REQ-00-001 | Says when the gate runs here |", "in 6 words"},
		{"| SRC-00-001 | doc | https://git-scm.com/docs/githooks | " +
			"REQ-00-001 | The hook contract says when gate runs |",
			"in 7 words"},
		{"| SRC-00-001 | doc | https://git-scm.com/docs/githooks |",
			"must have 5 cells"},
	}
	for _, c := range cases {
		got := SpecSources([]byte(srcSpec(c.row)), srcPaths)
		var hit, unbacked bool
		for _, f := range got {
			hit = hit || strings.Contains(f.text, c.want)
			unbacked = unbacked || strings.Contains(f.text,
				"REQ-00-001 has no valid source row")
		}
		if !hit || !unbacked {
			t.Errorf("%s: want %q and an unbacked REQ: %+v",
				c.row, c.want, got)
		}
	}
	eightWords := "| SRC-00-001 | doc | " +
		"https://git-scm.com/docs/githooks | REQ-00-001 | " +
		"The hook contract says when the gate runs |"
	if got := SpecSources([]byte(srcSpec(eightWords)),
		srcPaths); len(got) != 0 {
		t.Errorf("eight words must pass: %+v", got)
	}
	valid := "| SRC-00-001 | decision | CLAUDE.md" + srcWords
	for _, tc := range []struct{ row, want string }{
		{valid, "second row"},
		{"| SRC-00-002 | patent | US10599740B1 | none | " +
			"The hook contract says when the gate runs |",
			"names no requirement"},
	} {
		got := SpecSources([]byte(srcSpec(valid, tc.row)), srcPaths)
		if len(got) != 1 || !strings.Contains(got[0].text, tc.want) {
			t.Fatalf("%s: want %q, got %+v", tc.row, tc.want, got)
		}
	}
}
