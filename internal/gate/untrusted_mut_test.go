// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TC-206: an entry with a regular mode does not overwrite a link mode
// that Modes already lists, and a link entry mode always wins.
func TestUntrustedMutModesKeepLink(t *testing.T) {
	t.Parallel()
	idx := &Index{
		Modes: map[string]string{
			"a": "120000", "b": "160000", "c": "100644",
			"d": "100644",
		},
		Entries: []Entry{
			{Path: "a", NewMode: "100644"},
			{Path: "b", NewMode: "100755"},
			{Path: "c", NewMode: "120000"},
			{Path: "d", NewMode: "160000"},
			{Path: "e", NewMode: "100644"},
		},
	}
	got := untrustedModes(idx)
	want := map[string]string{
		"a": "120000", "b": "160000", "c": "120000",
		"d": "160000", "e": "100644",
	}
	for p, m := range want {
		if got[p] != m {
			t.Errorf("mode of %q = %q, want %q", p, got[p], m)
		}
	}
}

// TC-205: a risky .gitattributes line reports its 1-based line number.
func TestUntrustedMutAttrLineNumber(t *testing.T) {
	t.Parallel()
	e := Entry{
		Path:    ".gitattributes",
		Content: []byte("*.txt text\n*.bin filter=lfs\n"),
	}
	var r Report
	checkUntrustedAttrs(e, &r)
	if len(r.Findings) != 1 {
		t.Fatalf("findings = %v, want one", r.Findings)
	}
	if r.Findings[0].Line != 2 {
		t.Errorf("line = %d, want 2", r.Findings[0].Line)
	}
}

// TC-203: an agent folder name counts only as a folder, not as the
// last segment of the path.
func TestUntrustedMutConfigDirLast(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		".claude":            false,
		".vscode":            false,
		"docs/.claude":       false,
		".claude/settings":   true,
		"a/.vscode/x.json":   true,
		"docs/.vscode/a/b.c": true,
	}
	for p, want := range cases {
		if got := isUntrustedConfig(p); got != want {
			t.Errorf("isUntrustedConfig(%q) = %v, want %v",
				p, got, want)
		}
	}
}

// TC-206: a space (0x20) is not a control character; 0x1f is.
func TestUntrustedMutSegmentSpace(t *testing.T) {
	t.Parallel()
	if why := badSegment("a b"); why != "" {
		t.Errorf("badSegment(%q) = %q, want \"\"", "a b", why)
	}
	want := "the path has a control character"
	if why := badSegment("a\x1fb"); why != want {
		t.Errorf("badSegment(0x1f) = %q, want %q", why, want)
	}
}

// TC-206: "~" plus a digit is a short name, at every digit boundary
// and at the start or end of the segment.
func TestUntrustedMutShortName(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"~0":    true,
		"~5":    true,
		"~9":    true,
		"GIT~1": true,
		"a~":    false,
		"~":     false,
		"~a":    false,
		"a~/":   false,
		"x~:":   false,
		"":      false,
	}
	for s, want := range cases {
		if got := hasShortName(s); got != want {
			t.Errorf("hasShortName(%q) = %v, want %v", s, got, want)
		}
	}
}
