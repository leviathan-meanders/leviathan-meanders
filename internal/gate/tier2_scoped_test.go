// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// assertRunsFullTier2 checks that tier2.sh ran Go tests and did not skip.
func assertRunsFullTier2(t *testing.T, dir, envLog string,
	args []string, label string, extra ...string) string {
	t.Helper()
	out, code := runTier2WithArgs(t, dir, envLog, args, extra...)
	if code != 0 || strings.Contains(out, "skipping Go tests") {
		t.Fatalf("%s: exit %d\n%s", label, code, out)
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatalf("%s must run go test: %v", label, err)
	}
	return out
}

// assertFullReason checks tier2.sh ran Go tests with decline reason want.
func assertFullReason(t *testing.T, dir, envLog string,
	args []string, label, want string, extra ...string) {
	t.Helper()
	out := assertRunsFullTier2(t, dir, envLog, args, label, extra...)
	if !strings.Contains(out, want) {
		t.Fatalf("%s missing %q:\n%s", label, want, out)
	}
}

// TestTier2ScopedBadArgsExit64 verifies bad flags and empty --ref exit 64.
func TestTier2ScopedBadArgsExit64(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	bad := [][]string{{"--bad"}, {"--ref"}, {"--ref", ""}, {"extra"}}
	for _, args := range bad {
		out, code := runTier2WithArgs(t, dir, envLog, args)
		if code != 64 || !strings.Contains(out, "usage:") {
			t.Fatalf("%v: exit %d, want 64\n%s", args, code, out)
		}
	}
}

// TestTier2ScopedDocsOnlySkips verifies pure doc diffs skip Go tests and
// write no stamp.
func TestTier2ScopedDocsOnlySkips(t *testing.T) {
	t.Parallel()
	docs := []string{
		"docs/sub/foo.md", "docs/sub/FOO.MD", "CHANGELOG.md",
		"docs/ideas/note.txt", "docs/guides/intro.rst",
		"docs/guides/ref.adoc",
	}
	for _, rel := range docs {
		dir, envLog := newTier2Repo(t)
		parent := gitTreeHash(t, dir)
		writeAt(t, dir, rel, "= Doc =\n")
		runGit(t, dir, "add", rel)
		out, code := runTier2WithArgs(t, dir, envLog, nil,
			"STAMP_OUT=98.0", "STAMP_TREE="+parent)
		want := "Tier 2 scoped: docs-only diff; skipping Go tests."
		if code != 0 || !strings.Contains(out, want) {
			t.Fatalf("%s: exit %d\n%s", rel, code, out)
		}
		if _, err := os.Stat(envLog); err == nil {
			t.Fatalf("%s: docs-only diff must not run go test", rel)
		}
		assertNoStampWrite(t, dir)
	}
}

// TestTier2ScopedFullIgnoresDocsAndStamp verifies --full skips neither for
// a cached stamp nor for a docs-only diff, runs go vet, and writes a stamp.
func TestTier2ScopedFullIgnoresDocsAndStamp(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "docs/foo.md", "# Doc\n")
	runGit(t, dir, "add", "docs/foo.md")
	tree := gitTreeHash(t, dir)
	out, code := runTier2WithArgs(t, dir, envLog, []string{"--full"},
		"STAMP_OUT=97.5")
	if code != 0 || strings.Contains(out, "signed stamp") ||
		strings.Contains(out, "skipping Go tests") ||
		!strings.Contains(out, "Tier 2 passed with 98.0% coverage") {
		t.Fatalf("--full: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
		t.Fatalf("--full must run go vet: %v", seen)
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "stamp.log"))
	if err != nil || !strings.Contains(string(raw),
		"tier2-stamp write "+tree+" ") {
		t.Fatalf("--full must write stamp for %s: %q %v", tree, raw, err)
	}
}

