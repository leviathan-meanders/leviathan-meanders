// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeShardGo stands in for go. go test -list prints TESTS and
// LONG_TESTS names (TestLong + LONG_W digits, default 100); go list
// prints two packages. A shard logs -run to its own RUN_LOG.* file
// (a long line shared by shards that run at once can mix on Windows),
// and its start, end and flags to PROC_LOG (a pattern over 64 chars
// logs as a short checksum key), writes a cover profile, passes unless
// FAIL_PAT is in its pattern, and with HANG_MARK waits on pids.<pid>.
const fakeShardGo = `#!/bin/bash
set -eu
if [ "${1:-}" = "list" ]; then
  printf 'x/internal/gate\nx/other\n'; exit 0
fi
pat="" list="" cov="" par="" p="" to="" prev=""
for a in "$@"; do
  case "$prev" in -run) pat="$a" ;; -p) p="$a" ;; esac
  case "$a" in
    -list) list=1 ;;
    -coverprofile=*) cov="${a#-coverprofile=}" ;;
    -parallel=*) par="${a#-parallel=}" ;;
    -timeout=*) to="${a#-timeout=}" ;;
  esac
  prev="$a"
done
if [ -n "$list" ]; then
  printf '%s\n' $TESTS
  i=0
  while [ "$i" -lt "${LONG_TESTS:-0}" ]; do
    printf "TestLong%0${LONG_W:-100}d\n" "$i"; i=$((i + 1))
  done
  echo ok; exit 0
fi
printf '%s\n' "$pat" > "$(mktemp "$RUN_LOG.XXXXXX")"
key="$pat"
[ "${#pat}" -gt 64 ] && key="k$(printf '%s' "$pat" | cksum | cut -d' ' -f1)"
echo "start $key ${GOMAXPROCS:-unset} ${par:-0} ${p:-0} \
  ${to:-none}" >> "$PROC_LOG"
if [ -n "${HANG_MARK:-}" ]; then
  echo $$ > "pids.$$"
  while [ -f "$HANG_MARK" ]; do sleep 0.1; done
fi
sleep 0.3
[ -n "$cov" ] && printf 'mode: set\nx/a.go:1.1,2.2 1 1\n' > "$cov"
P='"Package":"x/internal/gate"'
for n in $(printf '%s' "$pat" | tr -d '^$()' | tr '|' ' '); do
  [ "$n" = ".*" ] && n=TestOther
  printf '{"Action":"pass",%s,"Test":"%s","Elapsed":1}\n' "$P" "$n"
done
echo "end $key" >> "$PROC_LOG"
case "$pat" in *"${FAIL_PAT:-@none@}"*) exit 1 ;; esac
exit 0
`

// fakeNproc stands in for nproc, so the core count is the test's
// choice (FAKE_NPROC, default 8), not the host's (TC-224).
const fakeNproc = `#!/bin/bash
echo "${FAKE_NPROC:-8}"
`

// shardKill runs go-shards.sh ("$@"). With KILL_AFTER set, it waits
// until that many shards have started, sends the script KILL_SIG, then
// removes HANG_MARK and prints "alive PID" for any shard still
// running, and exits with the script's code (TC-224). set -m keeps
// INT live in the background script, which bash would else ignore.
const shardKill = `[ -n "${KILL_AFTER:-}" ] || exec "$BASH" "$@"
set -m
"$BASH" "$@" & sp=$!
i=0
while [ "$(cat pids.* 2>/dev/null | wc -l)" -lt "$KILL_AFTER" ] &&
  [ "$i" -lt 300 ]; do sleep 0.1; i=$((i + 1)); done
kill -"$KILL_SIG" "$sp"; wait "$sp"; code=$?
rm -f "$HANG_MARK"; sleep 0.5
for p in $(cat pids.* 2>/dev/null); do
  kill -0 "$p" 2>/dev/null && echo "alive $p"
done
exit "$code"
`

