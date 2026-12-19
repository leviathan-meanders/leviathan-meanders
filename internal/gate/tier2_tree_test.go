// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeTier2Go stands in for go. It answers go env, the lm-gate
// tier2-stamp calls (STAMP_OUT is what check prints; empty fails it;
// STAMP_TREE limits check hits to one tree; STAMP_CHKFAIL echoes 98.0
// and fails check; STAMP_NOISE adds go run's "exit status 1" line to
// stderr; write lines go to STAMP_LOG; STAMP_WRITEFAIL fails the write),
// gotest (STAMP_GOTESTFAIL fails it), go vet (logs VET=1), go list, and
// scripts/go-shards.sh (STAMP_TESTFAIL fails; STAMP_COVER sets coverage;
// STAMP_EMPTYCOVER prints nothing). MIDRUN_SWAP_DOCS swaps the checkout
// to docs-only during check; MIDRUN edits run in -list. SLOW_TEST sleeps.
const fakeTier2Go = `#!/bin/bash
set -eu
case "${1:-} ${2:-}" in
  "env GOOS") echo linux; exit 0 ;;
  "env GOARCH") echo amd64; exit 0 ;;
  "env GOVERSION") echo go1.27.5; exit 0 ;;
esac
if [ "${1:-}" = "run" ]; then
  case " $* " in
    *" tier2-stamp check "*)
      if [ -n "${MIDRUN_SWAP_DOCS:-}" ] &&
        [ ! -f "$REPO_DIR/docs/swapped.md" ]; then
        if [ "$MIDRUN_SWAP_DOCS" = "swapref" ]; then
          git -C "$REPO_DIR" reset -q --hard HEAD~1
        else
          git -C "$REPO_DIR" reset -q --hard HEAD
        fi
        mkdir -p "$REPO_DIR/docs"
        printf '# swap\n' > "$REPO_DIR/docs/swapped.md"
        git -C "$REPO_DIR" add docs/swapped.md
        if [ "$MIDRUN_SWAP_DOCS" = "swapref" ]; then
          git -C "$REPO_DIR" commit -q -m "swap docs"
        fi
      fi
      if [ -n "${STAMP_TREE:-}" ]; then
        case " $* " in
          *" check ${STAMP_TREE} "*) ;;
          *) echo "Tier 2 runs in full: no Tier 2 stamp for this tree." >&2
             exit 1 ;;
        esac
      fi
      if [ -n "${STAMP_CHKFAIL:-}" ]; then echo "98.0"; exit 1; fi
      if [ -n "${STAMP_NOISE:-}" ]; then
        echo "tier2-stamp: no stamp" >&2
        echo "exit status 1" >&2; exit 1
      fi
      [ -n "${STAMP_OUT:-}" ] || exit 1
      echo "$STAMP_OUT"; exit 0 ;;
    *" tier2-stamp write "*)
      [ -z "${STAMP_WRITEFAIL:-}" ] || exit 1
      echo "$*" >> "$STAMP_LOG"; exit 0 ;;
    *" gotest "*)
      if [ -n "${ENV_LOG:-}" ]; then
        printf 'GOTEST_ARGS=%s\n' "$*" >> "$ENV_LOG"
      fi
      [ -z "${STAMP_GOTESTFAIL:-}" ] || exit 1; exit 0 ;;
  esac
  exit 0
fi
if [ "${1:-}" = "vet" ]; then
  [ -z "${ENV_LOG:-}" ] || printf 'VET=1\n' >> "$ENV_LOG"
  exit 0
fi
if [ "${1:-}" = "list" ]; then echo example.com/x; exit 0; fi
if [ "${1:-}" = "test" ]; then
  list=""
  for a in "$@"; do
    case "$a" in
      -list) list=1 ;;
      -coverprofile=*) printf 'mode: set\n' > "${a#-coverprofile=}" ;;
    esac
  done
  if [ -n "$list" ]; then
    printf 'TMPDIR=%s\nGOTMPDIR=%s\nGIT_CEILING_DIRECTORIES=%s\n' \
      "${TMPDIR:-}" "${GOTMPDIR:-}" \
      "${GIT_CEILING_DIRECTORIES:-}" >> "$ENV_LOG"
    printf 'TMP=%s\nTEMP=%s\nRUN_DIR=%s\nRUN_TREE=%s\n' "${TMP:-}" \
      "${TEMP:-}" "$(pwd)" "$(git write-tree)" >> "$ENV_LOG"
  fi
  if [ -n "$list" ] && [ -n "${MIDRUN_RESTORE:-}" ]; then
    cp "$REPO_DIR/main.go" "$REPO_DIR/main.go.keep"
    printf 'package main\n\nfunc edited() {}\n' > "$REPO_DIR/main.go"
    printf 'SEEN=%s\n' "$(tr '\n' ' ' < main.go)" >> "$ENV_LOG"
    mv "$REPO_DIR/main.go.keep" "$REPO_DIR/main.go"
  fi
  [ -n "$list" ] || [ -z "${SLOW_TEST:-}" ] || sleep "$SLOW_TEST"
  case "${TMPDIR:-}" in
    */.cache/tmp) ;;
    *) echo "bad TMPDIR: ${TMPDIR:-}" >&2; exit 99 ;;
  esac
  case "${GOTMPDIR:-}" in
    */.cache/tmp|*\\.cache\\tmp) ;;
    *) echo "bad GOTMPDIR: ${GOTMPDIR:-}" >&2; exit 99 ;;
  esac
  if [ -n "$list" ]; then
    printf 'TestA\nok\n'
  fi
  if [ -n "$list" ] && [ -n "${MIDRUN_EDIT:-}" ]; then
    printf 'package main\n\nfunc edited() {}\n' > "$REPO_DIR/main.go"
  fi
  if [ -n "$list" ] && [ -n "${MIDRUN_STAGE:-}" ]; then
    printf 'package main\n\nfunc staged() {}\n' > "$REPO_DIR/main.go"
    git -C "$REPO_DIR" add main.go
  fi
  [ -n "$list" ] && exit 0
  printf '{"Action":"pass","Package":"example.com/x","Test":"TestA"}\n'
  [ -z "${STAMP_TESTFAIL:-}" ] || exit 1
  exit 0
fi
if [ "${1:-}" = "tool" ] && [ "${2:-}" = "cover" ]; then
  [ -z "${STAMP_EMPTYCOVER:-}" ] || exit 0
  c="${STAMP_COVER:-98.0}"
  printf 'example.com/x/main.go:1:\tmain\t%s%%\n' "$c"
  printf 'total:\t\t\t\t\t(statements)\t%s%%\n' "$c"
  exit 0
fi
exit 0
`