// TestTier2ScopedRefHeadAndLock verifies --ref HEAD tests HEAD^{tree} even
// with staged edits, skips docs-only commits, and survives parent lockfiles.
func TestTier2ScopedRefHeadAndLock(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	headTree := gitTreeHash(t, dir)
	writeAt(t, dir, "main.go", "package main\n\nfunc staged() {}\n")
	runGit(t, dir, "add", "main.go")
	lockPath := filepath.Join(dir, ".git", "index.lock")
	if err := os.WriteFile(lockPath, []byte("busy"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, code := runTier2WithArgs(t, dir, envLog, []string{"--ref", "HEAD"})
	if code != 0 || !strings.Contains(out, "Tier 2 tree: "+headTree) {
		t.Fatalf("--ref HEAD: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, envLog); seen["RUN_TREE"] != headTree {
		t.Fatalf("--ref HEAD: RUN_TREE=%q, want %q",
			seen["RUN_TREE"], headTree)
	}
	if _, err := os.Stat(lockPath); err != nil {
		t.Fatalf("parent index.lock must stay untouched: %v", err)
	}

	dir2, log2 := newTier2Repo(t)
	parent2 := gitTreeHash(t, dir2)
	writeAt(t, dir2, "docs/a.md", "# A\n")
	runGit(t, dir2, "add", "docs/a.md")
	runGit(t, dir2, "commit", "-q", "-m", "docs")
	out, code = runTier2WithArgs(t, dir2, log2, []string{"--ref", "HEAD"},
		"STAMP_OUT=98.0", "STAMP_TREE="+parent2)
	want := "Tier 2 scoped: docs-only diff; skipping Go tests."
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("--ref docs commit: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(log2); err == nil {
		t.Fatal("--ref docs commit must not run go test")
	}
	assertNoStampWrite(t, dir2)
}

// TestTier2ScopedGotestRoot verifies lm-gate gotest receives the frozen
// exported tree root inside $WORK/src instead of the dirty checkout root.
func TestTier2ScopedGotestRoot(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	assertRunsFullTier2(t, dir, envLog, nil, "gotest root")
	seen := readTier2Env(t, envLog)
	runDir := seen["RUN_DIR"]
	got := seen["GOTEST_ARGS"]
	_, after, ok := strings.Cut(got, "--root ")
	rootArg, _, _ := strings.Cut(after, " ")
	wantSuffix := "/.cache/" + filepath.Base(filepath.Dir(runDir)) + "/src"
	if !ok || !strings.HasSuffix(rootArg, wantSuffix) {
		t.Fatalf("gotest must use frozen root (*%s): %q", wantSuffix, got)
	}
	if rootArg == filepath.ToSlash(dir) {
		t.Fatalf("gotest must not use checkout root %q: %q", dir, got)
	}
}

// TestTier2ScopedTestReadDocsNeverSkip verifies specs, rulebooks, and docs
// read or asserted by Go tests always run full Tier 2.
func TestTier2ScopedTestReadDocsNeverSkip(t *testing.T) {
	t.Parallel()
	files := []string{
		"specs/00-gates.md", "AGENTS.md", "CLAUDE.md", "GEMINI.md",
		"README.md", "ROADMAP.md", "docs/lessons.md", "docs/user-manual.md",
		"docs/adr/0005-lefthook-replaces-githooks.md",
		"docs/adr/0018-move-fast-release-hard.md",
		"docs/agent-watchdog.md", "docs/review-protocol.md",
		"docs/spec-rewrite-plan.md", "docs/skills-merge.md",
		"docs/waivers/2026-12-12-final-canary-round.md",
	}
	for _, rel := range files {
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			parent := gitTreeHash(t, dir)
			writeAt(t, dir, rel, "# protected doc\n")
			runGit(t, dir, "add", rel)
			assertRunsFullTier2(t, dir, envLog, nil, rel,
				"STAMP_OUT=98.0", "STAMP_TREE="+parent)
		})
	}
}

// TestTier2ScopedNonDocUnderDocsRunsFull verifies non-doc extensions under
// docs/ never take the docs-only shortcut.
func TestTier2ScopedNonDocUnderDocsRunsFull(t *testing.T) {
	t.Parallel()
	for _, rel := range []string{"docs/helper.go", "docs/run.sh", "docs/a.json"} {
		dir, envLog := newTier2Repo(t)
		parent := gitTreeHash(t, dir)
		writeAt(t, dir, rel, "// not a doc\n")
		runGit(t, dir, "add", rel)
		assertRunsFullTier2(t, dir, envLog, nil, rel,
			"STAMP_OUT=98.0", "STAMP_TREE="+parent)
	}
}

// TestTier2ScopedMixedDiffRunsFull verifies a doc combined with code or a
// spec runs full Tier 2 for both staged diffs and --ref HEAD commits.
func TestTier2ScopedMixedDiffRunsFull(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, want string
		pair       [2]string
	}{
		{"doc+go", "non-doc path",
			[2]string{"docs/sub/foo.md", "main.go"}},
		{"doc+spec", "protected doc",
			[2]string{"docs/sub/foo.md", "specs/00-gates.md"}},
	}
	for _, tc := range cases {
		dir, envLog := newTier2Repo(t)
		parent := gitTreeHash(t, dir)
		writeAt(t, dir, tc.pair[0], "# Doc\n")
		writeAt(t, dir, tc.pair[1], "// changed\n")
		runGit(t, dir, "add", tc.pair[0], tc.pair[1])
		assertFullReason(t, dir, envLog, nil, tc.name+" staged",
			tc.want, "STAMP_OUT=98.0", "STAMP_TREE="+parent)
		runGit(t, dir, "commit", "-q", "-m", tc.name)
		log2 := filepath.Join(filepath.Dir(dir), "env2.log")
		assertFullReason(t, dir, log2, []string{"--ref", "HEAD"},
			tc.name+" ref", tc.want, "STAMP_OUT=98.0",
			"STAMP_TREE="+parent)
	}
}

