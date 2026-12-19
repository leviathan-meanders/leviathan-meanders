// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const argsStubGateMain = "package main\n\n" +
	"import (\n\t\"fmt\"\n\t\"os\"\n\t\"strings\"\n)\n\n" +
	"func main() {\n" +
	"\tfmt.Println(\"args:\" + strings.Join(os.Args[1:], \" \"))\n" +
	"}\n"

const stagedOnlyGateMain = "package main\n\nimport \"fmt\"\n\n" +
	"func main() {\n\tfmt.Println(\"from-staged-index\")\n}\n"

const unstagedFailGateMain = "package main\n\nimport \"os\"\n\n" +
	"func main() {\n\tos.Exit(2)\n}\n"

const stageEditGoStub = "#!/bin/bash\n" +
	"set -euo pipefail\n" +
	"printf 'package a\\n// changed\\n' > \"$FAKE_REPO/a.go\"\n" +
	"git -C \"$FAKE_REPO\" add a.go\n" +
	"printf 'stub\\n'\n"

// TestReviewPackFullBadFlagExit64 verifies invalid or repeated flags exit 64
// with usage (covers REQ-00-114, REQ-00-133).
func TestReviewPackFullBadFlagExit64(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	script := repoScript(t, "review-pack.sh")
	for _, args := range [][]string{
		{"--bad", "t1", "t2"},
		{"--bad", "t1"},
		{"--full", "--full", "t1", "t2"},
	} {
		cmd := exec.Command(gitBash(t), append([]string{script}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 64 ||
			!strings.Contains(string(out), "usage:") {
			t.Fatalf("%v: err=%v out=%s", args, err, out)
		}
	}
}

// TestReviewPackFullPassesFlagToNeeded verifies tree, needed, and
// needed --paths all receive --root <repo-root> (not --root .), and
// that --full is forwarded only when requested.
func TestReviewPackFullPassesFlagToNeeded(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		args       []string
		wantSkills string
		wantPaths  string
	}{
		{"default", nil, "needed", "needed --paths"},
		{"full", []string{"--full"}, "needed --full",
			"needed --full --paths"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir, _ := reviewPackRepo(t)
			writeAt(t, dir, "cmd/lm-gate/main.go", argsStubGateMain)
			runGit(t, dir, "add", "cmd/lm-gate/main.go")
			tree := strings.TrimSpace(gitOut(t, dir, "write-tree"))
			wantRoot := strings.TrimSpace(
				gitOut(t, dir, "rev-parse", "--show-toplevel"))
			checkRepoRoot(t, dir, wantRoot)
			argv := append([]string{repoScript(t, "review-pack.sh")},
				append(c.args, "tier1.txt", "tier2.txt")...)
			cmd := exec.Command(gitBash(t), argv...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("review-pack %v: %v: %s", c.args, err, out)
			}
			pack := packDirs(t, dir)[0]
			if filepath.Base(pack) != "review-pack-"+tree[:8] {
				t.Fatalf("pack=%q, want review-pack-%s", pack, tree[:8])
			}
			checkRootArgs(t, pack, "review-tree.txt", wantRoot, "tree")
			checkRootArgs(t, pack, "needed-skills.txt", wantRoot,
				c.wantSkills)
			checkRootArgs(t, pack, "needed-paths.txt", wantRoot,
				c.wantPaths)
		})
	}
}

