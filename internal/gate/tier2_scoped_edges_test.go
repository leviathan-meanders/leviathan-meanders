// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// wrapTier2Bin renames fake go/git in dir's parent bin folder to
// *-real and installs a wrapper script that execs it when appropriate.
func wrapTier2Bin(t *testing.T, dir, name, body string) string {
	t.Helper()
	bin := filepath.Join(filepath.Dir(dir), "bin")
	orig := filepath.Join(bin, name)
	realPath := ""
	if _, err := os.Stat(orig); err == nil {
		realPath = orig + "-real"
		if err := os.Rename(orig, realPath); err != nil {
			t.Fatal(err)
		}
	} else {
		p, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		realPath = p
	}
	writeExec(t, orig, body)
	return filepath.ToSlash(realPath)
}

// TestTier2ScopedLowStampNeverSkips matches real cmd/lm-gate/stamp.go
// exit-1 stderr (below-floor, forged, mismatched, missing key,
// unreadable, exit 2, miss plus extra line) and non-numeric stdout on
// TREE over a validly stamped parent (REQ-00-132).
func TestTier2ScopedLowStampNeverSkips(t *testing.T) {
	t.Parallel()
	miss := "Tier 2 runs in full: no Tier 2 stamp for this tree."
	cases := []struct {
		name, resp string
	}{
		{"below_floor",
			"echo 'Tier 2 runs in full: the coverage is below 95.0%.' >&2;" +
				" exit 1"},
		{"forged",
			"echo 'Tier 2 runs in full: the Tier 2 stamp signature " +
				"is wrong.' >&2; exit 1"},
		{"mismatched",
			"echo 'Tier 2 runs in full: the Tier 2 stamp does not " +
				"match.' >&2; exit 1"},
		{"missing_key",
			"echo 'Tier 2 runs in full: the vault key is missing.' >&2;" +
				" exit 1"},
		{"unreadable",
			"echo 'Tier 2 runs in full: the Tier 2 stamp cannot be " +
				"read: is a directory.' >&2; exit 1"},
		{"exit_two", "echo '" + miss + "' >&2; exit 2"},
		{"miss_plus_extra",
			"printf '" + miss + "\\nextra err\\n' >&2; exit 1"},
		{"non_numeric", "echo 'badcov'; exit 0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			parent := gitTreeHash(t, dir)
			writeAt(t, dir, "docs/note.md", "# Note\n")
			runGit(t, dir, "add", "docs/note.md")
			tree := gitTreeHash(t, dir)
			wrap := "#!/bin/bash\nset -eu\ncase \" $* \" in\n" +
				"  *\" tier2-stamp check " + tree + " \"*) " +
				tc.resp + " ;;\n" +
				"  *\" tier2-stamp check " + parent +
				" \"*) echo 98.0; exit 0 ;;\n" +
				"esac\nexec \"$GO_REAL\" \"$@\"\n"
			realGo := wrapTier2Bin(t, dir, "go", wrap)
			out, code := runTier2WithArgs(t, dir, envLog, nil,
				"GO_REAL="+realGo)
			if code != 0 || strings.Contains(out, "skipping Go tests") ||
				!strings.Contains(out, "invalid or low tree stamp") {
				t.Fatalf("%s: exit %d\n%s", tc.name, code, out)
			}
			if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
				t.Fatalf("%s must run go vet: %v", tc.name, seen)
			}
		})
	}
}