// runShards runs go-shards.sh with fake go and nproc, fails on a left
// times.new.* file, and returns folder, output, exit code, patterns.
func runShards(t *testing.T, times string, args []string,
	extra ...string) (string, string, int, []string) {
	t.Helper()
	dir := t.TempDir()
	writeAt(t, dir, "bin/go", fakeShardGo)
	writeAt(t, dir, "bin/nproc", fakeNproc)
	if times != "" {
		writeAt(t, dir, ".cache/go-shards/times.txt", times)
	}
	script := repoScript(t, "go-shards.sh")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t), append([]string{"-c",
		shardKill, "shard-kill", script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "PATH="+filepath.Join(dir,
		"bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"RUN_LOG="+filepath.Join(dir, "run.log"), "TMPDIR="+dir,
		"PROC_LOG="+filepath.Join(dir, "proc.log"),
		"TESTS=TestA TestB TestC TestD TestE TestF TestG"), extra...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("go-shards.sh: %v", err)
	}
	if left, err := filepath.Glob(filepath.Join(dir, ".cache",
		"go-shards", "times.new.*")); err != nil || len(left) != 0 {
		t.Errorf("times.new temp files left: %v %v", left, err)
	}
	runs := shardRuns(t, dir)
	slices.Sort(runs)
	return dir, string(out), code, runs
}

// TC-224: every listed test runs in exactly one shard, with or
// without a times file, the other packages run in one more shard, and
// the shard coverage merges under one mode line (REQ-00-131). The
// 90 s test gets its own shard. With 2 shards of 2 threads (6 cores),
// the parallel TestB 60 weighs 30: TestC 40 and TestB take one shard
// each, TestD 25 joins TestB (55), and the 1 s rest join TestC. Sub-
// 0.01 s entries use the 0.01 s floor so TestA (0.05) pairs with TestF.
func TestGoShardsPlanEveryTestOnce(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		times, shards, nproc string
		want                 []string
	}{{"", "3", "8", nil}, {"TestA 90 S\nTestB 30 P\nbad line\n" +
		"TestC x S\n", "3", "8", []string{"^(TestA)$"}},
		{"TestB 60 P\nTestC 40 S\nTestD 25 S\n", "2", "6", []string{
			"^(TestB|TestD)$", "^(TestC|TestA|TestE|TestF|TestG)$"}},
		{"TestA 0.05 S\nTestB 0 S\nTestC 0.01 P\nTestD 0 S\n" +
			"TestE 0.025 S\nTestF 0 S\nTestG 0 S\n", "2", "6", []string{
			"^(TestA|TestF)$", "^(TestE|TestB|TestC|TestD|TestG)$"}}} {
		dir, out, code, runs := runShards(t, c.times, []string{"ev.json",
			"cov.txt", "1m", c.shards}, "FAKE_NPROC="+c.nproc)
		n, _ := strconv.Atoi(c.shards)
		if code != 0 || len(runs) != n+1 {
			t.Fatalf("%q: exit %d runs %v\n%s", c.times, code, runs, out)
		}
		seen := map[string]int{}
		for _, r := range runs {
			for _, n := range strings.Split(strings.Trim(r, "^$()"),
				"|") {
				seen[n]++
			}
		}
		for _, n := range []string{"TestA", "TestB", "TestC", "TestD",
			"TestE", "TestF", "TestG", ".*"} {
			if seen[n] != 1 {
				t.Errorf("%q: %s ran %d: %v", c.times, n, seen[n], runs)
			}
		}
		cov, err := os.ReadFile(filepath.Join(dir, "cov.txt"))
		if err != nil || strings.Count(string(cov), "mode:") != 1 {
			t.Errorf("merged cover: %q %v", cov, err)
		}
		for _, w := range c.want {
			if !slices.Contains(runs, w) {
				t.Errorf("%q: want shard %s: %v", c.times, w, runs)
			}
		}
	}
}

// TC-224: a failing gate shard, or a failing others shard (FAIL_PAT
// .* matches only its pattern) run beside the gate shards (8 cores)
// or after them (1 core), fails the run and saves no times; a pass
// saves the times, and a bad shard count is refused before any test.
func TestGoShardsFailAndRefuse(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{{"TestB", "8"}, {".*", "8"}, {".*", "1"}} {
		dir, out, code, _ := runShards(t, "", []string{"ev.json", "",
			"1m", "2"}, "FAIL_PAT="+c[0], "FAKE_NPROC="+c[1])
		_, err := os.Stat(filepath.Join(dir, ".cache", "go-shards",
			"times.txt"))
		if code == 0 || err == nil {
			t.Fatalf("fail %v: %d kept=%v\n%s", c, code, err == nil, out)
		}
	}
	dir, out, code, _ := runShards(t, "", []string{"ev.json", "", "1m"})
	if code != 0 {
		t.Fatalf("default shards: exit %d\n%s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".cache", "go-shards",
		"times.txt")); err != nil {
		t.Errorf("a pass must save the test times: %v", err)
	}
	for _, n := range []string{"0", "00", "x", "-1"} {
		_, out, code, runs := runShards(t, "", []string{"ev.json", "",
			"1m", n})
		if code != 64 || len(runs) != 0 ||
			!strings.Contains(out, "bad shard count") {
			t.Errorf("shards %q: %d %v\n%s", n, code, runs, out)
		}
	}
}

