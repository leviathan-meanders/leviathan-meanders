// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

// assertNoStampWrite fails the test if the fake lm-gate logged any
// tier2-stamp write for the repo at dir (TC-221).
func assertNoStampWrite(t *testing.T, dir string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "stamp.log"))
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "write") {
		t.Fatalf("a failed Tier 2 must not write a stamp: %q", raw)
	}
}

// TestTier2StampNoWriteOnFailure checks that a failed go test and a
// coverage below 95% both fail Tier 2 and write no stamp (TC-221).
func TestTier2StampNoWriteOnFailure(t *testing.T) {
	t.Parallel()
	dir1, log1 := newTier2Repo(t)
	out, code := runTier2Script(t, dir1, log1, "STAMP_TESTFAIL=1")
	if code == 0 || !strings.Contains(out, "go test exited with status") {
		t.Fatalf("failed go test: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, dir1)

	dir2, log2 := newTier2Repo(t)
	out, code = runTier2Script(t, dir2, log2, "STAMP_COVER=50.0")
	if code == 0 || !strings.Contains(out, "coverage 50.0% is below 95%") {
		t.Fatalf("low coverage: exit %d\n%s", code, out)
	}
	assertNoStampWrite(t, dir2)
}

// TestTier2StampWriteFailIsNote checks that a failed stamp write after
// a full pass still passes Tier 2 and prints the TIER2 NOTE (TC-221).
func TestTier2StampWriteFailIsNote(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	tree := gitTreeHash(t, dir)
	out, code := runTier2Script(t, dir, envLog, "STAMP_WRITEFAIL=1")
	for _, want := range []string{
		"TIER2 NOTE: Tier 2 passed, but no stamp was written;" +
			" the push runs it again.",
		"Tier 2 passed with 98.0% coverage for tree " + tree + ".",
	} {
		if code != 0 || !strings.Contains(out, want) {
			t.Fatalf("missing %q (exit %d):\n%s", want, code, out)
		}
	}
	assertNoStampWrite(t, dir)
}

// TestTier2StampBelowFloorRunsFull checks that a stamp whose coverage
// is below the 95.0% floor does not end Tier 2 early: the suite runs
// in full (TC-221).
func TestTier2StampBelowFloorRunsFull(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	out, code := runTier2Script(t, dir, envLog, "STAMP_OUT=50.0")
	if code != 0 || strings.Contains(out, "signed stamp") ||
		!strings.Contains(out, "Tier 2 runs in full: the stamped"+
			" coverage is below the floor.") {
		t.Fatalf("a low stamp must run Tier 2 in full: exit %d\n%s",
			code, out)
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatal("a low stamp must run go test")
	}
}

// TestTier2StampMissingHidesExitStatus checks that go run's stray
// "exit status 1" line for a missing stamp is not printed, while the
// check's other messages are kept and Tier 2 runs in full (TC-221).
func TestTier2StampMissingHidesExitStatus(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	out, code := runTier2Script(t, dir, envLog, "STAMP_NOISE=1")
	if code != 0 || !strings.Contains(out, "tier2-stamp: no stamp") {
		t.Fatalf("missing stamp: exit %d\n%s", code, out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "exit status 1" {
			t.Fatalf("stray exit status line in output:\n%s", out)
		}
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatal("a missing stamp must run go test")
	}
	left, err := filepath.Glob(filepath.Join(dir, ".cache",
		"stamp-err.*"))
	if err != nil || len(left) != 0 {
		t.Fatalf("stamp-err temp files left: %v %v", left, err)
	}
}

// TestTier2StampContextVersions checks that the context passed to
// tier2-stamp write names the git and Bash versions, each cleaned to
// [0-9A-Za-z._+-], and fits the stamp's character rule (TC-221).
func TestTier2StampContextVersions(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	if out, code := runTier2Script(t, dir, envLog); code != 0 {
		t.Fatalf("clean repo: exit %d\n%s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dir),
		"stamp.log"))
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(raw))
	if len(f) == 0 {
		t.Fatal("no stamp write logged")
	}
	ctx := f[len(f)-1]
	bv, err := exec.Command(gitBash(t), "-c",
		`printf %s "$BASH_VERSION"`).Output()
	if err != nil || len(bv) == 0 {
		t.Fatalf("bash version: %q %v", bv, err)
	}
	clean := func(r rune) rune {
		if strings.ContainsRune("._+-", r) || r < 128 &&
			(unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return r
		}
		return '_'
	}
	bash := strings.Map(clean, string(bv))
	if !stampCtxRE.MatchString(ctx) ||
		!strings.HasPrefix(ctx, "linux-amd64-go1.27.5-git_version_") ||
		!strings.HasSuffix(ctx, "-"+bash) {
		t.Fatalf("context %q lacks the git or Bash version %q", ctx,
			bash)
	}
}

// TestTier2StampFloorEdgeFlow checks the 95.0% floor at its edge: a stamp
// of 95.0 ends Tier 2 early with no go test run, and 94.9 runs it in
// full (TC-221).
func TestTier2StampFloorEdgeFlow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		stamp string
		early bool
	}{{"95.0", true}, {"94.9", false}} {
		dir, envLog := newTier2Repo(t)
		out, code := runTier2Script(t, dir, envLog, "STAMP_OUT="+c.stamp)
		_, err := os.Stat(envLog)
		if code != 0 || strings.Contains(out, "signed stamp") != c.early ||
			(err == nil) == c.early {
			t.Fatalf("stamp %s: exit %d ran %v\n%s", c.stamp, code,
				err == nil, out)
		}
	}
}

