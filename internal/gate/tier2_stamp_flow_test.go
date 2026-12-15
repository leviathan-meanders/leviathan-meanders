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
	fake := "#!/usr/bin/env bash\n" +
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
