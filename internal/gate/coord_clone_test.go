// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

// cloneHooksStub is the stand-in for scripts/hooks/install.sh in the
// test origin: it leaves a marker in the linked .cache of the folder
// it runs in, so the clone's tree stays clean.
const cloneHooksStub = "#!/bin/bash\n" +
	"echo installed > .cache/hooks-installed\n"

// cloneGoStub is the stand-in for the go command: it logs its
// arguments and Go settings, writes the -o file, optionally waits for
// a signal when READY is set, and fails when GO_STUB_FAIL is set.
const cloneGoStub = `#!/bin/bash
echo "go $* GOPROXY=$GOPROXY GOFLAGS=$GOFLAGS GOCACHE=$GOCACHE" \
  >> "$GO_STUB_LOG"
while [ $# -gt 0 ]; do
  if [ "$1" = -o ]; then
    mkdir -p "$(dirname "$2")" && echo bin > "$2"
  fi
  shift
done
# Needed because fakeSleepBin does not write the -o target required to
# test per-PID staging cleanup.
if [ -n "${READY:-}" ]; then
  printf '%s\n' "$$" > "${READY}.part"
  mv "${READY}.part" "$READY"
  exec sleep 30
fi
if [ -n "${GO_STUB_FAIL:-}" ]; then
  echo "stub build error" >&2
  exit 1
fi
`

// goStubEnv puts the go stand-in first on PATH and returns the
// environment entries and the stand-in's log file.
func goStubEnv(t *testing.T) ([]string, string) {
	t.Helper()
	dir := t.TempDir()
	stub := filepath.Join(dir, "go")
	writeFile(t, stub, cloneGoStub)
	if err := os.Chmod(stub, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "go.log")
	path := dir + string(filepath.ListSeparator) + os.Getenv("PATH")
	return []string{"PATH=" + path, "GO_STUB_LOG=" + log}, log
}

// goStubCalls counts the go stand-in's calls.
func goStubCalls(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

// cloneOrigin builds base/origin.git, a local bare repository whose
// main branch holds the hooks stand-in, the repository's real
// .gitignore, and stand-in board sources, and base/leviathan-meanders,
// a clone of it standing in for the main checkout. No network is used.
func cloneOrigin(t *testing.T) (base, main string) {
	t.Helper()
	base = t.TempDir()
	main = filepath.Join(base, "leviathan-meanders")
	t.Cleanup(func() { unlockBoard(t, main) })
	seed := filepath.Join(base, "seed")
	writeAt(t, seed, "scripts/hooks/install.sh", cloneHooksStub)
	ignore := readRepoFile(t, ".gitignore")
	writeAt(t, seed, ".gitignore", string(ignore))
	writeAt(t, seed, "internal/coord/board.go", "package coord\n")
	writeAt(t, seed, "internal/gate/a.go", "package gate\n")
	writeAt(t, seed, "cmd/lm-coord/main.go", "package main\n")
	runGit(t, seed, "init", "-q", "-b", "main")
	runGit(t, seed, "add", ".")
	runGit(t, seed, "-c", "user.name=t", "-c",
		"user.email=t@example.invalid", "commit", "-q", "-m", "seed")
	origin := filepath.Join(base, "origin.git")
	runGit(t, base, "clone", "-q", "--bare", seed, origin)
	runGit(t, base, "clone", "-q", origin, main)
	return base, main
}

// runCoordClone runs scripts/coord-clone.sh in dir with Git's own
// settings isolated, and returns the combined output and exit code.
func runCoordClone(t *testing.T, dir string, env []string,
	args ...string) (string,
	int) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	writeFile(t, empty, "")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	script := filepath.ToSlash(repoScript(t, "coord-clone.sh"))
	cmd := exec.CommandContext(ctx, gitBash(t),
		append([]string{script}, args...)...)
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, env...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("coord-clone.sh %q timed out", args)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return string(out), exit.ExitCode()
	}
	if err != nil {
		t.Fatalf("coord-clone.sh %q: %v", args, err)
	}
	return string(out), 0
}

// coord-clone.sh clones main into leviathan-meanders-AGENT, links its
// .cache to the main checkout's .cache (which the gate then accepts),
// installs the hooks, builds the board once, prints the MCP line, and
// refuses a second run on the same folder.
func TestCoordCloneMakesClone(t *testing.T) {
	base, main := cloneOrigin(t)
	env, log := goStubEnv(t)
	out, code := runCoordClone(t, main, env, "codex")
	if code != 0 || !strings.Contains(out, "COORD-CLONE OK") {
		t.Fatalf("exit %d: %s", code, out)
	}
	dest := filepath.Join(base, "leviathan-meanders-codex")
	if !watchFileExists(filepath.Join(main, ".cache"),
		"hooks-installed") {
		t.Error("the hooks stand-in did not run in the clone")
	}
	if st := gitOrFail(t, dest, "status", "--porcelain",
		"--untracked-files=all"); st != "" {
		t.Errorf("the new clone is not clean (.gitignore must "+
			"ignore the linked .cache): %q", st)
	}
	writeAt(t, dest, ".cache/probe", "x")
	if !watchFileExists(filepath.Join(main, ".cache"), "probe") {
		t.Error("the clone's .cache is not the main .cache")
	}
	r := &Report{}
	got, ok := cacheDir(dest, r)
	want := filepath.Join(main, ".cache")
	if !ok || !sameCacheName(got, want) {
		t.Errorf("gate cache %q %v, want %q: %+v", got, ok, want,
			r.Findings)
	}
	checkBoardBuilt(t, main, out, log)
	out, code = runCoordClone(t, main, env, "codex")
	if code != 1 || !strings.Contains(out, "already exists") {
		t.Errorf("a second run must refuse: exit %d: %s", code, out)
	}
	out, code = runCoordClone(t, dest, env, "gemini")
	if code != 1 || !strings.Contains(out, "not the main checkout") {
		t.Errorf("a run in a clone must refuse: exit %d: %s", code, out)
	}
	out, code = runCoordClone(t, main, env, "gemini")
	if code != 0 || len(goStubCalls(t, log)) != 1 ||
		!strings.Contains(out, "mcp --agent gemini --root ") {
		t.Errorf("a built board must not be built again: exit %d: "+
			"%s %q", code, out, goStubCalls(t, log))
	}
}