// newTier2Repo initializes a clean temporary Git repository with a fake
// go binary in bin/ and returns the repo path and fake go env log path.
func newTier2Repo(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "repo")
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(fakeTier2Go),
		0o700); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, ".gitignore", "/.cache\n")
	writeAt(t, dir, "go.mod", "module example.com/x\n\ngo 1.27.0\n")
	writeAt(t, dir, "main.go", "package main\n\nfunc main() {}\n")
	shards := readRepoFile(t, "scripts/go-shards.sh")
	writeAt(t, dir, "scripts/go-shards.sh", string(shards))
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "config", "core.autocrlf", "false")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "init")
	return dir, filepath.Join(root, "env.log")
}

// runTier2WithArgs executes scripts/tier2.sh inside dir with CLI args
// and extra env using the fake go binary first on PATH.
func runTier2WithArgs(t *testing.T, dir, envLog string, args []string,
	extra ...string) (string, int) {
	t.Helper()
	bin := filepath.Join(filepath.Dir(dir), "bin")
	script := repoScript(t, "tier2.sh")
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return strings.HasPrefix(k, "GIT_") ||
			strings.HasPrefix(k, "MIDRUN_") ||
			k == "TMPDIR" || k == "TMP" || k == "TEMP" ||
			k == "GOTMPDIR" || k == "ENV_LOG" || k == "REPO_DIR" ||
			k == "SLOW_TEST" || strings.HasPrefix(k, "TIER2_") ||
			strings.HasPrefix(k, "STAMP_")
	})
	env = append(env, "PATH="+bin+string(os.PathListSeparator)+
		os.Getenv("PATH"), "ENV_LOG="+envLog, "REPO_DIR="+dir,
		"STAMP_LOG="+filepath.Join(filepath.Dir(dir), "stamp.log"))
	env = append(env, extra...)
	// Parallel Windows Git Bash shards contend on process creation; 3m
	// prevents spurious timeouts while still bounding a hung script.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t),
		append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = env
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("tier2.sh %v: %v", args, err)
	}
	return string(out), code
}

// runTier2Script executes scripts/tier2.sh inside dir with the fake go
// binary first on PATH and returns the combined output and exit code.
func runTier2Script(t *testing.T, dir, envLog string,
	extra ...string) (string, int) {
	t.Helper()
	return runTier2WithArgs(t, dir, envLog, nil, extra...)
}

