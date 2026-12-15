// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// E-101: a change of exactly 20,000 plain paths is still checked path by
// path; one more is not. A path of exactly 1,024 bytes is trusted.
func TestRequiredSkillsExactLimits(t *testing.T) {
	t.Parallel()
	many := make([]string, maxNeedPaths)
	for i := range many {
		many[i] = "docs/a.md"
	}
	if got := requiredSkills(many); len(got) != 13 {
		t.Fatalf("%d plain docs paths need 13 skills: %d",
			maxNeedPaths, len(got))
	}
	long := strings.Repeat("a", maxNeedPath)
	if why := pathDoubt(long); why != "" {
		t.Fatalf("a %d-byte path is trusted: %s", maxNeedPath, why)
	}
	// A path in no review domain wakes the security and defect
	// reviewers (REQ-00-133).
	got := requiredSkills([]string{long})
	if len(got) != 14 || got[misraReview] != "" ||
		got["security-review"] == "" ||
		got["defect-hunting-review"] == "" {
		t.Fatalf("a %d-byte unknown path needs 14 skills: %d",
			maxNeedPath, len(got))
	}
}

// pathDoubt at the edge of each byte class.
func TestPathDoubtByteEdges(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"docs/a\x80.md": "non-ASCII",
		"docs/a\x7f.md": "control byte",
		"docs/a\x1f.md": "control byte",
		"docs/a~.md":    "Windows reads another way",
		"docs/a b.md":   "",
		"docs/a\x7e":    "Windows reads another way",
		"docs/a\x7d.md": "",
		".github/a.yml": "",
	}
	for p, want := range cases {
		got := pathDoubt(p)
		if (want == "") != (got == "") || !strings.Contains(got, want) {
			t.Errorf("%q: got %q, want %q", p, got, want)
		}
	}
}

// showPath keeps a path of 80 bytes whole and cuts one of 81.
func TestShowPathEdge(t *testing.T) {
	t.Parallel()
	if got := showPath(strings.Repeat("a", 80)); strings.Contains(got,
		"...") {
		t.Fatalf("an 80-byte path is shown whole: %q", got)
	}
	if got := showPath(strings.Repeat("a", 81)); !strings.HasSuffix(got,
		"...") {
		t.Fatalf("an 81-byte path is cut: %q", got)
	}
}

// TC-172: the history list counts at exactly 1,000 lines and at exactly
// 1 MiB, and counts for nothing one line or one byte above. Every line
// that is not blank counts toward the cap, valid or not.
func TestPinHistoryCaps(t *testing.T) {
	dir := t.TempDir()
	useVault(t, dir)
	hist := "policy/" + pinHistoryFile
	line := strings.Repeat("a", 64) + "  x/SKILL.md  upto=" +
		strings.Repeat("b", 64) + "\n"
	writeAt(t, dir, hist, strings.Repeat(line, maxPinHistory))
	if got := loadPinHistory(dir); len(got) != maxPinHistory {
		t.Fatalf("%d lines must all count: %d", maxPinHistory, len(got))
	}
	writeAt(t, dir, hist, strings.Repeat(line, maxPinHistory+1))
	if got := loadPinHistory(dir); got != nil {
		t.Fatalf("%d lines must count for nothing", maxPinHistory+1)
	}
	writeAt(t, dir, hist, line+strings.Repeat("junk\n", maxPinHistory))
	if got := loadPinHistory(dir); got != nil {
		t.Fatal("invalid lines count toward the cap too")
	}
	pad := maxPinHistoryBytes - len(line)
	writeAt(t, dir, hist, line+strings.Repeat(" ", pad))
	if got := loadPinHistory(dir); len(got) != 1 {
		t.Fatalf("a list of exactly 1 MiB is read: %d", len(got))
	}
	writeAt(t, dir, hist, line+strings.Repeat(" ", pad+1))
	if got := loadPinHistory(dir); got != nil {
		t.Fatal("a list over 1 MiB must count for nothing")
	}
}

// E-106: a history line whose upto commit is not in the repository
// counts for nothing and blocks no push; any other Git error is named.
func TestRetiredPinsMissingUptoAndGitError(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	vault := t.TempDir()
	useVault(t, vault)
	h := strings.Repeat("a", 64)
	gone := strings.Repeat("e", len(head))
	writeAt(t, vault, "policy/"+pinHistoryFile,
		h+"  x/SKILL.md  upto="+gone+"\n")
	got, err := retiredPinsFor(dir, head)
	if err != nil || len(got) != 0 {
		t.Fatalf("a missing upto commit counts for nothing: %v %v",
			got, err)
	}
	writeAt(t, vault, "policy/"+pinHistoryFile,
		h+"  x/SKILL.md  upto="+head+"\n")
	if got, err := retiredPinsFor(dir, head); err != nil ||
		!got["x/SKILL.md"][h] {
		t.Fatalf("the upto commit itself counts: %v %v", got, err)
	}
	if _, err := retiredPinsFor(dir, "no-such-commit"); err == nil ||
		!strings.Contains(err.Error(), "skill history") {
		t.Fatalf("a Git error must name the skill history: %v", err)
	}
}

// E-105: a staged submodule change is listed at commit time too, even
// when the local Git settings hide submodule changes. Any error other
// than a moved index is a real failure, not a reason to skip.
func TestLoadIndexSubmoduleHidden(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	runGit(t, dir, "config", "diff.ignoreSubmodules", "all")
	idx, err := LoadIndex(dir)
	if err != nil {
		if errors.Is(err, errIndexMoved) {
			t.Fatal("the two staged reads must agree")
		}
		t.Fatalf("loading the index must not fail: %v", err)
	}
	if !slices.Contains(idx.Changed, "sub") {
		t.Fatalf("the submodule change must be listed: %v", idx.Changed)
	}
}
