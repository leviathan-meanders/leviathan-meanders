// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const dupCloseCall = "issue close 42 --repo o/r --comment " +
	"Duplicate of #41 (created concurrently)."
const unlabelCall = "issue edit 42 --repo o/r --remove-label review"

const fakeGhSyncScript = `#!/bin/bash
printf '%s\n' "$*" >> "$CALLS"
case "$1 ${2:-}" in
  "auth status") exit 0 ;;
  "repo view") printf 'o/r\n'; exit 0 ;;
  "label create") exit 0 ;;
  "issue list")
    if [ -n "${READY_FILE:-}" ]; then
      printf '%s %s\n' "$PPID" "$$" > "${READY_FILE}.part"
      mv "${READY_FILE}.part" "$READY_FILE"
      exec sleep 30
    fi
    if [ ! -f "$LIST_SEEN" ]; then
      : > "$LIST_SEEN"
      if [ -n "${FIRST_LIST:-}" ]; then printf '%b' "$FIRST_LIST"; fi
      exit 0
    fi
    if [ "${FAIL_SECOND_LIST:-0}" = "1" ]; then exit 1; fi
    printf '%b' "$LIST_SECOND"; exit 0 ;;
  "issue create")
    if [ -n "${FAIL_CREATE:-}" ]; then exit 1; fi
    printf '%b\n' "${CREATE_REPLY-https://github.com/o/r/issues/42}"
    exit 0 ;;
  "issue close")
    if [ "${FAIL_CLOSE:-0}" = "1" ]; then exit 1; fi
    exit 0 ;;
  "issue edit")
    if [ "${FAIL_EDIT:-0}" = "1" ]; then exit 1; fi
    exit 0 ;;
  "issue reopen")
    if [ -n "${FAIL_REOPEN:-}" ]; then exit 1; fi
    exit 0 ;;
esac
exit 1
`

const sharedSignalDriver = `set -m
sig="$1"; ready="$2"; script="$3"; shift 3
"$BASH" "$script" "$@" &
pid=$!
for _ in $(seq 1 200); do
  [ -s "$ready" ] && break
  kill -0 "$pid" 2>/dev/null || break
  sleep 0.1
done
kill -"$sig" -- -"$pid" 2>/dev/null || kill -"$sig" "$pid" 2>/dev/null || true
if [ -s "$ready" ]; then
  for p in $(cat "$ready" 2>/dev/null); do
    case "$p" in
      ""|*[!0-9]*) ;;
      *) kill -"$sig" "$p" 2>/dev/null || true ;;
    esac
  done
fi
rc=0; wait "$pid" || rc=$?; exit "$rc"
`

// runSignalDriver starts script under set -m with a bounded context,
// waits for readyFile, sends sig to the job group and any numeric
// PIDs written in readyFile, and returns combined output and exit code.
func runSignalDriver(t *testing.T, dir, script, sig, readyFile,
	stdin string, args, env []string) (string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(),
		2*time.Minute)
	defer cancel()
	argv := []string{
		"-c", sharedSignalDriver, "driver",
		sig, filepath.ToSlash(readyFile), filepath.ToSlash(script),
	}
	argv = append(argv, args...)
	cmd := exec.CommandContext(ctx, gitBash(t), argv...)
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(), env...)
	cmd.WaitDelay = waitDelay
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("%s exec: %v: %s", sig, err, out)
	}
	return string(out), exitErr.ExitCode()
}