// gitTreeHash returns the current index tree hash for dir.
func gitTreeHash(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "write-tree").Output()
	if err != nil {
		t.Fatalf("git write-tree: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// TestTier2TreeCleanAndTmp verifies Tier 2 passes on a clean repo,
// labels its output with the index tree hash, and directs temp dirs
// into .cache/tmp (TC-140).
func TestTier2TreeCleanAndTmp(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	tree := gitTreeHash(t, dir)
	out, code := runTier2Script(t, dir, envLog)
	if code != 0 {
		t.Fatalf("clean repo: exit %d\n%s", code, out)
	}
	for _, want := range []string{
		"Tier 2 tree: " + tree,
		"Tier 2 passed with 98.0% coverage for tree " + tree + ".",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in output:\n%s", want, out)
		}
	}
	seen := readTier2Env(t, envLog)
	for _, key := range []string{"TMPDIR", "GOTMPDIR"} {
		if !strings.HasSuffix(seen[key], "/.cache/tmp") {
			t.Errorf("%s=%q does not end with /.cache/tmp", key, seen[key])
		}
	}
	ceil := seen["GIT_CEILING_DIRECTORIES"]
	if !strings.HasSuffix(ceil, "/.cache") {
		t.Errorf("GIT_CEILING_DIRECTORIES=%q does not end with /.cache",
			ceil)
	}
}

// TestTier2TreeDirtyWorktree verifies Tier 2 allows unrelated unstaged
// edits and untracked .go files by testing only the frozen tree, while
// still refusing hidden index flags (TC-140, REQ-00-114).
func TestTier2TreeDirtyWorktree(t *testing.T) {
	t.Parallel()
	dir1, log1 := newTier2Repo(t)
	tree1 := gitTreeHash(t, dir1)
	writeAt(t, dir1, "main.go", "package main\n\nfunc dirty() {}\n")
	out, code := runTier2Script(t, dir1, log1)
	if code != 0 || !strings.Contains(out, "Tier 2 tree: "+tree1) {
		t.Fatalf("unstaged edit: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, log1); seen["RUN_TREE"] != tree1 {
		t.Fatalf("unstaged edit: RUN_TREE=%q, want %q",
			seen["RUN_TREE"], tree1)
	}

	dir2, log2 := newTier2Repo(t)
	tree2 := gitTreeHash(t, dir2)
	writeAt(t, dir2, "extra.go", "package main\n")
	out, code = runTier2Script(t, dir2, log2)
	if code != 0 || !strings.Contains(out, "Tier 2 tree: "+tree2) {
		t.Fatalf("untracked .go: exit %d\n%s", code, out)
	}
	if seen := readTier2Env(t, log2); seen["RUN_TREE"] != tree2 {
		t.Fatalf("untracked .go: RUN_TREE=%q, want %q",
			seen["RUN_TREE"], tree2)
	}

	dir3, log3 := newTier2Repo(t)
	runGit(t, dir3, "update-index", "--assume-unchanged", "main.go")
	out, code = runTier2Script(t, dir3, log3)
	if code == 0 || !strings.Contains(out, "hidden index flags") ||
		!strings.Contains(out, "main.go") {
		t.Fatalf("assume-unchanged: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(log3); err == nil {
		t.Fatal("go test must not run when hidden index flags exist")
	}
}

// TestTier2TreeMidRunChange verifies an unstaged mid-run edit still
// passes on the frozen export, while a mid-run stage fails and writes
// no stamp (TC-140, TC-221).
func TestTier2TreeMidRunChange(t *testing.T) {
	t.Parallel()
	dir1, log1 := newTier2Repo(t)
	tree1 := gitTreeHash(t, dir1)
	out, code := runTier2Script(t, dir1, log1, "MIDRUN_EDIT=1")
	if code != 0 || !strings.Contains(out, "for tree "+tree1+".") {
		t.Fatalf("mid-run edit: exit %d\n%s", code, out)
	}

	dir2, log2 := newTier2Repo(t)
	out, code = runTier2Script(t, dir2, log2, "MIDRUN_STAGE=1")
	if code == 0 || !strings.Contains(out, "tree changed during Tier 2") {
		t.Fatalf("mid-run git add: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, dir2)
}

// TestTier2StampSkipsAndWrites checks the signed Tier 2 stamp: a
// valid stamp for the tree ends Tier 2 at once with no test run, a
// junk answer runs it in full, and a full pass writes the stamp for
// the tree, coverage, and Go context (TC-221, REQ-00-132).
func TestTier2StampSkipsAndWrites(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	tree := gitTreeHash(t, dir)
	out, code := runTier2Script(t, dir, envLog, "STAMP_OUT=97.5")
	want := "Tier 2 passed with 97.5% coverage for tree " + tree +
		" (signed stamp"
	if code != 0 || !strings.Contains(out, want) {
		t.Fatalf("stamped tree: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(envLog); err == nil {
		t.Fatal("a stamped tree must not run go test")
	}
	out, code = runTier2Script(t, dir, envLog, "STAMP_OUT=x")
	if code != 0 || strings.Contains(out, "signed stamp") ||
		strings.Contains(out, "below the floor") {
		t.Fatalf("a junk stamp answer must run Tier 2: exit %d\n%s",
			code, out)
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatal("a junk stamp answer must run go test")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dir),
		"stamp.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "tier2-stamp write "+tree+
		" 98.0 linux-amd64-go1.27.5") {
		t.Fatalf("the full pass must write the stamp: %q", raw)
	}
}
