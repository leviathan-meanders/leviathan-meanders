// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// readTier2Env reads the KEY=value lines the fake go wrote to envLog.
// Values keep forward slashes, so tests compare one path form.
func readTier2Env(t *testing.T, envLog string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(envLog)
	if err != nil {
		t.Fatalf("the fake go test never ran: %v", err)
	}
	seen := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)),
		"\n") {
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			t.Errorf("malformed env line %q", line)
			continue
		}
		seen[key] = filepath.ToSlash(strings.TrimSpace(val))
	}
	return seen
}

// TestTier2LinkedCacheRealPath runs Tier 2 in a checkout whose .cache
// links to another folder and checks every temp variable and the Git
// ceiling use the real folder, not the link (TC-140).
func TestTier2LinkedCacheRealPath(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	real := filepath.Join(filepath.Dir(dir), "shared", ".cache")
	if err := os.MkdirAll(real, 0o700); err != nil {
		t.Fatal(err)
	}
	makeDirLink(t, filepath.Join(dir, ".cache"), real)
	out, code := runTier2Script(t, dir, envLog)
	if code != 0 {
		t.Fatalf("linked cache: exit %d\n%s", code, out)
	}
	seen := readTier2Env(t, envLog)
	for _, key := range []string{"TMPDIR", "TMP", "TEMP", "GOTMPDIR"} {
		if !strings.HasSuffix(seen[key], "/shared/.cache/tmp") {
			t.Errorf("%s=%q is not the real folder's tmp", key, seen[key])
		}
	}
	ceil := seen["GIT_CEILING_DIRECTORIES"]
	if !strings.HasSuffix(ceil, "/shared/.cache") {
		t.Errorf("GIT_CEILING_DIRECTORIES=%q is not the real folder", ceil)
	}
	if !strings.Contains(seen["RUN_DIR"], "/shared/.cache/tier2.") {
		t.Errorf("the export %q is not under the real folder", seen["RUN_DIR"])
	}
}

// TestTier2CacheRealPathFailure checks that Tier 2 exits 1, names the
// problem, and runs no Go test when realpath fails or prints nothing;
// it never falls back to another temp folder (TC-140).
func TestTier2CacheRealPathFailure(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	fake := filepath.Join(filepath.Dir(dir), "bin", "realpath")
	want := "cannot resolve the real path"
	for _, stub := range []string{"exit 1", "exit 0"} {
		body := "#!/bin/bash\n" + stub + "\n"
		if err := os.WriteFile(fake, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
		out, code := runTier2Script(t, dir, envLog)
		if code != 1 || !strings.Contains(out, want) {
			t.Fatalf("realpath (%s): exit %d\n%s", stub, code, out)
		}
		if strings.Contains(out, "Tier 2 tree:") {
			t.Errorf("Tier 2 went on (%s):\n%s", stub, out)
		}
		if _, err := os.Stat(envLog); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("realpath (%s): envLog err=%v", stub, err)
		}
		assertNoStampWrite(t, dir)
	}
}

// TestTier2TestsExportedTree checks that the tests run inside the
// private export, whose git write-tree equals TREE, and that a tracked
// file edited in the checkout mid-run (then restored) does not change
// what the tests read (TC-140, REQ-00-114).
func TestTier2TestsExportedTree(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	tree := gitTreeHash(t, dir)
	out, code := runTier2Script(t, dir, envLog, "MIDRUN_RESTORE=1")
	if code != 0 {
		t.Fatalf("restored mid-run edit: exit %d\n%s", code, out)
	}
	seen := readTier2Env(t, envLog)
	if seen["RUN_TREE"] != tree {
		t.Errorf("export tree %q, want TREE %q", seen["RUN_TREE"], tree)
	}
	if !strings.Contains(seen["RUN_DIR"], "/.cache/tier2.") ||
		!strings.HasSuffix(seen["RUN_DIR"], "/src") {
		t.Errorf("tests ran in %q, not the private export", seen["RUN_DIR"])
	}
	if strings.Contains(seen["SEEN"], "edited") ||
		!strings.Contains(seen["SEEN"], "func main()") {
		t.Errorf("the export read the mid-run edit: %q", seen["SEEN"])
	}
	if !strings.Contains(out, "Tier 2 passed with 98.0% coverage") {
		t.Errorf("missing pass line:\n%s", out)
	}
}

