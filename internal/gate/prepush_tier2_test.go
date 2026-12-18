// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// t2Watch is a stand-in watchdog: it drops its own arguments up to
// "--", runs the rest, and exits with the command's code.
const t2Watch = "#!/bin/bash\n" +
	"while [ \"$#\" -gt 0 ] && [ \"$1\" != \"--\" ]; do shift; done\n" +
	"shift\n\"$@\"\nexit $?\n"

// t2Stub is a stand-in Tier 2. Each run appends its shard and
// watchdog settings to $T2LOG and exits with the next code from
// $T2CODES (run 1 takes the first word, run 2 the second).
const t2Stub = "#!/bin/bash\n" +
	"printf 'LM_T2_SHARDS=%s WATCH_MAX=%s\\n' " +
	"\"${LM_T2_SHARDS-unset}\" \"${WATCH_MAX-unset}\" >> \"$T2LOG\"\n" +
	"n=$(wc -l < \"$T2LOG\")\n" +
	"set -- $T2CODES\nshift $((n - 1))\nexit \"${1:-0}\"\n"

// tier2Repo pins a passing gate, the stand-in Tier 2, and the
// stand-in watchdog, then installs the real pre-push hook.
func tier2Repo(t *testing.T) string {
	t.Helper()
	dir := baseRepo(t)
	writeAt(t, dir, ".gitignore", ".cache/\n")
	writeAt(t, dir, "scripts/gate.sh", "#!/bin/bash\nexit 0\n")
	writeAt(t, dir, "scripts/tier2.sh", t2Stub)
	writeAt(t, dir, "scripts/watch-run.sh", t2Watch)
	runGit(t, dir, "add", ".gitignore", "scripts")
	runGit(t, dir, "commit", "-q", "-m", "scripts")
	writePins(t, dir, "scripts/gate.sh", "scripts/tier2.sh",
		"scripts/watch-run.sh")
	installHook(t, dir, "pre-push")
	return dir
}

// pushTier2 pushes main with the given Tier 2 exit codes and returns
// the hook output, its exit code, and the Tier 2 run log lines.
func pushTier2(t *testing.T, dir, codes string,
	extra ...string) (string, int, []string) {
	t.Helper()
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	t2 := filepath.Join(t.TempDir(), "tier2.log")
	env := append([]string{"T2LOG=" + t2, "T2CODES=" + codes}, extra...)
	out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		main, env...)
	data, err := os.ReadFile(t2)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return out, code, nil
	}
	return out, code, strings.Split(text, "\n")
}

const t2Note = "retrying in 2 shards"

// TestPrePushTier2RetriesOnce: a first run stopped by the watchdog
// (124) runs Tier 2 once more in 2 shards; the second run passes, so
// the hook also passes its later checkout-unchanged check and exits 0.
func TestPrePushTier2RetriesOnce(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	out, code, runs := pushTier2(t, dir, "124 0")
	if code != 0 {
		t.Fatalf("want the retry to pass, got %d: %s", code, out)
	}
	if !strings.Contains(out, t2Note) {
		t.Fatalf("the retry NOTE is missing: %s", out)
	}
	if strings.Contains(out, "checkout changed") ||
		strings.Contains(out, "GATE FAIL") {
		t.Fatalf("a passing retry prints no GATE FAIL: %s", out)
	}
	want := []string{"LM_T2_SHARDS= WATCH_MAX=1740",
		"LM_T2_SHARDS=2 WATCH_MAX=1740"}
	if strings.Join(runs, "|") != strings.Join(want, "|") {
		t.Fatalf("want runs %q, got %q", want, runs)
	}
}

// TestPrePushTier2SecondStopFails: two watchdog stops in a row fail
// the push after exactly two runs.
func TestPrePushTier2SecondStopFails(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	out, code, runs := pushTier2(t, dir, "124 124")
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if !strings.Contains(out, t2Note) {
		t.Fatalf("the retry NOTE is missing: %s", out)
	}
	if len(runs) != 2 {
		t.Fatalf("want exactly two runs, got %q", runs)
	}
	if strings.Count(out, "GATE FAIL") != 1 ||
		strings.Count(out, "fix:") != 1 ||
		!strings.Contains(out, "failed again after the 2-shard") {
		t.Fatalf("want one GATE FAIL and fix naming the retry: %s", out)
	}
	// Exit code 2 represents an outer stop that already printed its
	// own GATE FAIL and fix lines, so the retry block prints neither.
	out, code, runs = pushTier2(t, dir, "124 2")
	if code != 1 || len(runs) != 2 ||
		strings.Contains(out, "GATE FAIL") ||
		strings.Contains(out, "fix:") {
		t.Fatalf("code 2 must not duplicate GATE FAIL or fix: %d %q %s",
			code, runs, out)
	}
}