func checkRepoRoot(t *testing.T, dir, wantRoot string) {
	t.Helper()
	if wantRoot == "" || wantRoot == "." || !filepath.IsAbs(wantRoot) {
		t.Fatalf("bad repo root %q", wantRoot)
	}
	fiDir, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	fiRoot, err := os.Stat(wantRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !os.SameFile(fiDir, fiRoot) {
		t.Fatalf("wantRoot=%q does not match dir=%q", wantRoot, dir)
	}
}

func checkRootArgs(t *testing.T, pack, file, wantRoot, wantTail string) {
	t.Helper()
	got := strings.TrimSpace(packRead(t, pack, file))
	want := "args:--root " + wantRoot + " " + wantTail
	if got != want {
		t.Fatalf("%s = %q, want %q", file, got, want)
	}
}

// TestReviewPackRunsStagedGateFromFiles verifies cmd/lm-gate executes from
// $stage/files using the staged index even with unstaged gate edits and
// untracked files in the worktree.
func TestReviewPackRunsStagedGateFromFiles(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	writeAt(t, dir, "cmd/lm-gate/main.go", stagedOnlyGateMain)
	runGit(t, dir, "add", "cmd/lm-gate/main.go")
	writeAt(t, dir, "cmd/lm-gate/main.go", unstagedFailGateMain)
	writeAt(t, dir, "untracked.go", "package main\n")
	runPack(t, dir)
	pack := packDirs(t, dir)[0]
	got := packRead(t, pack, "review-tree.txt")
	if strings.TrimSpace(got) != "from-staged-index" {
		t.Fatalf("review-tree.txt = %q, want from-staged-index", got)
	}
	if _, err := os.Stat(filepath.Join(pack, "files", "untracked.go")); err ==
		nil {
		t.Fatal("untracked.go must not be copied into files/")
	}
}

// TestReviewPackRefusesHiddenIndexFlag verifies review-pack.sh refuses
// an assume-unchanged index flag before running lm-gate or staging.
func TestReviewPackRefusesHiddenIndexFlag(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	if err := os.MkdirAll(filepath.Join(dir, ".cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-index", "--assume-unchanged", "a.go")
	binDir := filepath.Join(t.TempDir(), "bin")
	marker := filepath.Join(t.TempDir(), "go-ran")
	stubGo := "#!/bin/bash\nset -euo pipefail\ntouch \"$GO_MARKER\"\n"
	writeExec(t, filepath.Join(binDir, "go"), stubGo)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"GO_MARKER="+filepath.ToSlash(marker))
	out, err := cmd.CombinedOutput()
	msg := string(out)
	wantFix := "clear assume-unchanged or skip-worktree flags, then retry."
	if err == nil || !strings.Contains(msg, "hidden index flags exist:") ||
		!strings.Contains(msg, "a.go") || !strings.Contains(msg, wantFix) {
		t.Fatalf("hidden flag: err=%v out=%s", err, out)
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("lm-gate must not run when hidden index flags exist")
	}
	assertNoPackDirs(t, "hidden-flag", dir)
}

// TestReviewPackRefusesMidBuildIndexChange verifies staging a file edit
// while lm-gate runs fails closed, publishes no pack, and cleans stage.
func TestReviewPackRefusesMidBuildIndexChange(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	binDir := filepath.Join(t.TempDir(), "bin")
	writeExec(t, filepath.Join(binDir, "go"), stageEditGoStub)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_REPO="+filepath.ToSlash(dir))
	out, err := cmd.CombinedOutput()
	want := "the index changed while the pack was built"
	if err == nil || !strings.Contains(string(out), want) {
		t.Fatalf("mid-build index change: err=%v out=%s", err, out)
	}
	assertNoPackDirs(t, "mid-build-index", dir)
}

// TestReviewPackRefusesMidBuildSkipWorktree verifies setting
// --skip-worktree while lm-gate runs (with write-tree unchanged) is
// caught by the post-build check_hidden guard (TC-181, REQ-00-114).
func TestReviewPackRefusesMidBuildSkipWorktree(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	binDir := filepath.Join(t.TempDir(), "bin")
	stubGo := "#!/bin/bash\nset -euo pipefail\n" +
		"git -C \"$FAKE_REPO\" update-index --skip-worktree a.go\n" +
		"printf 'stub\\n'\n"
	writeExec(t, filepath.Join(binDir, "go"), stubGo)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_REPO="+filepath.ToSlash(dir))
	out, err := cmd.CombinedOutput()
	msg := string(out)
	if err == nil || !strings.Contains(msg, "hidden index flags exist:") ||
		!strings.Contains(msg, "a.go") {
		t.Fatalf("mid-build skip-worktree: err=%v out=%s", err, out)
	}
	assertNoPackDirs(t, "mid-build-skip-worktree", dir)
}

// TestReviewPackCheckHiddenErrors verifies failing git ls-files -v or
// grep exit > 1 fails closed without publishing a pack (REQ-00-114).
func TestReviewPackCheckHiddenErrors(t *testing.T) {
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	gitFail := "#!/bin/bash\nset -eu\ncase \" $* \" in\n" +
		"  *\" ls-files -v \"*) exit 1 ;;\n" +
		"esac\nexec \"$REAL_GIT\" \"$@\"\n"
	cases := []struct {
		name, bin, body, want string
	}{
		{"ls_files_fail", "git", gitFail,
			"cannot inspect index flags"},
		{"grep_exit2", "grep", "#!/bin/bash\nexit 2\n",
			"cannot inspect index flags"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir, _ := reviewPackRepo(t)
			if mkErr := os.MkdirAll(filepath.Join(dir, ".cache"),
				0o755); mkErr != nil {
				t.Fatal(mkErr)
			}
			binDir := filepath.Join(t.TempDir(), "bin")
			writeExec(t, filepath.Join(binDir, tc.bin), tc.body)
			cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
				"tier1.txt", "tier2.txt")
			cmd.Dir = dir
			cmd.Env = append(heavyFreeEnv(),
				"PATH="+binDir+string(os.PathListSeparator)+
					os.Getenv("PATH"),
				"REAL_GIT="+filepath.ToSlash(realGit))
			out, runErr := cmd.CombinedOutput()
			if runErr == nil ||
				!strings.Contains(string(out), tc.want) ||
				!strings.Contains(string(out), "  fix: ") {
				t.Fatalf("%s: err=%v out=%s", tc.name, runErr, out)
			}
			assertNoPackDirs(t, tc.name, dir)
		})
	}
}