// shardProcs replays DIR/proc.log. It fails when the processes running
// at once hold more than CORES GOMAXPROCS threads, when a run's
// GOMAXPROCS is not THREADS, -parallel is not 2 x GOMAXPROCS, or
// -timeout is not TO, or when the others shard (.*) runs without -p 1.
// It reports whether the others shard overlapped a gate shard (TC-224,
// REQ-00-131).
func shardProcs(t *testing.T, dir string, cores, threads int,
	to string) bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "proc.log"))
	if err != nil {
		t.Fatal(err)
	}
	live, sum, overlap := map[string]int{}, 0, false
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 2 && f[0] == "end":
			sum -= live[f[1]]
			delete(live, f[1])
		case len(f) == 6 && f[0] == "start":
			if f[5] != to {
				t.Errorf("want -timeout=%s: %q", to, line)
			}
			gmp, e1 := strconv.Atoi(f[2])
			par, e2 := strconv.Atoi(f[3])
			if e1 != nil || e2 != nil || gmp != threads || par != 2*gmp {
				t.Errorf("bad flags: %q", line)
			}
			if f[1] == ".*" && f[4] != "1" {
				t.Errorf("the others shard needs -p 1: %q", line)
			}
			_, others := live[".*"]
			if len(live) > 0 && (f[1] == ".*" || others) {
				overlap = true
			}
			live[f[1]] = gmp
			sum += gmp
			if sum > cores {
				t.Errorf("overcommit: %d threads on %d cores", sum,
					cores)
			}
		case len(f) != 0:
			t.Errorf("bad proc log line: %q", line)
		}
	}
	return overlap
}

// TC-224: the shard count is capped so the gate shards and the others
// shard fit the cores, the threads at once never pass the cores, and
// on one core the others shard runs after the gate shards, with each
// phase given half the timeout (1m gives 30s), so the run still ends
// within the timeout. With no SHARDS argument, cores/2 - 1 gate shards
// and the others shard run at 2 threads each: 12 cores give 6
// processes and 4 cores give 2. The largest timeout, 999999s, runs.
func TestGoShardsNoOvercommit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		cores, runs, threads int
		later                bool
		shards, arg, to      string
	}{{8, 4, 2, false, "3", "1m", "1m"}, {2, 2, 1, false, "3", "1m", "1m"},
		{1, 2, 1, true, "3", "1m", "30s"}, {12, 6, 2, false, "", "1m", "1m"},
		{4, 2, 2, false, "", "1m", "1m"}, {8, 8, 1, false, "08", "1m", "1m"},
		{8, 4, 2, false, "3", "999999s", "999999s"}} {
		args := []string{"ev.json", "", c.arg, c.shards}
		if c.shards == "" {
			args = args[:3]
		}
		dir, out, code, runs := runShards(t, "", args,
			fmt.Sprintf("FAKE_NPROC=%d", c.cores))
		if code != 0 || len(runs) != c.runs {
			t.Fatalf("cores %d: exit %d runs %v\n%s", c.cores, code,
				runs, out)
		}
		overlap := shardProcs(t, dir, c.cores, c.threads, c.to)
		if c.later && overlap {
			t.Errorf("cores %d: the others shard must run after the "+
				"gate shards", c.cores)
		}
	}
}