// TestPrePushTier2OtherFailureNoRetry: a plain test failure (exit 1)
// is never retried and prints no NOTE.
func TestPrePushTier2OtherFailureNoRetry(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	out, code, runs := pushTier2(t, dir, "1 0")
	if code != 1 {
		t.Fatalf("want exit 1, got %d: %s", code, out)
	}
	if strings.Contains(out, "TIER2 NOTE") {
		t.Fatalf("a plain failure must not retry: %s", out)
	}
	if len(runs) != 1 {
		t.Fatalf("want exactly one run, got %q", runs)
	}
}

// TestPrePushWatchNotPinned: a watchdog script that does not match
// its vault pin fails the push before Tier 2 runs.
func TestPrePushWatchNotPinned(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	corruptPin(t, dir, "scripts/watch-run.sh", false)
	assertPrePushFail(t, dir, "the watchdog script is not pinned", 0)
}

// TestPrePushTier2IdleStopRetries: an idle watchdog stop (125) retries
// once in 2 shards and passes when the retry passes; two idle stops in
// a row fail after two runs with one GATE FAIL.
func TestPrePushTier2IdleStopRetries(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	out, code, runs := pushTier2(t, dir, "125 0")
	if code != 0 || !strings.Contains(out, t2Note) ||
		strings.Contains(out, "GATE FAIL") {
		t.Fatalf("125 0: want pass after retry, got %d: %s", code, out)
	}
	want := []string{"LM_T2_SHARDS= WATCH_MAX=1740",
		"LM_T2_SHARDS=2 WATCH_MAX=1740"}
	if strings.Join(runs, "|") != strings.Join(want, "|") {
		t.Fatalf("125 0: want runs %q, got %q", want, runs)
	}
	out, code, runs = pushTier2(t, dir, "125 125")
	if code != 1 || len(runs) != 2 || !strings.Contains(out, t2Note) ||
		strings.Count(out, "GATE FAIL") != 1 ||
		strings.Count(out, "fix:") != 1 {
		t.Fatalf("125 125: want one GATE FAIL after 2 runs: %d %q %s",
			code, runs, out)
	}
}

// TestPrePushTier2OuterStop: an outer stop (124 or 137 after at least
// TIER2_OUTER_SECONDS) prints the outer-stop GATE FAIL, exits non-zero,
// and never retries.
func TestPrePushTier2OuterStop(t *testing.T) {
	t.Parallel()
	fake := "#!/bin/bash\n" +
		"if [ \"${1:-}\" = \"--version\" ]; then\n" +
		"  echo 'timeout (GNU coreutils) 9.4'\n  exit 0\nfi\n" +
		"if [ \"${2:-}\" = \"1\" ]; then\n" +
		"  printf 'outer\\n' >> \"$T2LOG\"\n" +
		"  sleep 2\n  exit \"$OUTER_CODE\"\nfi\n" +
		"exit 0\n"
	path := fakeTimeoutPATH(t, fake)
	for _, stop := range []string{"124", "137"} {
		t.Run("code_"+stop, func(t *testing.T) {
			t.Parallel()
			dir := tier2Repo(t)
			out, code, runs := pushTier2(t, dir, "0",
				"PATH="+path, "TIER2_OUTER_SECONDS=1",
				"OUTER_CODE="+stop)
			wantMsg := "GATE FAIL: Tier 2 hit the 1 s outer stop."
			if code != 1 || !strings.Contains(out, wantMsg) ||
				strings.Count(out, "GATE FAIL") != 1 ||
				strings.Contains(out, "TIER2 NOTE") {
				t.Fatalf("outer %s: got %d: %s", stop, code, out)
			}
			if len(runs) != 1 {
				t.Fatalf("outer %s: want 1 run (no retry), got %q",
					stop, runs)
			}
		})
	}
}

// TestPrePushTier2BadOuterSeconds: invalid or >1800 outer-stop values
// are refused cleanly before Tier 2 runs, while 1800 passes.
func TestPrePushTier2BadOuterSeconds(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	for _, bad := range []string{"0", "1801", "01", "abc", "10000"} {
		assertPrePushFail(t, dir, "GATE FAIL: bad TIER2_OUTER_SECONDS.",
			0, "TIER2_OUTER_SECONDS="+bad)
	}
	out, code, runs := pushTier2(t, dir, "0", "TIER2_OUTER_SECONDS=1800")
	if code != 0 || len(runs) != 1 {
		t.Fatalf("outer 1800: want pass with 1 run, got %d %q: %s",
			code, runs, out)
	}
}