// TestTier2Heartbeat checks the heartbeat line is printed while a slow
// shard runs, and that bad TIER2_HEARTBEAT_SECONDS values stop Tier 2
// before any test runs (TC-140, E-143, REQ-00-134).
func TestTier2Heartbeat(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	for _, bad := range []string{"0", "01", "3601", "abc", "12345"} {
		out, code := runTier2Script(t, dir, envLog,
			"TIER2_HEARTBEAT_SECONDS="+bad)
		if code == 0 || !strings.Contains(out, "bad heartbeat seconds") {
			t.Errorf("heartbeat %q: exit %d\n%s", bad, code, out)
		}
		if _, err := os.Stat(envLog); err == nil {
			t.Fatalf("heartbeat %q: go test must not run", bad)
		}
	}
	out, code := runTier2Script(t, dir, envLog,
		"TIER2_HEARTBEAT_SECONDS=1", "SLOW_TEST=3")
	if code != 0 {
		t.Fatalf("slow run: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "Tier 2: test shards still running...") {
		t.Errorf("no heartbeat during a slow run:\n%s", out)
	}
}

// makeTier2Unit creates a tier2.* run folder under dir/.cache that
// holds a read-only file, as a killed run leaves, and dates it age ago.
func makeTier2Unit(t *testing.T, dir, name string,
	age time.Duration) string {
	t.Helper()
	unit := filepath.Join(dir, ".cache", name)
	obj := filepath.Join(unit, "src", ".git", "objects", "ab", "cd")
	if err := os.MkdirAll(filepath.Dir(obj), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(obj, []byte("x"), 0o400); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(obj, 0o600); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			t.Error(err)
		}
	})
	when := time.Now().Add(-age)
	if err := os.Chtimes(unit, when, when); err != nil {
		t.Fatal(err)
	}
	return unit
}

