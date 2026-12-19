// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestTier2ScopedModDelAndEmpty covers M:100644:100644 and
// D:100644:000000 allowed docs (skip with no stamp), deleting a
// protected doc (runs full), and an empty diff on an unstamped HEAD
// (non-matching STAMP_TREE; runs full with "empty diff") (REQ-00-132).
func TestTier2ScopedModDelAndEmpty(t *testing.T) {
	t.Parallel()
	d1, l1 := newTier2Repo(t)
	writeAt(t, d1, "docs/ok.md", "# v1\n")
	writeAt(t, d1, "docs/lessons.md", "# lessons\n")
	runGit(t, d1, "add", "docs/ok.md", "docs/lessons.md")
	runGit(t, d1, "commit", "-q", "-m", "docs base")
	p1 := gitTreeHash(t, d1)
	writeAt(t, d1, "docs/ok.md", "# v2\n")
	runGit(t, d1, "add", "docs/ok.md")
	if out, code := runTier2WithArgs(t, d1, l1, nil,
		"STAMP_OUT=98.0", "STAMP_TREE="+p1); code != 0 ||
		!strings.Contains(out, "skipping Go tests") {
		t.Fatalf("modify allowed doc: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, d1)

	runGit(t, d1, "rm", "-f", "-q", "docs/ok.md")
	if out, code := runTier2WithArgs(t, d1, l1, nil,
		"STAMP_OUT=98.0", "STAMP_TREE="+p1); code != 0 ||
		!strings.Contains(out, "skipping Go tests") {
		t.Fatalf("delete allowed doc: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, d1)

	d2, l2 := newTier2Repo(t)
	writeAt(t, d2, "docs/lessons.md", "# lessons\n")
	runGit(t, d2, "add", "docs/lessons.md")
	runGit(t, d2, "commit", "-q", "-m", "lessons")
	p2 := gitTreeHash(t, d2)
	runGit(t, d2, "rm", "-q", "docs/lessons.md")
	out, code := runTier2WithArgs(t, d2, l2, nil,
		"STAMP_OUT=98.0", "STAMP_TREE="+p2)
	if code != 0 || strings.Contains(out, "skipping Go tests") ||
		!strings.Contains(out, "protected doc") {
		t.Fatalf("delete protected doc: exit %d\n%s", code, out)
	}

	d3, l3 := newTier2Repo(t)
	out, code = runTier2WithArgs(t, d3, l3, nil,
		"STAMP_OUT=98.0", "STAMP_TREE=deadbeef")
	if code != 0 || strings.Contains(out, "skipping Go tests") ||
		!strings.Contains(out, "empty diff") {
		t.Fatalf("empty diff: exit %d\n%s", code, out)
	}
}

// TestTier2ScopedRefIgnoresHiddenFlags verifies --ref HEAD succeeds
// even when --assume-unchanged or --skip-worktree is set in $ROOT,
// proving check_hidden() runs in index mode only (REQ-00-114, TC-140).
func TestTier2ScopedRefIgnoresHiddenFlags(t *testing.T) {
	t.Parallel()
	for _, flag := range []string{"--assume-unchanged", "--skip-worktree"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			headTree := gitTreeHash(t, dir)
			runGit(t, dir, "update-index", flag, "main.go")
			out, code := runTier2WithArgs(t, dir, envLog,
				[]string{"--ref", "HEAD"})
			if code != 0 {
				t.Fatalf("%s with --ref HEAD: exit %d\n%s",
					flag, code, out)
			}
			if seen := readTier2Env(t, envLog); seen["RUN_TREE"] != headTree {
				t.Fatalf("%s: RUN_TREE=%q want %q",
					flag, seen["RUN_TREE"], headTree)
			}
		})
	}
}

// TestTier2ScopedGraftedMergeRunsFull verifies --ref mode refuses
// .git/info/grafts (1-parent graft) and .git/shallow and runs full
// Tier 2 with go vet. Env unsets, core.commitGraph=false, and repeated
// flags are in TestTier2ScopedEnvAndRepeatFlags (REQ-00-132, E-103).
func TestTier2ScopedGraftedMergeRunsFull(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"grafts", "shallow"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			dir, envLog := newTier2Repo(t)
			base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			baseTree := gitTreeHash(t, dir)
			writeAt(t, dir, "docs/a.md", "# A\n")
			runGit(t, dir, "add", "docs/a.md")
			runGit(t, dir, "commit", "-q", "-m", "doc commit")
			tip := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
			rel := filepath.Join(".git", "shallow")
			body := tip + "\n"
			if kind == "grafts" {
				rel = filepath.Join(".git", "info", "grafts")
				body = tip + " " + base + "\n"
			}
			mark := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(mark), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(mark, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			out, code := runTier2WithArgs(t, dir, envLog,
				[]string{"--ref", "HEAD"}, "STAMP_OUT=98.0",
				"STAMP_TREE="+baseTree)
			if code != 0 || strings.Contains(out, "skipping Go tests") ||
				!strings.Contains(out, "grafts or shallow history") {
				t.Fatalf("%s --ref: exit %d\n%s", kind, code, out)
			}
			if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
				t.Fatalf("%s --ref must run go vet: %v", kind, seen)
			}
		})
	}
}