// TestTier2ScopedBelowFloorParentStampRunsFull verifies a parent stamp
// below 95.0% never authorizes skipping Go tests (REQ-00-132, TC-140).
func TestTier2ScopedBelowFloorParentStampRunsFull(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	parent := gitTreeHash(t, dir)
	writeAt(t, dir, "docs/note.md", "# Note\n")
	runGit(t, dir, "add", "docs/note.md")
	out, code := runTier2WithArgs(t, dir, envLog, nil,
		"STAMP_OUT=94.9", "STAMP_TREE="+parent)
	if code != 0 || strings.Contains(out, "skipping Go tests") ||
		!strings.Contains(out, "no valid parent stamp") {
		t.Fatalf("below-floor parent: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
		t.Fatalf("below-floor parent must run go vet: %v", seen)
	}
}

// TestTier2ScopedMidRunSwapOnDocsFastPath mutates the index or target
// ref during stamp check on PARENT_TREE of a true docs-only diff,
// proving recheck_tree in the fast path fails closed (TC-140, BDD-68).
func TestTier2ScopedMidRunSwapOnDocsFastPath(t *testing.T) {
	t.Parallel()
	const wantFix = "leave the index and target ref unchanged " +
		"during Tier 2, then retry."
	for _, tc := range []struct {
		mode string
		args []string
	}{
		{"index", nil},
		{"ref", []string{"--ref", "HEAD"}},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			parent := gitTreeHash(t, dir)
			writeAt(t, dir, "docs/note.md", "# Note\n")
			runGit(t, dir, "add", "docs/note.md")
			commitCmd := ""
			if tc.mode == "ref" {
				runGit(t, dir, "commit", "-q", "-m", "docs")
				commitCmd = "git -C \"$REPO_DIR\" commit -q -m swap\n"
			}
			wrap := "#!/bin/bash\nset -eu\n" +
				"case \" $* \" in *\" tier2-stamp check " + parent +
				" \"*)\n  printf 'package main\\nfunc s(){}\\n' > " +
				"\"$REPO_DIR/main.go\"\n  git -C \"$REPO_DIR\" add " +
				"main.go\n  " + commitCmd + "esac\nexec \"$GO_REAL\" \"$@\"\n"
			realGo := wrapTier2Bin(t, dir, "go", wrap)
			out, code := runTier2WithArgs(t, dir, envLog, tc.args,
				"GO_REAL="+realGo, "STAMP_OUT=98.0",
				"STAMP_TREE="+parent)
			if code != 1 || strings.Contains(out, "skipping Go tests") ||
				!strings.Contains(out, "tree changed during Tier 2") ||
				!strings.Contains(out, wantFix) {
				t.Fatalf("%s: exit %d\n%s", tc.mode, code, out)
			}
			assertNoStampWrite(t, dir)
		})
	}
}

// TestTier2ScopedCheckHiddenErrorsAndMidRun tests failing ls-files -v,
// grep exit 2, pre-start --skip-worktree, and mid-run
// --assume-unchanged in recheck_tree (REQ-00-114, TC-140).
func TestTier2ScopedCheckHiddenErrorsAndMidRun(t *testing.T) {
	t.Parallel()
	const wantFix = "clear assume-unchanged or skip-worktree flags, " +
		"then retry."
	d1, l1 := newTier2Repo(t)
	realGit := wrapTier2Bin(t, d1, "git",
		"#!/bin/bash\nset -eu\ncase \" $* \" in\n"+
			"  *\" ls-files -v \"*) exit 1 ;;\nesac\n"+
			"exec \"$GIT_REAL\" \"$@\"\n")
	if out, code := runTier2WithArgs(t, d1, l1, nil,
		"GIT_REAL="+realGit); code != 1 ||
		!strings.Contains(out, "cannot inspect index flags") {
		t.Fatalf("ls-files fail: exit %d\n%s", code, out)
	}
	d2, l2 := newTier2Repo(t)
	wrapTier2Bin(t, d2, "grep", "#!/bin/bash\nexit 2\n")
	if out, code := runTier2WithArgs(t, d2, l2, nil); code != 1 ||
		!strings.Contains(out, "cannot inspect index flags") {
		t.Fatalf("grep exit 2: exit %d\n%s", code, out)
	}
	d3, l3 := newTier2Repo(t)
	runGit(t, d3, "update-index", "--skip-worktree", "main.go")
	if out, code := runTier2WithArgs(t, d3, l3, nil); code != 1 ||
		!strings.Contains(out, "hidden index flags exist:") ||
		!strings.Contains(out, wantFix) {
		t.Fatalf("skip-worktree: exit %d\n%s", code, out)
	}
	d4, l4 := newTier2Repo(t)
	realGo := wrapTier2Bin(t, d4, "go",
		"#!/bin/bash\nset -eu\ncase \" $* \" in\n"+
			"  *\" -list \"*) git -C \"$REPO_DIR\" update-index "+
			"--assume-unchanged main.go ;;\nesac\n"+
			"exec \"$GO_REAL\" \"$@\"\n")
	if out, code := runTier2WithArgs(t, d4, l4, nil,
		"GO_REAL="+realGo); code != 1 ||
		!strings.Contains(out, "hidden index flags exist:") {
		t.Fatalf("mid-run hide: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, d4)
}

// isDocsOnlyFn returns the extracted is_docs_only Bash function from
// scripts/tier2.sh for fast unit checks on edge-case diff lines.
func isDocsOnlyFn(t *testing.T) string {
	t.Helper()
	script := filepath.ToSlash(repoScript(t, "tier2.sh"))
	raw, err := exec.Command(gitBash(t), "-c",
		"awk '/^is_docs_only\\(\\)/{f=1} f; f && /^}/{exit}' \""+
			script+"\"").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// TestTier2ScopedUnsafeModesRunFull verifies gitlink (160000) and
// executable (100755) run full Tier 2 end-to-end, and is_docs_only
// rejects symlink (120000), typechange (T), and quoted/empty paths.
func TestTier2ScopedUnsafeModesRunFull(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, mode, rel string }{
		{"gitlink", "160000", "docs/sub.md"},
		{"exec", "100755", "docs/exec.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			parent := gitTreeHash(t, dir)
			sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			if tc.mode != "160000" {
				sha = strings.TrimSpace(gitOut(t, dir, "rev-parse",
					"HEAD:main.go"))
			}
			runGit(t, dir, "update-index", "--add", "--cacheinfo",
				tc.mode+","+sha+","+tc.rel)
			out, code := runTier2WithArgs(t, dir, envLog, nil,
				"STAMP_OUT=98.0", "STAMP_TREE="+parent)
			if code != 0 || strings.Contains(out, "skipping Go tests") ||
				!strings.Contains(out, "non-regular mode") {
				t.Fatalf("%s: exit %d\n%s", tc.name, code, out)
			}
		})
	}
	fn := isDocsOnlyFn(t)
	runner := filepath.Join(t.TempDir(), "chk.sh")
	writeAt(t, filepath.Dir(runner), "chk.sh",
		"#!/bin/bash\n"+fn+"\nis_docs_only \"$(cat)\"\n")
	for _, tc := range []struct{ line, want string }{
		{":000000 120000 0000000 1111111 A\tdocs/link.md",
			"non-regular mode"},
		{":100644 120000 1111111 2222222 T\tdocs/t.md", "non-regular mode"},
		{":100644 100755 1111111 2222222 M\tdocs/exec.md",
			"non-regular mode"},
		{":000000 100644 0000000 1111111 A\t", "quoted path"},
		{":000000 100644 0000000 1111111 A\t\"docs/a.md\"", "quoted path"},
		{":000000 100644 0000000 1111111 A\tdocs/a\\b.md", "quoted path"},
	} {
		cmd := exec.Command(gitBash(t), runner)
		cmd.Stdin = strings.NewReader(tc.line)
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), tc.want) {
			t.Errorf("%q: err=%v out=%s want=%q", tc.line, err, out, tc.want)
		}
	}
}