// TestTier2StampContextCut checks that a git whose --version prints
// more than 200 characters gives a tier2-stamp write context of exactly
// 200 characters that fits the stamp's character rule (TC-221). The
// fake git runs the real one for every other command.
func TestTier2StampContextCut(t *testing.T) {
	t.Parallel()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir, envLog := newTier2Repo(t)
	fake := "#!/bin/bash\n" +
		"if [ \"${1:-}\" = --version ]; then\n" +
		"  printf 'git version %0250d\\n' 0; exit 0\nfi\n" +
		"exec '" + filepath.ToSlash(real) + "' \"$@\"\n"
	writeAt(t, filepath.Dir(dir), "bin/git", fake)
	if out, code := runTier2Script(t, dir, envLog); code != 0 {
		t.Fatalf("long git version: exit %d\n%s", code, out)
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(dir),
		"stamp.log"))
	f := strings.Fields(string(raw))
	if err != nil || len(f) == 0 {
		t.Fatalf("no stamp write logged: %v", err)
	}
	ctx := f[len(f)-1]
	if len(ctx) != 200 || !stampCtxRE.MatchString(ctx) ||
		!strings.HasPrefix(ctx, "linux-amd64-go1.27.5-git_version_0") {
		t.Fatalf("context %q (%d chars) is not cut to 200", ctx,
			len(ctx))
	}
}

// stubTimesGoShards checks that Tier 2 copied the seeded times.txt into
// the private export, writes updated timing data, and emits passing
// shard output.
const stubTimesGoShards = `#!/usr/bin/env bash
set -eu
[ -f .cache/go-shards/times.txt ] || exit 2
got="$(cat .cache/go-shards/times.txt; printf X)"
want="$(printf 'TestOld 1.5 S\nX')"
[ "$got" = "$want" ] || exit 2
printf 'TestNew 2.5 P\n' > .cache/go-shards/times.txt
printf '{"Action":"pass","Package":"example.com/x","Test":"TestA"}\n' \
  > "$1"
printf 'mode: set\n' > "$2"
`

// failTimesTool wraps a real cp or mv binary and exits 1 when any
// argument mentions the staged .times. file.
const failTimesTool = `#!/bin/bash
set -eu
case " $* " in
  *".times."*) exit 1 ;;
esac
exec "$REAL_TOOL" "$@"
`

// newTier2TimesRepo prepares a Tier 2 test repo with stubTimesGoShards
// committed and .cache/go-shards/times.txt seeded with old timing data.
func newTier2TimesRepo(t *testing.T) (string, string) {
	t.Helper()
	dir, envLog := newTier2Repo(t)
	writeAt(t, dir, "scripts/go-shards.sh", stubTimesGoShards)
	runGit(t, dir, "add", "scripts/go-shards.sh")
	runGit(t, dir, "commit", "-q", "-m", "stub go-shards times")
	if err := os.MkdirAll(filepath.Join(dir, ".cache", "go-shards"),
		0o700); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, ".cache/go-shards/times.txt", "TestOld 1.5 S\n")
	return dir, envLog
}