// newReviewSyncEnv builds a temp repo with pinned scripts/gate.sh, fake
// gh, and (when withOrigin is true) a sha256 origin remote and stub go.
func newReviewSyncEnv(
	t *testing.T, withOrigin bool,
) (repo, binDir string, sha string) {
	t.Helper()
	parent := t.TempDir()
	repo = filepath.Join(parent, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if withOrigin {
		runGit(t, repo, "init", "--object-format=sha256", "-q")
	} else {
		runGit(t, repo, "init", "-q")
	}
	writeAt(t, repo, "scripts/gate.sh", "#!/usr/bin/env bash\nexit 0\n")
	runGit(t, repo, "add", "scripts/gate.sh")
	writePins(t, repo, "scripts/gate.sh")
	binDir = filepath.Join(parent, "bin")
	writeAt(t, parent, "bin/gh", fakeGhSyncScript)
	if !withOrigin {
		return repo, binDir, ""
	}
	origin := filepath.Join(parent, "origin.git")
	if err := os.MkdirAll(origin, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, origin, "init", "--bare", "--object-format=sha256", "-q")
	runGit(t, repo, "symbolic-ref", "HEAD", "refs/heads/main")
	runGit(t, repo, "config", "user.email", "t@example.invalid")
	runGit(t, repo, "config", "user.name", "t")
	runGit(t, repo, "config", "core.autocrlf", "false")
	runGit(t, repo, "config", "commit.gpgsign", "false")
	runGit(t, repo, "commit", "-q", "-m", "init")
	runGit(t, repo, "remote", "add", "origin", "../origin.git")
	runGit(t, repo, "push", "-q", "origin", "main")
	sha = strings.TrimSpace(gitOut(t, repo, "rev-parse", "HEAD"))
	goStub := "#!/bin/bash\n" +
		"printf '%s %s: TestOk (0.00s)\\n' '---' 'PASS'\n"
	writeAt(t, parent, "bin/go", goStub)
	return repo, binDir, sha
}

// runReviewSyncCase runs review-sync.sh in a fresh pinned repo and
// returns the repo path, logged gh calls, combined output, and exit code.
func runReviewSyncCase(
	t *testing.T, withOrigin bool,
	input, listSecond string, extraEnv ...string,
) (repo, calls, out string, code int) {
	t.Helper()
	repo, binDir, sha := newReviewSyncEnv(t, withOrigin)
	if sha != "" {
		input = strings.ReplaceAll(input, "<SHA>", sha)
	}
	parent := filepath.Dir(repo)
	callsFile := filepath.Join(parent, "calls.txt")
	seenFile := filepath.Join(parent, "list.seen")
	ctx, cancel := context.WithTimeout(context.Background(),
		2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t),
		repoScript(t, "review-sync.sh"))
	cmd.Dir = repo
	cmd.Stdin = strings.NewReader(input)
	cmd.WaitDelay = waitDelay
	escaped := strings.ReplaceAll(listSecond, "\n", `\n`)
	pathEnv := binDir + string(os.PathListSeparator) + os.Getenv("PATH")
	cmd.Env = append(os.Environ(),
		"PATH="+pathEnv,
		"CALLS="+filepath.ToSlash(callsFile),
		"LIST_SEEN="+filepath.ToSlash(seenFile),
		"LIST_SECOND="+escaped,
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("review-sync exec: %v: %s", err, outBytes)
		}
		code = exitErr.ExitCode()
	}
	callsBytes, rerr := os.ReadFile(callsFile)
	if rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
		t.Fatalf("read calls: %v", rerr)
	}
	return repo, string(callsBytes), string(outBytes), code
}

// assertCalls checks that every expected gh invocation appears in calls.
func assertCalls(t *testing.T, name, calls string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(calls, w) {
			t.Errorf("%s missing %q in:\n%s", name, w, calls)
		}
	}
}

// TC-281, E-189, REQ-00-119: concurrent issue creation keeps the lowest
// issue number, closes and unlabels the duplicate, updates the winner,
// and fails closed if any dedup step fails.
func TestReviewSyncConcurrentDuplicateIssueDedup(t *testing.T) {
	t.Parallel()
	in := "F1|high|open|Title|Body||\n"
	_, calls, out, code := runReviewSyncCase(
		t, false, in, "41 OPEN\n42 OPEN\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=41\n") {
		t.Fatalf("open winner exit=%d out=%s", code, out)
	}
	assertCalls(t, "open winner", calls, dupCloseCall, unlabelCall,
		"issue edit 41 --repo o/r")
	if strings.Contains(calls, "issue reopen 41") {
		t.Errorf("open winner must not reopen #41:\n%s", calls)
	}

	_, calls, out, code = runReviewSyncCase(
		t, false, in, "41 CLOSED\n42 OPEN\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=41\n") {
		t.Fatalf("closed winner exit=%d out=%s", code, out)
	}
	assertCalls(t, "closed winner", calls, dupCloseCall, unlabelCall,
		"issue edit 41 --repo o/r", "issue reopen 41 --repo o/r")

	_, calls, out, code = runReviewSyncCase(
		t, false, in, "42 OPEN\n43 OPEN\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=42\n") {
		t.Fatalf("lowest winner exit=%d out=%s", code, out)
	}
	if strings.Contains(calls, "issue close") {
		t.Errorf("lowest winner must not close:\n%s", calls)
	}

	for _, flag := range []string{
		"FAIL_SECOND_LIST=1", "FAIL_CLOSE=1", "FAIL_EDIT=1",
	} {
		_, _, out, code = runReviewSyncCase(
			t, false, in, "41 OPEN\n42 OPEN\n", flag,
		)
		if code == 0 {
			t.Errorf("%s must fail, got exit 0 out=%s", flag, out)
		}
	}
}