// TestTier2StaleRunSwept checks that a tier2.* run folder older than
// one hour, holding a read-only file, is removed when Tier 2 starts,
// a fresh one is kept, and the run's own folder is gone at exit
// (TC-140).
func TestTier2StaleRunSwept(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	old := makeTier2Unit(t, dir, "tier2.oldrun", 2*time.Hour)
	fresh := makeTier2Unit(t, dir, "tier2.newrun", time.Minute)
	out, code := runTier2Script(t, dir, envLog, "STAMP_OUT=97.5")
	if code != 0 {
		t.Fatalf("stamped run: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(old); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stale run folder kept: %v", err)
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("fresh run folder removed: %v", err)
	}
	left, err := filepath.Glob(filepath.Join(dir, ".cache", "tier2.*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 1 {
		t.Errorf("run folders left at exit: %q", left)
	}
}

// fakeCopyTreeGit wraps the real git binary and fakes only the
// "git -C ... write-tree" check on the private .git copy.
const fakeCopyTreeGit = `#!/bin/bash
set -eu
if [ "${1:-}" = "-C" ] && [ "${3:-}" = "write-tree" ]; then
  if [ "${FAKE_COPY_TREE:-}" = "fail" ]; then
    exit 1
  fi
  printf '%s\n' "${FAKE_COPY_TREE:-}"
  exit 0
fi
exec "$REAL_GIT" "$@"
`

// fakeGoEnvOnly answers the three go env calls Tier 2 makes before the
// .git copy check and logs any later go call (vet, test, stamp) to
// ENV_LOG before failing.
const fakeGoEnvOnly = `#!/bin/bash
set -eu
case "${1:-} ${2:-}" in
  "env GOOS") echo linux; exit 0 ;;
  "env GOARCH") echo amd64; exit 0 ;;
  "env GOVERSION") echo go1.27.5; exit 0 ;;
esac
printf '%s\n' "$*" >> "$ENV_LOG"
exit 1
`

// TestTier2CopyTreeMismatch checks that Tier 2 exits non-zero, names
// the mismatch, cleans up its run folder, and runs neither go vet nor
// go test when the private .git copy's write-tree does not match TREE
// (TC-140, REQ-00-114).
func TestTier2CopyTreeMismatch(t *testing.T) {
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatalf("find git: %v", err)
	}
	dir, envLog := newTier2Repo(t)
	tree := gitTreeHash(t, dir)
	bin := filepath.Join(filepath.Dir(dir), "bin")
	if err := os.WriteFile(filepath.Join(bin, "git"),
		[]byte(fakeCopyTreeGit), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "go"),
		[]byte(fakeGoEnvOnly), 0o700); err != nil {
		t.Fatal(err)
	}
	badHash := strings.Repeat("0", 40)
	for _, c := range []struct{ fake, wantGot string }{
		{badHash, badHash},
		{"fail", "nothing"},
	} {
		out, code := runTier2Script(t, dir, envLog,
			"REAL_GIT="+filepath.ToSlash(realGit),
			"FAKE_COPY_TREE="+c.fake)
		want := "private .git copy is not at tree " + tree +
			" (got " + c.wantGot + ")."
		if code == 0 || !strings.Contains(out, want) {
			t.Fatalf("fake %q: exit %d, want %q\n%s",
				c.fake, code, want, out)
		}
		if raw, err := os.ReadFile(envLog); err == nil {
			t.Fatalf("go ran after copy mismatch (%q): %q",
				c.fake, string(raw))
		}
		assertNoStampWrite(t, dir)
		left, err := filepath.Glob(filepath.Join(dir, ".cache",
			"tier2.*"))
		if err != nil || len(left) != 0 {
			t.Errorf("run folders left after mismatch: %q %v",
				left, err)
		}
	}
}

// stubGoShards stands in for scripts/go-shards.sh so a test can check
// the exact arguments Tier 2 passes while still letting Tier 2 finish.
const stubGoShards = `#!/usr/bin/env bash
set -eu
printf 'ARGC=%s\nARG1=%s\nARG2=%s\nARG3=%s\nARG4=%s\n' \
  "$#" "${1:-}" "${2:-}" "${3:-}" "${4:-}" > "$ARGS_LOG"
printf '{"Action":"pass","Package":"example.com/x","Test":"TestA"}\n' \
  > "$1"
printf 'mode: set\n' > "$2"
`

// TestTier2ShardsArgForwarding checks that Tier 2 forwards
// LM_T2_SHARDS=2 as the fourth argument to scripts/go-shards.sh and
// omits the fourth argument when LM_T2_SHARDS is empty (TC-140,
// REQ-00-131).
func TestTier2ShardsArgForwarding(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "scripts/go-shards.sh", stubGoShards)
	runGit(t, dir, "add", "scripts/go-shards.sh")
	runGit(t, dir, "commit", "-q", "-m", "stub go-shards")
	argsLog := filepath.Join(filepath.Dir(dir), "shards-args.log")
	for _, c := range []struct{ env, wantArgc, wantArg4 string }{
		{"2", "4", "2"},
		{"", "3", ""},
	} {
		if err := os.Remove(argsLog); err != nil &&
			!errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		out, code := runTier2Script(t, dir, envLog,
			"ARGS_LOG="+argsLog, "LM_T2_SHARDS="+c.env)
		if code != 0 {
			t.Fatalf("LM_T2_SHARDS=%q: exit %d\n%s",
				c.env, code, out)
		}
		seen := readTier2Env(t, argsLog)
		if seen["ARGC"] != c.wantArgc {
			t.Errorf("LM_T2_SHARDS=%q: argc=%q, want %q",
				c.env, seen["ARGC"], c.wantArgc)
		}
		if !strings.HasSuffix(seen["ARG1"], "/cover.json") {
			t.Errorf("LM_T2_SHARDS=%q: arg1=%q, want */cover.json",
				c.env, seen["ARG1"])
		}
		if !strings.HasSuffix(seen["ARG2"], "/cover.out") {
			t.Errorf("LM_T2_SHARDS=%q: arg2=%q, want */cover.out",
				c.env, seen["ARG2"])
		}
		if seen["ARG3"] != "26m" {
			t.Errorf("LM_T2_SHARDS=%q: arg3=%q, want 26m",
				c.env, seen["ARG3"])
		}
		if seen["ARG4"] != c.wantArg4 {
			t.Errorf("LM_T2_SHARDS=%q: arg4=%q, want %q",
				c.env, seen["ARG4"], c.wantArg4)
		}
	}
}