// TestTier2ScopedMoveCodeDocRunsFull verifies moving code into docs/
// runs full Tier 2 because --no-renames reports the source path too.
func TestTier2ScopedMoveCodeDocRunsFull(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	parent := gitTreeHash(t, dir)
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o700); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "mv", "main.go", "docs/moved.md")
	assertFullReason(t, dir, envLog, nil, "staged git mv",
		"non-doc path", "STAMP_OUT=98.0", "STAMP_TREE="+parent)
	runGit(t, dir, "commit", "-q", "-m", "move main.go into docs")
	log2 := filepath.Join(filepath.Dir(dir), "env2.log")
	assertFullReason(t, dir, log2, []string{"--ref", "HEAD"},
		"ref git mv", "non-doc path", "STAMP_OUT=98.0",
		"STAMP_TREE="+parent)
}

// TestTier2ScopedBadRefAndGitDiffFail checks unresolvable --ref and failing
// git diff / diff-tree exit non-zero with no skip, tests, or stamp.
func TestTier2ScopedBadRefAndGitDiffFail(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	if _, code := runTier2WithArgs(t, dir, envLog,
		[]string{"--ref", "no-such-ref"}); code == 0 {
		t.Fatal("--ref no-such-ref must exit non-zero")
	}
	if _, err := os.Stat(envLog); err == nil {
		t.Fatal("bad --ref must not run go test")
	}
	assertNoStampWrite(t, dir)

	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	wrap := "#!/bin/bash\nset -eu\ncase \" $* \" in\n" +
		"  *\" diff \"*|*\" diff-tree \"*) exit 1 ;;\n" +
		"esac\nexec \"$REAL_GIT\" \"$@\"\n"
	for _, refMode := range []bool{false, true} {
		d, lg := newTier2Repo(t)
		parent := gitTreeHash(t, d)
		writeAt(t, d, "docs/a.md", "# A\n")
		runGit(t, d, "add", "docs/a.md")
		var args []string
		if refMode {
			runGit(t, d, "commit", "-q", "-m", "docs")
			args = []string{"--ref", "HEAD"}
		}
		writeAt(t, filepath.Dir(d), "bin/git", wrap)
		out, code := runTier2WithArgs(t, d, lg, args,
			"REAL_GIT="+filepath.ToSlash(realGit),
			"STAMP_OUT=98.0", "STAMP_TREE="+parent)
		if code == 0 || strings.Contains(out, "skipping Go tests") {
			t.Fatalf("diff fail (ref=%v): exit %d\n%s", refMode, code, out)
		}
		if _, err := os.Stat(lg); err == nil {
			t.Fatalf("diff fail (ref=%v) must not run go test", refMode)
		}
		assertNoStampWrite(t, d)
	}
}

