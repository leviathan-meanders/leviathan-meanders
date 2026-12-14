// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// candidate is a temp repository root holding one bare SHA-256
// candidate under .cache/untrusted, plus the base and head commits.
type candidate struct {
	root, bare, base, head string
}

// newCandidate builds a work repository with two commits, then
// fetches them into a bare repository under root/.cache/untrusted.
func newCandidate(t *testing.T) candidate {
	t.Helper()
	work := t.TempDir()
	g := func(args ...string) string {
		pre := []string{"-c", "user.name=Test", "-c",
			"user.email=test@example.invalid", "-c",
			"commit.gpgsign=false"}
		return strings.TrimSpace(runBareGit(t, work,
			append(pre, args...)...))
	}
	g("init", "-q", "--object-format=sha256", ".")
	writeAt(t, work, "keep.txt", "same\n")
	writeAt(t, work, "gone.txt", "old\n")
	writeAt(t, work, "edit.go", "package a\n")
	g("add", "-A")
	g("commit", "-q", "-m", "base")
	base := g("rev-parse", "HEAD")
	writeAt(t, work, "edit.go", "package b\n")
	writeAt(t, work, "docs/new.md", "# New\n")
	if err := os.Remove(filepath.Join(work, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	g("add", "-A")
	g("commit", "-q", "-m", "head")
	head := g("rev-parse", "HEAD")
	root := t.TempDir()
	bare := filepath.Join(root, ".cache", "untrusted", "c1.git")
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	runBareGit(t, "", "init", "-q", "--bare",
		"--object-format=sha256", bare)
	runBareGit(t, "", "--git-dir="+bare, "fetch", "-q", work,
		"+refs/heads/*:refs/heads/*")
	return candidate{root: root, bare: bare, base: base, head: head}
}

// resetObjectGitDir clears the package switch when the test ends.
func resetObjectGitDir(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { objectGitDir, trustedPushURL = "", "" })
}

// TC-207, REQ-00-127: a bare SHA-256 repository inside
// .cache/untrusted is accepted, and Git calls then use --git-dir.
func TestObjectGitDirAcceptsBare(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	if err := SetObjectGitDir(c.root, c.bare); err != nil {
		t.Fatalf("a good bare repository was refused: %v", err)
	}
	args := gitArgs(c.root, []string{"ls-tree"})
	if slices.Contains(args, "-C") ||
		!slices.Contains(args, "--git-dir="+objectGitDir) {
		t.Fatalf("gitArgs did not switch to --git-dir: %v", args)
	}
}

// TC-207, REQ-00-127: every bad candidate folder is refused and the
// switch stays off.
func TestObjectGitDirRefusesBadPaths(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	untrusted := filepath.Join(c.root, ".cache", "untrusted")
	work := filepath.Join(untrusted, "work")
	runBareGit(t, "", "init", "-q", "--object-format=sha256", work)
	outside := filepath.Join(c.root, "outside.git")
	runBareGit(t, "", "init", "-q", "--bare",
		"--object-format=sha256", outside)
	dotdot := untrusted + string(filepath.Separator) + "c1.git" +
		string(filepath.Separator) + ".." +
		string(filepath.Separator) + "c1.git"
	cases := map[string]string{
		"relative":  filepath.Join(".cache", "untrusted", "c1.git"),
		"non-bare":  work,
		"work .git": filepath.Join(work, ".git"),
		"outside":   outside,
		"dotdot":    dotdot,
		"base":      untrusted,
		"missing":   filepath.Join(untrusted, "none.git"),
	}
	for name, dir := range cases {
		if err := SetObjectGitDir(c.root, dir); err == nil {
			t.Errorf("%s: %s was accepted", name, dir)
		}
		if objectGitDir != "" {
			t.Fatalf("%s: the switch was set on a refusal", name)
		}
	}
}

// TC-207, REQ-00-127: a link inside .cache/untrusted that points at a
// bare repository elsewhere is refused. Windows uses a junction, which
// needs no special privilege; every other system uses a symlink.
func TestObjectGitDirRefusesLinkEscape(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	outside := filepath.Join(t.TempDir(), "elsewhere.git")
	runBareGit(t, "", "init", "-q", "--bare",
		"--object-format=sha256", outside)
	link := filepath.Join(c.root, ".cache", "untrusted", "link.git")
	// makeDirLink (freeze_main_test.go) fails, never skips, when the
	// link cannot be made.
	makeDirLink(t, link, outside)
	if err := SetObjectGitDir(c.root, link); err == nil {
		t.Fatal("a link escaping .cache/untrusted was accepted")
	}
	if objectGitDir != "" {
		t.Fatal("the switch was set on a refusal")
	}
}

// TC-207, REQ-00-127: a borrowed object store (alternates) is refused.
func TestObjectGitDirRefusesAlternates(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	writeAt(t, c.bare, "objects/info/alternates", "/elsewhere\n")
	if err := SetObjectGitDir(c.root, c.bare); err == nil {
		t.Fatal("a repository with alternates was accepted")
	}
}

// TC-207, REQ-00-127: LoadTreePair reads every head blob with its
// content from the bare repository, and Changed is the base..head
// diff.
func TestLoadTreePairReadsWholeTree(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	if err := SetObjectGitDir(c.root, c.bare); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadTreePair(c.root, c.base, c.head)
	if err != nil {
		t.Fatalf("LoadTreePair: %v", err)
	}
	want := map[string]string{
		"keep.txt":    "same\n",
		"edit.go":     "package b\n",
		"docs/new.md": "# New\n",
	}
	if len(idx.Entries) != len(want) {
		t.Fatalf("entries: got %d want %d", len(idx.Entries), len(want))
	}
	for _, e := range idx.Entries {
		if string(e.Content) != want[e.Path] {
			t.Errorf("%s: got %q want %q", e.Path, e.Content,
				want[e.Path])
		}
		if e.Size != int64(len(want[e.Path])) {
			t.Errorf("%s: size %d", e.Path, e.Size)
		}
	}
	got := slices.Sorted(slices.Values(idx.Changed))
	wantChanged := []string{"docs/new.md", "edit.go", "gone.txt"}
	if !slices.Equal(got, wantChanged) {
		t.Fatalf("Changed: got %v want %v", got, wantChanged)
	}
}

// TC-207, REQ-00-127: a rev that is not a commit (a tree, or a name
// that does not exist) is refused for base or head.
func TestLoadTreePairRefusesNonCommit(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	if err := SetObjectGitDir(c.root, c.bare); err != nil {
		t.Fatal(err)
	}
	tree := strings.TrimSpace(runBareGit(t, "", "--git-dir="+c.bare,
		"rev-parse", c.head+"^{tree}"))
	pairs := [][2]string{
		{tree, c.head}, {c.base, tree},
		{"no-such-rev", c.head}, {c.base, "no-such-rev"},
	}
	for _, p := range pairs {
		if _, err := LoadTreePair(c.root, p[0], p[1]); err == nil {
			t.Errorf("base %q head %q was accepted", p[0], p[1])
		}
	}
}