// TestReviewPackIgnoresSafeEnvVars verifies review-pack.sh drops all
// 16 named safeEnv() variables (case-insensitively) plus GIT_CONFIG_*
// and passes --no-ext-diff (blocking even repo-local diff.external)
// so exports and diff.patch stay clean (REQ-00-133).
func TestReviewPackIgnoresSafeEnvVars(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	writeAt(t, dir, ".gitattributes", "*.go export-ignore\n")
	runGit(t, dir, "add", ".gitattributes")
	runGit(t, dir, "commit", "-q", "-m", "attr")
	attrRev := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "rm", "-q", ".gitattributes")
	runGit(t, dir, "commit", "-q", "-m", "rm attr")
	writeAt(t, dir, "main.go", "package main\n\nfunc main() {}\n")
	runGit(t, dir, "add", "main.go")
	if err := os.MkdirAll(filepath.Join(dir, ".cache"),
		0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "ext-diff-ran")
	extDiff := filepath.Join(t.TempDir(), "extdiff.sh")
	writeExec(t, extDiff, "#!/bin/bash\n: > '"+
		filepath.ToSlash(marker)+"'\nexit 99\n")
	runGit(t, dir, "config", "diff.external", filepath.ToSlash(extDiff))
	binDir := filepath.Join(t.TempDir(), "bin")
	realGit := safeEnvGitWrap(t, binDir, "")
	env := append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"REAL_GIT="+realGit)
	env = append(env, safeEnvPoisonVars(attrRev, "/no/graft",
		"/no/shallow", filepath.ToSlash(extDiff))...)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("review-pack failed: %v\n%s", err, out)
	}
	if _, statErr := os.Stat(marker); !errors.Is(statErr,
		os.ErrNotExist) {
		t.Fatalf("external diff ran (err=%v)", statErr)
	}
	tree := strings.TrimSpace(gitOut(t, dir, "write-tree"))
	exported := filepath.Join(dir, ".cache", "review-pack-"+tree[:8],
		"files", "main.go")
	if _, statErr := os.Stat(exported); statErr != nil {
		t.Fatalf("GIT_ATTR_SOURCE dropped main.go: %v", statErr)
	}
}

// TestSafeEnvNoProcSubAndCompgenFail verifies neither tier2.sh nor
// review-pack.sh feeds a while loop from < <( process substitution,
// compgen exit 2 exits 1 with exact message/fix (real die() for
// tier2.sh), and compgen exit 1 (empty env) succeeds (L-082, L-024).
func TestSafeEnvNoProcSubAndCompgenFail(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, hdr, want string
	}{
		{"tier2.sh", "set -u\n", "TIER2 FAIL: cannot read env."},
		{"review-pack.sh", "set -euo pipefail\n", "cannot read env"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			src := string(readRepoFile(t, "scripts/"+tc.name))
			if strings.Contains(src, "< <(") {
				t.Fatalf("scripts/%s contains < <( (L-082)", tc.name)
			}
			i := strings.Index(src, "_lc=\"${LC_ALL-}\"")
			j := strings.Index(src, "export GIT_NO_REPLACE_OBJECTS=1")
			if i < 0 || j <= i {
				t.Fatalf("scripts/%s missing safeEnv block", tc.name)
			}
			dieFn := ""
			if tc.name == "tier2.sh" {
				di := strings.Index(src, "die() {")
				dj := strings.Index(src, "# Mirror ")
				if di < 0 || dj <= di {
					t.Fatal("tier2.sh missing real die()")
				}
				dieFn = src[di:dj]
			}
			run := func(rc, tail string) (string, error) {
				p := filepath.Join(t.TempDir(), "chk.sh")
				b := tc.hdr + dieFn + "compgen() { return " + rc + "; }\n" +
					src[i:j] + tail + "\n"
				if err := os.WriteFile(p, []byte(b), 0o600); err != nil {
					t.Fatal(err)
				}
				out, err := exec.Command(gitBash(t), p).CombinedOutput()
				return string(out), err
			}
			out, err := run("2", "echo UNEXPECTED")
			var ex *exec.ExitError
			if !errors.As(err, &ex) || ex.ExitCode() != 1 ||
				!strings.Contains(out, tc.want) ||
				!strings.Contains(out, "  fix: ") {
				t.Fatalf("%s rc=2: err=%v out=%s", tc.name, err, out)
			}
			if out, err = run("1", "echo OK"); err != nil ||
				!strings.Contains(out, "OK") ||
				strings.Contains(out, "cannot read env") {
				t.Fatalf("%s rc=1: err=%v out=%s", tc.name, err, out)
			}
		})
	}
}