// TestTier2ScopedUnbornRootMergeRunFull checks unborn HEAD, root commits,
// and 2-parent merge commits never take the docs-only shortcut.
func TestTier2ScopedUnbornRootMergeRunFull(t *testing.T) {
	t.Parallel()
	for _, commit := range []bool{false, true} {
		d, lg := newTier2Repo(t)
		runGit(t, d, "checkout", "-q", "--orphan", "onlydoc")
		runGit(t, d, "rm", "-q", "--cached", "go.mod", "main.go",
			".gitignore")
		writeAt(t, d, "docs/a.md", "# A\n")
		runGit(t, d, "add", "docs/a.md")
		var args []string
		want := "unborn HEAD"
		if commit {
			runGit(t, d, "commit", "-q", "-m", "root doc")
			args = []string{"--ref", "HEAD"}
			want = "no single parent"
		}
		out, code := runTier2WithArgs(t, d, lg, args,
			"STAMP_OUT=98.0", "STAMP_TREE=deadbeef")
		if code != 0 || strings.Contains(out, "skipping Go tests") ||
			!strings.Contains(out, want) {
			t.Fatalf("commit=%v: exit %d (want %q)\n%s",
				commit, code, want, out)
		}
		if seen := readTier2Env(t, lg); seen["VET"] != "1" {
			t.Fatalf("commit=%v must run go vet: %v", commit, seen)
		}
		slog, err := os.ReadFile(filepath.Join(filepath.Dir(d),
			"stamp.log"))
		if err != nil || !strings.Contains(string(slog),
			"tier2-stamp write ") {
			t.Fatalf("commit=%v must attempt stamp write: %v %q",
				commit, err, slog)
		}
	}
	dir, envLog := newTier2Repo(t)
	runGit(t, dir, "checkout", "-q", "-b", "side")
	writeAt(t, dir, "docs/a.md", "# Side\n")
	runGit(t, dir, "add", "docs/a.md")
	runGit(t, dir, "commit", "-q", "-m", "side doc")
	runGit(t, dir, "checkout", "-q", "-")
	writeAt(t, dir, "docs/b.md", "# Main\n")
	runGit(t, dir, "add", "docs/b.md")
	runGit(t, dir, "commit", "-q", "-m", "main doc")
	mainTree := gitTreeHash(t, dir)
	runGit(t, dir, "merge", "--no-ff", "-q", "side", "-m", "merge docs")
	assertFullReason(t, dir, envLog, []string{"--ref", "HEAD"},
		"merge docs", "no single parent", "STAMP_OUT=98.0",
		"STAMP_TREE="+mainTree)
	if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
		t.Fatalf("merge docs must run go vet: %v", seen)
	}
}

// TestTier2ScopedUnstampedParentRunsFull checks docs-only diffs run full
// Tier 2 when the parent tree lacks a valid signed stamp in $CTX.
func TestTier2ScopedUnstampedParentRunsFull(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "docs/a.md", "# A\n")
	runGit(t, dir, "add", "docs/a.md")
	assertFullReason(t, dir, envLog, nil, "unstamped index",
		"no valid parent stamp", "STAMP_OUT=98.0", "STAMP_TREE=deadbeef")
	runGit(t, dir, "commit", "-q", "-m", "docs")
	log2 := filepath.Join(filepath.Dir(dir), "env2.log")
	assertFullReason(t, dir, log2, []string{"--ref", "HEAD"},
		"unstamped ref", "no valid parent stamp", "STAMP_OUT=98.0",
		"STAMP_TREE=deadbeef")
}

// TestTier2ScopedMidRunSwapDoesNotSkip checks a mid-run HEAD/index swap to
// a docs-only diff during stamp check still tests the original code tree.
func TestTier2ScopedMidRunSwapDoesNotSkip(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		mode string
		args []string
	}{
		{"index", nil},
		{"swapref", []string{"--ref", "HEAD"}},
	} {
		dir, envLog := newTier2Repo(t)
		parent := gitTreeHash(t, dir)
		writeAt(t, dir, "main.go", "package main\n\nfunc code() {}\n")
		runGit(t, dir, "add", "main.go")
		if tc.mode == "swapref" {
			runGit(t, dir, "commit", "-q", "-m", "code")
		}
		origTree := gitTreeHash(t, dir)
		out, code := runTier2WithArgs(t, dir, envLog, tc.args,
			"STAMP_OUT=98.0", "STAMP_TREE="+parent,
			"MIDRUN_SWAP_DOCS="+tc.mode)
		if code == 0 || strings.Contains(out, "skipping Go tests") ||
			!strings.Contains(out, "tree changed during Tier 2") {
			t.Fatalf("%s: exit %d\n%s", tc.mode, code, out)
		}
		seen := readTier2Env(t, envLog)
		if seen["VET"] != "1" || seen["RUN_TREE"] != origTree {
			t.Fatalf("%s: must test %s, got %v", tc.mode, origTree, seen)
		}
		assertNoStampWrite(t, dir)
	}
}