// TC-281, E-189, REQ-00-119: bad issue create URLs fail closed without
// closing any issue, normalized URLs succeed, and verified findings
// close the winning issue.
func TestReviewSyncVerifiedAndBadURL(t *testing.T) {
	t.Parallel()
	openIn := "F1|high|open|Title|Body||\n"
	for _, env := range []string{
		"CREATE_REPLY=",
		"CREATE_REPLY=https://github.com/o/r/issues/notanumber",
		"CREATE_REPLY=https://github.com/o/r/issues/42" +
			"\\nwarning: stray",
	} {
		_, calls, out, code := runReviewSyncCase(
			t, false, openIn, "42 OPEN\n", env,
		)
		if code == 0 || !strings.Contains(out, "REVIEW FAIL") {
			t.Errorf("%s exit=%d want fail; out=%s", env, code, out)
		}
		if strings.Contains(calls, "issue close") {
			t.Errorf("%s must not close any issue:\n%s", env, calls)
		}
	}
	for _, env := range []string{
		"CREATE_REPLY=https://github.com/o/r/issues/42/",
		"CREATE_REPLY=https://github.com/o/r/issues/42\\r\\n",
		"CREATE_REPLY=https://github.com/o/r/issues/42\\n\\n",
	} {
		_, _, out, code := runReviewSyncCase(
			t, false, openIn, "42 OPEN\n", env,
		)
		if code != 0 || !strings.Contains(out, "F1 issue=42\n") {
			t.Errorf("%s exit=%d want F1 issue=42; out=%s",
				env, code, out)
		}
	}
	verIn := "F1|high|verified|Title|Body|<SHA>|TestOk\n"
	_, calls, out, code := runReviewSyncCase(
		t, true, verIn, "42 OPEN\n43 OPEN\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=42\n") {
		t.Fatalf("verified lowest exit=%d out=%s", code, out)
	}
	assertCalls(t, "verified lowest", calls, "issue close 42 --repo o/r")
	_, calls, out, code = runReviewSyncCase(
		t, true, verIn, "41 OPEN\n42 OPEN\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=41\n") {
		t.Fatalf("verified concurrent exit=%d out=%s", code, out)
	}
	assertCalls(t, "verified concurrent", calls, dupCloseCall,
		unlabelCall, "issue edit 41 --repo o/r",
		"issue close 41 --repo o/r")
	_, _, out, code = runReviewSyncCase(
		t, true, verIn, "42 OPEN\n43 OPEN\n", "FAIL_CLOSE=1",
	)
	if code == 0 {
		t.Errorf("verified FAIL_CLOSE exit=0 out=%s", out)
	}
}

// TC-281, E-189, REQ-00-119: INT, TERM, and HUP exit with 130, 143, and
// 129 and remove all review-sync temp folders under .cache/tmp.
func TestReviewSyncSignalCleanup(t *testing.T) {
	t.Parallel()
	const input = "F1|high|open|Title|Body||\n"
	for _, c := range signalExitCases {
		repo, binDir, _ := newReviewSyncEnv(t, false)
		parent := filepath.Dir(repo)
		callsFile := filepath.Join(parent, "calls.txt")
		ready := filepath.Join(parent, "ready.txt")
		pathEnv := binDir + string(os.PathListSeparator) +
			os.Getenv("PATH")
		env := []string{
			"PATH=" + pathEnv,
			"CALLS=" + filepath.ToSlash(callsFile),
			"READY_FILE=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, repo, repoScript(t, "review-sync.sh"),
			c.sig, ready, input, nil, env,
		)
		if code != c.want {
			t.Fatalf("%s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		cacheDir := filepath.Join(repo, ".cache", "tmp")
		assertNoGlobMatches(t, "review-sync "+c.sig, cacheDir,
			"review-sync.*")
	}
}

// TC-281, E-189, REQ-00-119: an existing issue is edited in place without
// creating a duplicate, and update or create failures exit non-zero.
func TestReviewSyncExistingAndUpdateFailures(t *testing.T) {
	t.Parallel()
	openIn := "F1|high|open|Title|Body||\n"
	verIn := "F1|high|verified|Title|Body|<SHA>|TestOk\n"
	_, calls, out, code := runReviewSyncCase(
		t, false, openIn, "", "FIRST_LIST=41 OPEN\\n",
	)
	if code != 0 || !strings.Contains(out, "F1 issue=41\n") {
		t.Fatalf("existing open exit=%d out=%s", code, out)
	}
	assertCalls(t, "existing open", calls, "issue edit 41 --repo o/r")
	if strings.Contains(calls, "issue create") {
		t.Errorf("existing open must not create:\n%s", calls)
	}
	for _, c := range []struct {
		name, in, want string
		origin         bool
		env            []string
	}{
		{"edit", openIn, "issue edit 41 --repo o/r", false,
			[]string{"FIRST_LIST=41 OPEN\\n", "FAIL_EDIT=1"}},
		{"close", verIn, "issue close 41 --repo o/r", true,
			[]string{"FIRST_LIST=41 OPEN\\n", "FAIL_CLOSE=1"}},
		{"reopen", openIn, "issue reopen 41 --repo o/r", false,
			[]string{"FIRST_LIST=41 CLOSED\\n", "FAIL_REOPEN=1"}},
		{"create", openIn, "issue create --repo o/r", false,
			[]string{"FAIL_CREATE=1"}},
	} {
		_, calls, out, code = runReviewSyncCase(
			t, c.origin, c.in, "", c.env...)
		if code == 0 {
			t.Errorf("%s exit=0 out=%s", c.name, out)
		}
		assertCalls(t, c.name, calls, c.want)
	}
}
