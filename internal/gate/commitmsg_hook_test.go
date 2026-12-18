// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const hookSleepGate = "#!/bin/bash\n" +
	"printf '%s %s\\n' \"$PPID\" \"$$\" > \"${READY}.part\"\n" +
	"mv \"${READY}.part\" \"$READY\"\n" +
	"exec sleep 30\n"

const fakePinGit = "#!/bin/bash\n" +
	"for a in \"$@\"; do\n" +
	"  if [ \"$a\" = \"ls-files\" ]; then\n" +
	"    printf '%s\\n' \"$$\" > \"${READY}.part\"\n" +
	"    mv \"${READY}.part\" \"$READY\"\n" +
	"    exec sleep 30\n" +
	"  fi\n" +
	"done\n" +
	"exec \"$REAL_GIT\" \"$@\"\n"

const fakeSleepBinBody = "#!/bin/bash\n" +
	"printf '%s\\n' \"$$\" > \"${READY}.part\"\n" +
	"mv \"${READY}.part\" \"$READY\"\n" +
	"exec sleep 30\n"

type signalExitCase struct {
	sig  string
	want int
}

var signalExitCases = []signalExitCase{
	{"INT", 130}, {"TERM", 143}, {"HUP", 129},
}

// The freeze step keeps its own 70 s limit after the message check
// passes (REQ-00-147, TC-249).
func TestCommitMsgHookFreezeTimeout(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	head := "#!/bin/bash\nif [ \"${1:-}\" = \"--version\" ]; then\n" +
		"  echo 'timeout (GNU coreutils) 9.4'\n  exit 0\nfi\n" +
		"if [ \"${5:-}\" = commit-msg ]; then exit 0; fi\nexit "
	for _, rc := range []string{"124", "137"} {
		out, got := runHook(t, dir, "commit-msg",
			[]string{messageFile(t, "x\n")}, "",
			"PATH="+fakeTimeoutPATH(t, head+rc+"\n"))
		if got != 1 || !strings.Contains(out, "longer than 70") {
			t.Fatalf("freeze timeout %s: %d %s", rc, got, out)
		}
	}
}

func assertNoGlobMatches(t *testing.T, label, dir, pattern string) {
	t.Helper()
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("%s missing %s: %v", label, dir, err)
	}
	left, err := filepath.Glob(filepath.Join(dir, pattern))
	if err != nil {
		t.Fatalf("%s glob %s: %v", label, pattern, err)
	}
	if len(left) != 0 {
		t.Fatalf("%s left temp files: %v", label, left)
	}
}

func fakeSleepBin(t *testing.T, parent, name string) string {
	t.Helper()
	binDir := filepath.Join(parent, "bin")
	writeExec(t, filepath.Join(binDir, name), fakeSleepBinBody)
	return "PATH=" + binDir + string(os.PathListSeparator) +
		os.Getenv("PATH")
}

func prepPinnedGateRepo(t *testing.T, gateBody string) string {
	t.Helper()
	dir := baseRepo(t)
	writeAt(t, dir, "go.mod", "module example.com/t\n")
	writeAt(t, dir, "cmd/lm-gate/main.go",
		"package main\nfunc main(){}\n")
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	writeAt(t, dir, "scripts/gate.sh", gateBody)
	files := []string{
		"go.mod", "cmd/lm-gate/main.go",
		"internal/gate/a.go", "scripts/gate.sh",
	}
	runGit(t, dir, append([]string{"add"}, files...)...)
	writePins(t, dir, files...)
	return dir
}

func testCommitMsgSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "hooks/commit-msg.sh")
	for _, c := range signalExitCases {
		dir := commitMsgRepo(t, hookSleepGate)
		ready := filepath.Join(filepath.Dir(dir), "ready-"+c.sig)
		tmpDir := filepath.Join(dir, ".cache", "tmp")
		env := []string{
			"TMPDIR=" + filepath.ToSlash(tmpDir),
			"READY=" + filepath.ToSlash(ready),
		}
		args := []string{filepath.ToSlash(messageFile(t, "x\n"))}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", args, env,
		)
		if code != c.want {
			t.Fatalf("commit-msg %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "commit-msg "+c.sig, tmpDir, "lm-gate.*")
	}
}

func testPostCommitSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "hooks/post-commit.sh")
	for _, c := range signalExitCases {
		dir := baseRepo(t)
		origin := filepath.Join(filepath.Dir(dir), "origin.git")
		if err := os.MkdirAll(origin, 0o755); err != nil {
			t.Fatal(err)
		}
		runGit(t, origin, "init", "--bare", "-q")
		runGit(t, dir, "remote", "add", "origin",
			filepath.ToSlash(origin))
		writeAt(t, dir, "scripts/gate.sh", hookSleepGate)
		runGit(t, dir, "add", "scripts/gate.sh")
		runGit(t, dir, "commit", "-q", "-m", "gate")
		writePins(t, dir, "scripts/gate.sh")
		ready := filepath.Join(filepath.Dir(dir), "ready-"+c.sig)
		tmpDir := filepath.Join(dir, ".cache", "tmp")
		env := []string{
			"TMPDIR=" + filepath.ToSlash(tmpDir),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("post-commit %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "post-commit "+c.sig, tmpDir, "lm-gate.*")
	}
}

func testPrePushSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "hooks/pre-push.sh")
	args := []string{"origin", "https://example.invalid/o/r.git"}
	for _, c := range signalExitCases {
		dir := baseRepo(t)
		writeAt(t, dir, ".gitignore", ".cache/\n")
		writeAt(t, dir, "scripts/gate.sh", hookSleepGate)
		writeAt(t, dir, "scripts/tier2.sh", "#!/usr/bin/env bash\nexit 0\n")
		writeAt(t, dir, "scripts/watch-run.sh",
			"#!/usr/bin/env bash\nexit 0\n")
		runGit(t, dir, "add", ".gitignore", "scripts")
		runGit(t, dir, "commit", "-q", "-m", "scripts")
		writePins(t, dir, "scripts/gate.sh", "scripts/tier2.sh",
			"scripts/watch-run.sh")
		head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
		zero := strings.Repeat("0", len(head))
		refs := "refs/heads/main " + head +
			" refs/heads/main " + zero + "\n"
		ready := filepath.Join(filepath.Dir(dir), "ready-"+c.sig)
		tmpDir := filepath.Join(dir, ".cache", "tmp")
		env := []string{
			"TMPDIR=" + filepath.ToSlash(tmpDir),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, refs, args, env,
		)
		if code != c.want {
			t.Fatalf("pre-push %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "pre-push "+c.sig, tmpDir, "lm-*")
	}
}

func testPinGateSignal(t *testing.T) {
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("find git: %v", err)
	}
	script := repoScript(t, "pin-gate.sh")
	for _, c := range signalExitCases {
		dir := baseRepo(t)
		writeAt(t, dir, "staged.txt", "ok\n")
		runGit(t, dir, "add", "staged.txt")
		parent := filepath.Dir(dir)
		writeAt(t, parent, "bin/git", fakePinGit)
		ready := filepath.Join(parent, "ready-"+c.sig)
		pathEnv := filepath.Join(parent, "bin") +
			string(os.PathListSeparator) + os.Getenv("PATH")
		env := []string{
			"PATH=" + pathEnv,
			"REAL_GIT=" + filepath.ToSlash(realGit),
			"READY=" + filepath.ToSlash(ready),
			"PIN_ACTOR=agent",
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("pin-gate %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "pin-gate "+c.sig,
			filepath.Join(vaultPath(dir), "policy"), ".*")
	}
}

func testPreCommitSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "hooks/pre-commit.sh")
	for _, c := range signalExitCases {
		dir := prepPinnedGateRepo(t, hookSleepGate)
		ready := filepath.Join(filepath.Dir(dir), "ready-"+c.sig)
		tmpDir := filepath.Join(dir, ".cache", "tmp")
		env := []string{
			"TMPDIR=" + filepath.ToSlash(tmpDir),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("pre-commit %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "pre-commit "+c.sig, tmpDir, "lm-*")
	}
}

func testStubsSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "hooks/stubs.sh")
	args := []string{".cache/tools/lefthook", strings.Repeat("a", 64)}
	for _, c := range signalExitCases {
		dir := baseRepo(t)
		parent := filepath.Dir(dir)
		ready := filepath.Join(parent, "ready-"+c.sig)
		env := []string{
			fakeSleepBin(t, parent, "chmod"),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", args, env,
		)
		if code != c.want {
			t.Fatalf("stubs %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "stubs "+c.sig,
			filepath.Join(dir, ".git", "hooks"), ".pre-commit.*")
	}
}

func testGateSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "gate.sh")
	body, err := os.ReadFile(script)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range signalExitCases {
		dir := prepPinnedGateRepo(t, string(body))
		parent := filepath.Dir(dir)
		ready := filepath.Join(parent, "ready-"+c.sig)
		env := []string{
			fakeSleepBin(t, parent, "go"),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("gate %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		cacheDir := filepath.Join(dir, ".cache")
		assertNoGlobMatches(t, "gate-snap "+c.sig, cacheDir, "gate-src.*")
		assertNoGlobMatches(t, "gate-tmp "+c.sig,
			filepath.Join(cacheDir, "tmp"), "lm-*")
	}
}

func testCICheckSignal(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "ci-check.sh")
	for _, c := range signalExitCases {
		dir := baseRepo(t)
		parent := filepath.Dir(dir)
		ready := filepath.Join(parent, "ready-"+c.sig)
		env := []string{
			fakeSleepBin(t, parent, "go"),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", nil, env,
		)
		if code != c.want {
			t.Fatalf("ci-check %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoGlobMatches(t, "ci-check "+c.sig,
			filepath.Join(dir, ".cache"), "gate-ci.*")
	}
}

// INT, TERM, and HUP exit 130, 143, and 129 and remove all temp files
// created by the hook scripts, pin-gate.sh, gate.sh, and ci-check.sh:
// TC-249, TC-102, TC-64, TC-118, TC-112, TC-196, TC-65, TC-40
// (REQ-00-147, REQ-00-096, REQ-00-073, REQ-00-106, REQ-00-103,
// REQ-00-123, REQ-00-074, REQ-00-004).
func TestHookAndPinScriptsSignalCleanup(t *testing.T) {
	t.Parallel()
	t.Run("commit-msg", testCommitMsgSignal)
	t.Run("post-commit", testPostCommitSignal)
	t.Run("pre-push", testPrePushSignal)
	t.Run("pin-gate", testPinGateSignal)
	t.Run("pre-commit", testPreCommitSignal)
	t.Run("stubs", testStubsSignal)
	t.Run("gate", testGateSignal)
	t.Run("ci-check", testCICheckSignal)
}