// TC-224: one gate shard (direct or core-capped) uses ^(Test|Fuzz|Example);
// 2+ shards enforce the 30000-char limit and name any core cap.
func TestGoShardsPatternTooLong(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{{"1", "4"}, {"3", "2"}} {
		_, out, code, runs := runShards(t, "", []string{"ev.json", "cov.txt",
			"1m", c[0]}, "LONG_TESTS=300", "FAKE_NPROC="+c[1])
		if code != 0 || len(runs) != 2 ||
			!slices.Contains(runs, "^(Test|Fuzz|Example)") {
			t.Fatalf("single %v: exit %d runs %v\n%s", c, code, runs, out)
		}
	}
	for _, c := range []struct{ shards, nproc, want string }{
		{"2", "8", "too long; raise the shard count."},
		{"3", "3",
			"too long; the shard count is capped at 2 by the cores."},
	} {
		_, out, code, runs := runShards(t, "", []string{"ev.json", "",
			"1m", c.shards}, "LONG_TESTS=600", "FAKE_NPROC="+c.nproc)
		want := "SHARD FAIL: the test-name pattern is " + c.want
		if code != 1 || len(runs) != 0 || !strings.Contains(out, want) {
			t.Fatalf("shards %s: %d %v\n%s", c.shards, code, runs, out)
		}
	}
}

// TC-224: a TERM, INT, or HUP sent to the script while its shards run
// stops every shard (none lives on or logs its end), removes the work
// folder, and exits 143, 130, or 129.
func TestGoShardsKillStopsShards(t *testing.T) {
	t.Parallel()
	for sig, want := range map[string]int{"TERM": 143, "INT": 130, "HUP": 129} {
		mark := filepath.Join(t.TempDir(), "hang")
		writeAt(t, filepath.Dir(mark), "hang", "x")
		dir, out, code, _ := runShards(t, "", []string{"ev.json", "",
			"1m", "2"}, "HANG_MARK="+mark, "KILL_AFTER=3", "KILL_SIG="+sig)
		raw, err := os.ReadFile(filepath.Join(dir, "proc.log"))
		if err != nil || strings.Count(string(raw), "start ") != 3 {
			t.Fatalf("%s: want 3 started shards: %q %v\n%s", sig, raw,
				err, out)
		}
		left, _ := filepath.Glob(filepath.Join(dir, "go-shards.*"))
		if code != want || strings.Contains(out, "alive") ||
			strings.Contains(string(raw), "end ") || len(left) != 0 {
			t.Fatalf("%s: exit %d work %v log %q\n%s", sig, code, left,
				raw, out)
		}
	}
}

// TC-224: two-shard patterns of 30000 chars run and 30001 fail before any
// test starts (each holds one Test* name and 39 760-digit TestLong*).
func TestGoShardsPatternLimit(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		head, tests string
		length      int
		ok          bool
	}{{"TestA", "TestA TestB", 30000, true},
		{"TestAB", "TestAB TestB", 30001, false}} {
		got := len("^()$") + len(c.head) + 39*(len("TestLong")+760) + 39
		if got != c.length {
			t.Fatalf("%s: pattern %d, want %d", c.head, got, c.length)
		}
		_, out, code, runs := runShards(t, "", []string{"ev.json", "",
			"1m", "2"}, "TESTS="+c.tests, "LONG_TESTS=78", "LONG_W=760",
			"FAKE_NPROC=8")
		if c.ok {
			if code != 0 || len(runs) != 3 || len(runs[1]) != c.length ||
				len(runs[2]) != c.length {
				t.Fatalf("%d: %d runs=%d\n%s", c.length, code, len(runs), out)
			}
			continue
		}
		if code != 1 || len(runs) != 0 ||
			!strings.Contains(out, "test-name pattern is too long") {
			t.Fatalf("%d: %d runs=%d\n%s", c.length, code, len(runs), out)
		}
	}
}

// TC-224: a timeout that is not <N>m or <N>s exits 64 before any go
// test runs, on every path.
func TestGoShardsBadTimeout(t *testing.T) {
	t.Parallel()
	for _, to := range []string{"20x", "m", "0m", "1h", "-5s", "1.5m",
		"1000000m"} {
		dir, out, code, runs := runShards(t, "", []string{"ev.json", "",
			to, "3"})
		if _, err := os.Stat(filepath.Join(dir, "proc.log")); code != 64 ||
			len(runs) != 0 || err == nil ||
			!strings.Contains(out, "SHARD FAIL: bad timeout.") {
			t.Errorf("timeout %q: exit %d runs %v\n%s", to, code, runs,
				out)
		}
	}
}