// seedAttrAndDocRepo creates a repo with an export-ignore attr commit
// (attrRev), a clean base commit (base, baseTree), and a doc commit
// (tip) on top for env-unset and repeat-flag tests.
func seedAttrAndDocRepo(t *testing.T) (dir, envLog, attrRev, base,
	baseTree, tip string) {
	t.Helper()
	dir, envLog = newTier2Repo(t)
	writeAt(t, dir, ".gitattributes", "*.go export-ignore\n")
	runGit(t, dir, "add", ".gitattributes")
	runGit(t, dir, "commit", "-q", "-m", "attr")
	attrRev = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "rm", "-q", ".gitattributes")
	runGit(t, dir, "commit", "-q", "-m", "rm attr")
	base = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	baseTree = gitTreeHash(t, dir)
	writeAt(t, dir, "docs/a.md", "# A\n")
	runGit(t, dir, "add", "docs/a.md")
	runGit(t, dir, "commit", "-q", "-m", "doc commit")
	tip = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	return dir, envLog, attrRev, base, baseTree, tip
}

// safeEnvPoisonVars returns all 16 named safeEnv() variables (with
// lowercase/mixed-case variants) plus GIT_CONFIG_* to test dropping.
func safeEnvPoisonVars(attrRev, extGraft, extShallow,
	extDiff string) []string {
	return []string{
		"GIT_INDEX_FILE=/no/idx", "GIT_DIR=/no/gitdir",
		"GIT_WORK_TREE=/no/wt", "GIT_COMMON_DIR=/no/common",
		"GIT_REPLACE_REF_BASE=refs/fake/", "GIT_OBJECT_DIRECTORY=/no/obj",
		"GIT_ALTERNATE_OBJECT_DIRECTORIES=/no/alt", "GIT_NAMESPACE=fake",
		"GIT_SHALLOW_FILE=" + extShallow, "GIT_CONFIG=/no/cfg",
		"GIT_EXEC_PATH=/no/exec", "git_attr_source=" + attrRev,
		"GIT_TEMPLATE_DIR=/no/tpl", "GiT_ExTeRnAl_DiFf=" + extDiff,
		"GIT_GRAFT_FILE=" + extGraft, "godebug=x=1",
		"git_config_count=1", "GIT_CONFIG_KEY_0=diff.external",
		"GIT_CONFIG_VALUE_0=" + extDiff,
	}
}

// safeEnvGitWrap writes a git wrapper under binDir that fails if any
// safeEnv() var leaks (case-insensitively) and optionally logs
// rev-parse calls when gitLog is non-empty.
func safeEnvGitWrap(t *testing.T, binDir, gitLog string) string {
	t.Helper()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	logLine := ""
	if gitLog != "" {
		logLine = "case \" $* \" in *\" rev-parse \"*) " +
			"printf '%s\\n' \"$*\" >> \"$GIT_LOG\" ;; esac\n"
	}
	wrap := "#!/bin/bash\nset -eu\nLC_ALL=C\n" +
		"while IFS= read -r k; do\n  case \"${k^^}\" in\n" +
		"    GIT_INDEX_FILE|GIT_DIR|GIT_WORK_TREE|GIT_COMMON_DIR|" +
		"GODEBUG|GIT_GRAFT_FILE|GIT_SHALLOW_FILE|GIT_REPLACE_REF_BASE|" +
		"GIT_CONFIG|GIT_ATTR_SOURCE|GIT_OBJECT_DIRECTORY|GIT_NAMESPACE|" +
		"GIT_EXEC_PATH|GIT_ALTERNATE_OBJECT_DIRECTORIES|" +
		"GIT_TEMPLATE_DIR|GIT_EXTERNAL_DIFF|GIT_CONFIG_*)\n" +
		"      echo \"LEAKED:$k\" >&2; exit 97 ;;\n  esac\n" +
		"done < <(compgen -e)\n" + logLine + "exec \"$REAL_GIT\" \"$@\"\n"
	writeExec(t, filepath.Join(binDir, "git"), wrap)
	return filepath.ToSlash(realGit)
}