// TestTier2ScopedDocsOnlyParity globs internal/gate/*_test.go for
// readRepoFile doc literals (plus counts_test and lefthook3_test tables,
// including CHANGELOG.md) and proves is_docs_only excludes every one.
func TestTier2ScopedDocsOnlyParity(t *testing.T) {
	t.Parallel()
	callRE := regexp.MustCompile(`readRepoFile\([^,]+,\s*"(docs/[^"]+` +
		`|README\.md|ROADMAP\.md|AGENTS\.md|CLAUDE\.md|GEMINI\.md` +
		`|specs/[^"]+|CHANGELOG\.md)"`)
	tblRE := regexp.MustCompile(`"(docs/[^"]+|README\.md|ROADMAP\.md|` +
		`AGENTS\.md|CLAUDE\.md|GEMINI\.md|specs/[^"]+|CHANGELOG\.md)"`)
	paths := map[string]bool{
		"specs/00-gates.md": true, "AGENTS.md": true,
		"CLAUDE.md": true, "GEMINI.md": true,
	}
	matches, err := filepath.Glob("*_test.go")
	if err != nil || len(matches) == 0 {
		t.Fatalf("glob *_test.go: %v (%d)", err, len(matches))
	}
	for _, f := range matches {
		raw, rerr := os.ReadFile(f)
		if rerr != nil {
			t.Fatal(rerr)
		}
		for _, m := range callRE.FindAllStringSubmatch(string(raw), -1) {
			if !strings.HasSuffix(m[1], "/") {
				paths[m[1]] = true
			}
		}
		if f == "counts_test.go" || f == "lefthook3_test.go" {
			for _, m := range tblRE.FindAllStringSubmatch(string(raw), -1) {
				if !strings.HasSuffix(m[1], "/") {
					paths[m[1]] = true
				}
			}
		}
	}
	fn := isDocsOnlyFn(t)
	for rel := range paths {
		line := ":000000 100644 0000000 1111111 A\t" + rel
		out, rerr := exec.Command(gitBash(t), "-c",
			fn+"\nis_docs_only \"$1\"", "sh", line).CombinedOutput()
		if rerr == nil || !strings.Contains(string(out), "protected doc") {
			t.Errorf("is_docs_only must reject %q: err=%v out=%s",
				rel, rerr, out)
		}
	}
}