// signalTier2Driver runs Tier 2, sends $4, and checks cleanup.
const signalTier2Driver = `set -m; set -u
unset STAMP_OUT STAMP_NOISE LM_T2_SHARDS
msg="Tier 2: test shards still running..."
SHARD_PID="$5" "$BASH" "$1" >"$2" 2>&1 &
pid=$!
for _ in $(seq 1 300); do
  [ -s "$5" ] && grep -Fq "$msg" "$2" 2>/dev/null && break
  kill -0 "$pid" 2>/dev/null || break; sleep 0.2
done
kill -"$4" "$pid" 2>/dev/null || true; wait "$pid"; rc=$?
n1=$(grep -Fc "$msg" "$2" 2>/dev/null || true)
sleep 2; n2=$(grep -Fc "$msg" "$2" 2>/dev/null || true)
spid=$(cat "$5" 2>/dev/null || true); al=1
if [ -n "$spid" ] && ! kill -0 "$spid" 2>/dev/null; then al=0
elif [ -n "$spid" ]; then kill -KILL "$spid" 2>/dev/null || true; fi
printf 'RC=%s\nN1=%s\nN2=%s\nAL=%s\n' "$rc" "$n1" "$n2" "$al" >"$3"
`

// TestTier2SignalStopsHeartbeatAndCleansWork verifies INT/TERM/HUP exit,
// heartbeat stop, and cleanup (TC-140, E-187, REQ-00-114).
func TestTier2SignalStopsHeartbeatAndCleansWork(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "scripts/go-shards.sh",
		"#!/usr/bin/env bash\necho $$ > \"$SHARD_PID\"\nexec sleep 60\n")
	runGit(t, dir, "add", "scripts/go-shards.sh")
	runGit(t, dir, "commit", "-q", "-m", "stub slow go-shards")
	script := filepath.ToSlash(repoScript(t, "tier2.sh"))
	base := filepath.Dir(dir)
	pathEnv := "PATH=" + filepath.Join(base, "bin") +
		string(os.PathListSeparator) + os.Getenv("PATH")
	env := append(os.Environ(), pathEnv, "ENV_LOG="+envLog,
		"REPO_DIR="+dir, "STAMP_LOG="+filepath.Join(base, "stamp.log"),
		"TIER2_HEARTBEAT_SECONDS=1")
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	for _, c := range signalExitCases {
		sig := filepath.ToSlash(filepath.Join(base, "sig-"+c.sig))
		cmd := exec.CommandContext(ctx, gitBash(t), "-c", signalTier2Driver,
			"_", script, sig+".log", sig+".res", c.sig, sig+".spid")
		cmd.Dir = dir
		cmd.Env = env
		cmd.WaitDelay = waitDelay
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s driver: %v\n%s", c.sig, err, out)
		}
		seen := readTier2Env(t, sig+".res")
		if seen["RC"] != strconv.Itoa(c.want) || seen["N1"] == "" ||
			seen["N1"] == "0" || seen["N2"] != seen["N1"] || seen["AL"] != "0" {
			logRaw, readErr := os.ReadFile(sig + ".log")
			t.Fatalf("%s: got %v (log err=%v):\n%s",
				c.sig, seen, readErr, logRaw)
		}
		assertNoGlobMatches(t, "tier2 "+c.sig,
			filepath.Join(dir, ".cache"), "tier2.*")
	}
}