// TestTier2ScopedEnvAndRepeatFlags verifies tier2.sh drops all 16
// named safeEnv() variables (case-insensitively) plus GIT_CONFIG_*,
// passes -c core.commitGraph=false to rev-parse, and obeys repeated
// --ref (last wins) (REQ-00-114, REQ-00-132, TC-140, E-103).
func TestTier2ScopedEnvAndRepeatFlags(t *testing.T) {
	t.Parallel()
	dir, envLog, attrRev, base, baseTree, tip := seedAttrAndDocRepo(t)
	ext := t.TempDir()
	extGraft := filepath.Join(ext, "ext-grafts")
	if err := os.WriteFile(extGraft,
		[]byte(tip+" "+base+" "+base+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	extShallow := filepath.Join(ext, "ext-shallow")
	if err := os.WriteFile(extShallow, []byte(tip+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitLog := filepath.Join(filepath.Dir(dir), "git.log")
	realGit := safeEnvGitWrap(t, filepath.Join(filepath.Dir(dir), "bin"),
		gitLog)
	extra := append([]string{
		"REAL_GIT=" + realGit, "GIT_LOG=" + filepath.ToSlash(gitLog),
		"STAMP_OUT=98.0", "STAMP_TREE=" + baseTree,
	}, safeEnvPoisonVars(attrRev, filepath.ToSlash(extGraft),
		filepath.ToSlash(extShallow), "/no/diff")...)
	out, code := runTier2WithArgs(t, dir, envLog,
		[]string{"--ref", "badref", "--ref", "HEAD"}, extra...)
	if code != 0 || !strings.Contains(out, "skipping Go tests") {
		t.Fatalf("env/--ref repeat: exit %d\n%s", code, out)
	}
	raw, err := os.ReadFile(gitLog)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, ln := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if ln == "" || strings.Contains(ln, "--show-toplevel") {
			continue
		}
		checked++
		if !strings.Contains(ln, "core.commitGraph=false") {
			t.Errorf("rev-parse lacked commitGraph=false: %s", ln)
		}
	}
	if checked == 0 {
		t.Fatal("expected at least one rev-parse call checked")
	}
}

// TestTier2ScopedRepeatedFullStamps verifies repeated --full skips
// tier2-stamp check and the docs-only fast path even when the staged
// tree is stamped, runs go vet, and writes a stamp (REQ-00-132).
func TestTier2ScopedRepeatedFullStamps(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "docs/b.md", "# B\n")
	runGit(t, dir, "add", "docs/b.md")
	stagedTree := gitTreeHash(t, dir)
	realGo := wrapTier2Bin(t, dir, "go", "#!/bin/bash\nset -eu\n"+
		"case \" $* \" in *\" tier2-stamp check \"*) exit 98 ;; esac\n"+
		"exec \"$GO_REAL\" \"$@\"\n")
	out, code := runTier2WithArgs(t, dir, envLog,
		[]string{"--full", "--full"}, "GO_REAL="+realGo,
		"STAMP_OUT=98.0", "STAMP_TREE="+stagedTree)
	if code != 0 || strings.Contains(out, "skipping Go tests") ||
		strings.Contains(out, "signed stamp") {
		t.Fatalf("repeated --full: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, envLog); seen["VET"] != "1" {
		t.Fatalf("repeated --full must run go vet: %v", seen)
	}
	slog, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "stamp.log"))
	if err != nil || !strings.Contains(string(slog),
		"tier2-stamp write "+stagedTree+" ") {
		t.Fatalf("repeated --full must write stamp: %v %q", err, slog)
	}
}

// TestTier2ScopedChangedPathsFailClosed verifies index-mode non-unborn
// rev-parse errors, detached HEAD (empty symbolic-ref), show-ref exit
// 0 or 2, and failing --ref rev-list exit 1 with no skip, tests, or
// stamp write (REQ-00-114, REQ-00-132, TC-140).
func TestTier2ScopedChangedPathsFailClosed(t *testing.T) {
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		args []string
		body string
	}{
		{"non_unborn_rev_parse", nil,
			"  *\" rev-parse --verify HEAD\"*) " +
				"echo 'fatal: corrupt HEAD' >&2; exit 128 ;;"},
		{"detached_symref", nil,
			"  *\" rev-parse --verify HEAD\"*) " +
				"echo 'fatal: Needed a single revision' >&2; exit 128 ;;\n" +
				"  *\" symbolic-ref -q HEAD\"*) exit 1 ;;"},
		{"show_ref_exit0", nil,
			"  *\" rev-parse --verify HEAD\"*) " +
				"echo 'fatal: Needed a single revision' >&2; exit 128 ;;\n" +
				"  *\" symbolic-ref -q HEAD\"*) echo refs/heads/main ;;\n" +
				"  *\" show-ref --verify -q \"*) exit 0 ;;"},
		{"show_ref_exit2", nil,
			"  *\" rev-parse --verify HEAD\"*) " +
				"echo 'fatal: Needed a single revision' >&2; exit 128 ;;\n" +
				"  *\" symbolic-ref -q HEAD\"*) echo refs/heads/main ;;\n" +
				"  *\" show-ref --verify -q \"*) exit 2 ;;"},
		{"ref_rev_list_fail", []string{"--ref", "HEAD"},
			"  *\" rev-list --parents -n 1 \"*) exit 1 ;;"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d, lg := newTier2Repo(t)
			parent := gitTreeHash(t, d)
			writeAt(t, d, "docs/a.md", "# A\n")
			runGit(t, d, "add", "docs/a.md")
			if len(tc.args) > 0 {
				runGit(t, d, "commit", "-q", "-m", "docs")
			}
			wrap := "#!/bin/bash\nset -eu\ncase \" $* \" in\n" + tc.body +
				"\nesac\nexec \"$REAL_GIT\" \"$@\"\n"
			writeExec(t, filepath.Join(filepath.Dir(d), "bin", "git"), wrap)
			out, code := runTier2WithArgs(t, d, lg, tc.args,
				"REAL_GIT="+filepath.ToSlash(realGit),
				"STAMP_OUT=98.0", "STAMP_TREE="+parent)
			if code != 1 || strings.Contains(out, "unborn HEAD") ||
				strings.Contains(out, "skipping Go tests") {
				t.Fatalf("%s: exit %d\n%s", tc.name, code, out)
			}
			if _, statErr := os.Stat(lg); statErr == nil {
				t.Fatalf("%s must not run go test", tc.name)
			}
			assertNoStampWrite(t, d)
		})
	}
}

