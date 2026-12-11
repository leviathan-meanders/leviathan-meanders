// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// E-103: a shallow file can cut a commit's parents, so the change is
// not known, and a push with a grafts or shallow file is refused.
func TestShallowAndPushWithGrafts(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, ".git/shallow", sha+"\n")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Changed != nil {
		t.Fatalf("a shallow file must make the change unknown: %v",
			idx.Changed)
	}
	zero := strings.Repeat("0", len(sha))
	err = verifyPushLine(dir, "refs/heads/main "+sha+
		" refs/heads/main "+zero, nil)
	if err == nil || !strings.Contains(err.Error(), "grafts or shallow") {
		t.Fatalf("a push with a shallow file must be refused: %v", err)
	}
}

// A changed path that was a link before the change still needs the
// MISRA review, even when it is a plain file now.
func TestLinkTurnedIntoFileNeedsMisra(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	runGit(t, dir, "add", "-A")
	blob := strings.TrimSpace(gitOut(t, dir, "hash-object", "-w",
		"docs/a.md"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"120000,"+blob+",docs/l")
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"user.email=t@example.com", "-c", "user.name=t", "commit", "-q",
		"-m", "link")
	writeAt(t, dir, "docs/l", "plain\n")
	runGit(t, dir, "add", "docs/l")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(requiredFor(idx)[misraReview], "is a link") {
		t.Fatal("the staged change must need the MISRA review")
	}
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"user.email=t@example.com", "-c", "user.name=t", "commit", "-q",
		"-m", "file")
	pushed, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(requiredFor(pushed)[misraReview], "is a link") {
		t.Fatal("the pushed commit must need the MISRA review")
	}
}