// boardName is the board program's file name in .cache/bin.
func boardName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// checkReadOnly fails unless the board program in main is there and
// read-only, so the 7-day cache prune keeps it.
func checkReadOnly(t *testing.T, main string) {
	t.Helper()
	p := filepath.Join(main, ".cache", "bin", boardName("lm-coord"))
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatalf("the board was not built: %v", err)
	}
	if fi.Mode().Perm()&0o222 != 0 {
		t.Errorf("%s is writable (%v); it must be read-only", p,
			fi.Mode())
	}
}

// checkBoardBuilt checks the one go build and the printed MCP line.
func checkBoardBuilt(t *testing.T, main, out, log string) {
	t.Helper()
	checkReadOnly(t, main)
	bin := boardName("lm-coord")
	stageRe := regexp.MustCompile(
		`/\.cache/bin/lm-coord-new\.[0-9]+` +
			regexp.QuoteMeta(boardName("")) +
			` \./cmd/lm-coord GOPROXY=off GOFLAGS= `,
	)
	calls := goStubCalls(t, log)
	if len(calls) != 1 || !strings.Contains(calls[0],
		"go build -o ") || !stageRe.MatchString(calls[0]) ||
		!strings.Contains(calls[0], "/.cache/go-build") {
		t.Errorf("go calls %q", calls)
	}
	assertNoGlobMatches(t, "board built",
		filepath.Join(main, ".cache", "bin"), "lm-coord-new*")
	line := "/.cache/bin/" + bin + " mcp --agent codex --root "
	if !strings.Contains(out, line) ||
		!strings.Contains(out, "leviathan-meanders-codex\n") ||
		strings.Contains(out, "\\") {
		t.Errorf("no MCP line %q in: %s", line, out)
	}
}

// A failed board build fails the run with a plain fix and leaves no
// staging binary behind.
func TestCoordCloneBuildFails(t *testing.T) {
	_, main := cloneOrigin(t)
	env, _ := goStubEnv(t)
	env = append(env, "GO_STUB_FAIL=1")
	out, code := runCoordClone(t, main, env, "codex")
	if code != 1 || !strings.Contains(out,
		"COORD-CLONE FAIL: cannot build the board program") ||
		!strings.Contains(out, "stub build error") {
		t.Errorf("exit %d: %s", code, out)
	}
	assertNoGlobMatches(t, "build fail",
		filepath.Join(main, ".cache", "bin"), "lm-coord-new*")
}

// coord-clone.sh refuses a missing, extra, or badly formed agent name
// before it makes any folder.
func TestCoordCloneRefusesBadAgent(t *testing.T) {
	base, main := cloneOrigin(t)
	env, _ := goStubEnv(t)
	bad := [][]string{{}, {"a", "b"}, {""}, {"Codex"}, {"-x"},
		{"a_b"}, {"a.b"}, {"vault"}, {strings.Repeat("a", 33)}}
	for _, args := range bad {
		out, code := runCoordClone(t, main, env, args...)
		if code != 1 || !strings.Contains(out, "COORD-CLONE FAIL:") {
			t.Errorf("%q: exit %d: %s", args, code, out)
		}
	}
	left, err := filepath.Glob(filepath.Join(base,
		"leviathan-meanders-*"))
	if err != nil || len(left) != 0 {
		t.Errorf("a refused run made a folder: %v %v", left, err)
	}
	out, code := runCoordClone(t, main, env, strings.Repeat("a", 32))
	if code != 0 {
		t.Errorf("a 32-character name must pass: exit %d: %s", code,
			out)
	}
}

// TC-238, REQ-00-139: INT, TERM, and HUP during coord-clone.sh --build
// exit 130, 143, and 129, remove this run's per-PID staging binary in
// .cache/bin, and leave another run's staging binary intact.
func TestCoordCloneSignalCleanup(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "coord-clone.sh")
	other := boardName("lm-coord-new.999999")
	for _, c := range signalExitCases {
		_, main := cloneOrigin(t)
		writeAt(t, main, ".cache/bin/"+other, "other")
		parent := t.TempDir()
		ready := filepath.Join(parent, "ready-"+c.sig)
		env, _ := goStubEnv(t)
		env = append(env, "READY="+filepath.ToSlash(ready))
		out, code := runSignalDriver(
			t, main, script, c.sig, ready, "", []string{"--build"}, env,
		)
		if code != c.want {
			t.Fatalf("coord-clone %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		binDir := filepath.Join(main, ".cache", "bin")
		if !watchFileExists(binDir, other) {
			t.Fatalf("coord-clone %s removed sibling staging file %s",
				c.sig, other)
		}
		if err := os.Remove(filepath.Join(binDir, other)); err != nil {
			t.Fatalf("remove sibling %s: %v", other, err)
		}
		assertNoGlobMatches(t, "coord-clone "+c.sig, binDir,
			"lm-coord-new*")
	}
}