// TestTier2ScopedRejectsGitDirAndSymlink verifies tier2.sh refuses a
// gitdir: pointer file or linked .git before cp -a and read-tree can
// touch a live repository (REQ-00-114, REQ-00-132, TC-140).
func TestTier2ScopedRejectsGitDirAndSymlink(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"gitdir_file", "linked_dir"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			d, lg := newTier2Repo(t)
			realGitDir := filepath.Join(t.TempDir(), "real.git")
			if err := os.Rename(filepath.Join(d, ".git"),
				realGitDir); err != nil {
				t.Fatal(err)
			}
			if kind == "gitdir_file" {
				body := "gitdir: " + filepath.ToSlash(realGitDir) + "\n"
				writeAt(t, d, ".git", body)
			} else {
				makeDirLink(t, filepath.Join(d, ".git"), realGitDir)
			}
			idxPath := filepath.Join(realGitDir, "index")
			before, err := os.ReadFile(idxPath)
			if err != nil {
				t.Fatal(err)
			}
			out, code := runTier2WithArgs(t, d, lg, []string{"--ref", "HEAD"})
			if code != 1 || !strings.Contains(out,
				".git must be a real directory") {
				t.Fatalf("%s: exit %d\n%s", kind, code, out)
			}
			after, err := os.ReadFile(idxPath)
			if err != nil || string(after) != string(before) {
				t.Fatalf("%s altered live index: err=%v", kind, err)
			}
			if _, statErr := os.Stat(lg); statErr == nil {
				t.Fatalf("%s must not run go test", kind)
			}
			assertNoStampWrite(t, d)
		})
	}
}