// corruptPin removes target from gate-pins.txt or replaces its hash
// with a bogus value.
func corruptPin(t *testing.T, dir, target string, drop bool) {
	t.Helper()
	pins := filepath.Join(filepath.Dir(dir), "leviathan-meanders-vault",
		"policy", "gate-pins.txt")
	data, err := os.ReadFile(pins)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	for _, line := range strings.Split(string(data), "\n") {
		if line != "" && !strings.HasSuffix(line, target) {
			kept = append(kept, line)
		}
	}
	if !drop {
		n := len(strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD")))
		kept = append(kept, strings.Repeat("a", n)+"  "+target)
	}
	body := strings.Join(kept, "\n") + "\n"
	if err := os.WriteFile(pins, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// tier2RepoWith replaces scripts/tier2.sh with body, commits it, and
// refreshes the vault pin list.
func tier2RepoWith(t *testing.T, body string) string {
	t.Helper()
	dir := tier2Repo(t)
	writeAt(t, dir, "scripts/tier2.sh", body)
	runGit(t, dir, "add", "scripts/tier2.sh")
	runGit(t, dir, "commit", "-q", "-m", "tier2")
	writePins(t, dir, "scripts/gate.sh", "scripts/tier2.sh",
		"scripts/watch-run.sh")
	return dir
}

// assertPrePushFail pushes main and requires exit 1, want in output,
// and exactly wantRuns entries in the Tier 2 run log.
func assertPrePushFail(t *testing.T, dir, want string, wantRuns int,
	extra ...string) {
	t.Helper()
	out, code, runs := pushTier2(t, dir, "0", extra...)
	if code != 1 || !strings.Contains(out, want) {
		t.Fatalf("want exit 1 with %q, got %d: %s", want, code, out)
	}
	if len(runs) != wantRuns {
		t.Fatalf("want %d Tier 2 runs, got %q", wantRuns, runs)
	}
}

func checkPrePushPins(t *testing.T) {
	t.Parallel()
	dir := tier2Repo(t)
	pins := filepath.Join(filepath.Dir(dir),
		"leviathan-meanders-vault", "policy", "gate-pins.txt")
	if err := os.Remove(pins); err != nil {
		t.Fatal(err)
	}
	assertPrePushFail(t, dir, "gate pins are missing", 0)
	for _, tc := range []struct {
		file, want string
		drop       bool
	}{
		{"scripts/gate.sh", "the launcher is not pinned", true},
		{"scripts/gate.sh", "the launcher is not pinned", false},
		{"scripts/tier2.sh", "the Tier 2 script is not pinned", true},
		{"scripts/tier2.sh", "the Tier 2 script is not pinned", false},
	} {
		writePins(t, dir, "scripts/gate.sh", "scripts/tier2.sh",
			"scripts/watch-run.sh")
		corruptPin(t, dir, tc.file, tc.drop)
		assertPrePushFail(t, dir, tc.want, 0)
	}
}

// TestPrePushRefusalsAndTimeouts covers missing/wrong pins, missing
// GNU timeout, run_limited 124/137 stops, and post-Tier-2 checkout
// mutations (untracked file or moved HEAD).
func TestPrePushRefusalsAndTimeouts(t *testing.T) {
	t.Parallel()
	t.Run("pins", checkPrePushPins)
	t.Run("timeout", func(t *testing.T) {
		t.Parallel()
		dir := tier2Repo(t)
		noGNU := fakeTimeoutPATH(t, "#!/bin/bash\nexit 1\n")
		assertPrePushFail(t, dir, "GNU timeout is missing", 0,
			"PATH="+noGNU)
		path := fakeTimeoutPATH(t, fakeGNUTimeout)
		for _, stop := range []string{"124", "137"} {
			assertPrePushFail(t, dir, "longer than 300 seconds", 0,
				"PATH="+path, "LM_FAKE_TIMEOUT_CODE="+stop)
		}
	})
	t.Run("checkout_changed", func(t *testing.T) {
		t.Parallel()
		dirty := "#!/bin/bash\nprintf 'ran\\n' >> \"$T2LOG\"\n" +
			": > dirty.txt\nexit 0\n"
		moved := "#!/bin/bash\nprintf 'ran\\n' >> \"$T2LOG\"\n" +
			"git commit -q --allow-empty -m moved || exit 9\n" +
			"exit 0\n"
		for _, body := range []string{dirty, moved} {
			dir := tier2RepoWith(t, body)
			assertPrePushFail(t, dir,
				"the checkout changed while Tier 2 ran", 1)
		}
	})
}