// assertTier2TimesState checks that dir/.cache/go-shards/times.txt
// equals want and that no staged .times.*.part file remains.
func assertTier2TimesState(t *testing.T, dir, want string) {
	t.Helper()
	shardsDir := filepath.Join(dir, ".cache", "go-shards")
	raw, err := os.ReadFile(filepath.Join(shardsDir, "times.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != want {
		t.Fatalf("times.txt = %q, want %q", raw, want)
	}
	left, err := filepath.Glob(filepath.Join(shardsDir, ".times.*.part"))
	if err != nil || len(left) != 0 {
		t.Fatalf("staged times files left: %v %v", left, err)
	}
}

// TestTier2TimesRoundTripAndFailure checks that Tier 2 copies seeded
// go-shards/times.txt into the private export, writes the updated file
// back atomically, and cleans up staged .part files without writing a
// stamp when cp or mv fails (TC-140, REQ-00-131).
func TestTier2TimesRoundTripAndFailure(t *testing.T) {
	t.Parallel()
	t.Run("roundtrip", func(t *testing.T) {
		t.Parallel()
		dir, envLog := newTier2TimesRepo(t)
		if out, code := runTier2Script(t, dir, envLog); code != 0 {
			t.Fatalf("roundtrip: exit %d\n%s", code, out)
		}
		assertTier2TimesState(t, dir, "TestNew 2.5 P\n")
	})
	for _, tool := range []string{"cp", "mv"} {
		t.Run(tool+"_fail", func(t *testing.T) {
			t.Parallel()
			realTool, err := exec.LookPath(tool)
			if err != nil {
				t.Fatalf("find %s: %v", tool, err)
			}
			dir, envLog := newTier2TimesRepo(t)
			writeAt(t, filepath.Dir(dir), "bin/"+tool, failTimesTool)
			out, code := runTier2Script(t, dir, envLog,
				"REAL_TOOL="+filepath.ToSlash(realTool))
			if code == 0 {
				t.Fatalf("%s fail: exit 0\n%s", tool, out)
			}
			assertTier2TimesState(t, dir, "TestOld 1.5 S\n")
			assertNoStampWrite(t, dir)
		})
	}
}

// TestTier2HeartbeatUpperLimit checks that Tier 2 accepts the exact
// upper boundary TIER2_HEARTBEAT_SECONDS=3600 (TC-140, E-143,
// REQ-00-134).
func TestTier2HeartbeatUpperLimit(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2Repo(t)
	out, code := runTier2Script(t, dir, envLog,
		"TIER2_HEARTBEAT_SECONDS=3600")
	if code != 0 {
		t.Fatalf("heartbeat 3600: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatal("heartbeat 3600 did not run go test")
	}
}

// TestTier2RefusesWSL checks that Tier 2 refuses WSL and runs no Go
// tests when either WSL_DISTRO_NAME or WSL_INTEROP is set.
// TC-106, TC-254, REQ-00-099, REQ-00-153:
func TestTier2RefusesWSL(t *testing.T) {
	t.Parallel()
	cases := [][]string{
		{"WSL_DISTRO_NAME=Ubuntu", "WSL_INTEROP="},
		{"WSL_DISTRO_NAME=", "WSL_INTEROP=/tmp/wsl"},
	}
	for _, env := range cases {
		dir, envLog := newTier2Repo(t)
		out, code := runTier2Script(t, dir, envLog, env...)
		if code != 1 ||
			!strings.Contains(out, "WSL is banned (ADR-0010)") {
			t.Fatalf("%v: exit %d\n%s", env, code, out)
		}
		if _, err := os.Stat(envLog); !os.IsNotExist(err) {
			t.Fatalf("%v: go test ran despite WSL (err=%v)",
				env, err)
		}
	}
}

// TestTier2GotestEmptyCoverAndStampFail checks that Tier 2 fails when
// gotest fails or coverage output is empty, and runs in full when
// tier2-stamp check exits non-zero while printing a percentage.
// TC-140, TC-254, REQ-00-084, REQ-00-153:
func TestTier2GotestEmptyCoverAndStampFail(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		env, want string
	}{
		{
			"STAMP_GOTESTFAIL=1",
			"official Go run failed or skipped a test",
		},
		{"STAMP_EMPTYCOVER=1", "cannot read coverage"},
	} {
		dir, envLog := newTier2Repo(t)
		out, code := runTier2Script(t, dir, envLog, tc.env)
		if code != 1 || !strings.Contains(out, tc.want) {
			t.Fatalf("%s: exit %d\n%s", tc.env, code, out)
		}
		assertNoStampWrite(t, dir)
	}
	dir, envLog := newTier2Repo(t)
	out, code := runTier2Script(t, dir, envLog, "STAMP_CHKFAIL=1")
	if code != 0 || strings.Contains(out, "signed stamp") {
		t.Fatalf("STAMP_CHKFAIL=1: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(envLog); err != nil {
		t.Fatalf("STAMP_CHKFAIL=1 did not run go test: %v", err)
	}
}

// TestTier2TimesStageSignalCleanup verifies cleanup removes staged times
// when tier2.sh receives SIGTERM before mv promotes the file.
// TC-140, TC-254, REQ-00-114, REQ-00-153:
func TestTier2TimesStageSignalCleanup(t *testing.T) {
	t.Parallel()
	dir, envLog := newTier2TimesRepo(t)
	realMv, err := exec.LookPath("mv")
	if err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/bash\nset -eu\ncase \" $* \" in\n" +
		"  *\".times.\"*) kill -TERM \"$PPID\"; sleep 0.2; exit 0 ;;\n" +
		"esac\nexec \"$REAL_TOOL\" \"$@\"\n"
	writeAt(t, filepath.Dir(dir), "bin/mv", script)
	out, code := runTier2Script(t, dir, envLog,
		"REAL_TOOL="+filepath.ToSlash(realMv))
	if code != 143 {
		t.Fatalf("signal cleanup: exit %d, want 143\n%s", code, out)
	}
	assertTier2TimesState(t, dir, "TestOld 1.5 S\n")
	assertNoStampWrite(t, dir)
}
