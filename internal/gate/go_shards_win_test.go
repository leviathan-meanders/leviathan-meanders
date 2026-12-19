// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGoShardsWindowsCap verifies via a fake uname on PATH that
// Windows (MINGW*, MSYS*, CYGWIN*) caps default gate shards at 3 when
// SHARDS is omitted or empty, sets -parallel to threads
// unconditionally on Windows, honors explicit SHARDS up to the core
// cap, handles 1-core sequential split, and keeps Linux defaults.
// Failure of uname -s is tested in TestGoShardsUnameFailure.
// Covers REQ-00-131, TC-224, E-139.
// Example: on 12 cores, 5 default gate lanes shrink to 3 on Windows.
func TestGoShardsWindowsCap(t *testing.T) {
	cases := []struct {
		name     string
		unameOut string
		cores    int
		passArg4 bool
		shards   string
		extra    []string
		wantRuns int
		wantTh   int
		wantPar  int
		wantTO   string
	}{
		{"mingw_12_def", "MINGW64_NT-10.0", 12, false, "", nil, 4, 3, 3, "1m"},
		{"mingw_10_def", "MINGW64_NT-10.0", 10, false, "", nil, 4, 2, 2, "1m"},
		{"mingw_8_exact", "MINGW64_NT-10.0", 8, false, "", nil, 4, 2, 2, "1m"},
		{"mingw_4_below", "MINGW64_NT-10.0", 4, false, "", nil, 2, 2, 2, "1m"},
		{"mingw_1_core", "MINGW64_NT-10.0", 1, false, "", nil, 2, 1, 1, "30s"},
		{"mingw_12_empty", "MINGW64_NT-10.0", 12, true, "", nil, 4, 3, 3, "1m"},
		{"mingw_12_arg6", "MINGW64_NT-10.0", 12, true, "6", nil, 7, 1, 1, "1m"},
		{"mingw_12_over", "MINGW64_NT-10.0", 12, true, "20",
			[]string{"LONG_TESTS=12", "LONG_W=4"}, 12, 1, 1, "1m"},
		{"msys_12_def", "MSYS_NT-10.0", 12, false, "", nil, 4, 3, 3, "1m"},
		{"cygwin_12_def", "CYGWIN_NT-10.0", 12, false, "", nil, 4, 3, 3, "1m"},
		{"linux_12_def", "Linux", 12, false, "", nil, 6, 2, 4, "1m"},
	}
	basePath := os.Getenv("PATH")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			uDir := t.TempDir()
			body := fmt.Sprintf("#!/bin/bash\necho %q\n", c.unameOut)
			writeAt(t, uDir, "bin/uname", body)
			uBin := filepath.Join(uDir, "bin")
			t.Setenv("PATH", uBin+string(os.PathListSeparator)+basePath)
			args := []string{"ev.json", "", "1m"}
			if c.passArg4 {
				args = append(args, c.shards)
			}
			env := append([]string{fmt.Sprintf("FAKE_NPROC=%d", c.cores)},
				c.extra...)
			dir, out, code, runs := runShards(t, "", args, env...)
			if code != 0 || len(runs) != c.wantRuns {
				t.Fatalf("%s: exit %d runs=%d want=%d\n%s",
					c.name, code, len(runs), c.wantRuns, out)
			}
			shardProcs(t, dir, c.cores, c.wantTh, c.wantPar, c.wantTO)
		})
	}
}

// TestGoShardsUnameFailure verifies go-shards.sh exits 1 with the
// documented SHARD FAIL and fix lines when uname fails or prints empty.
func TestGoShardsUnameFailure(t *testing.T) {
	basePath := os.Getenv("PATH")
	const wantErr = "SHARD FAIL: cannot detect OS (uname -s failed)."
	const wantFix = "fix: install coreutils on PATH, then retry."
	for _, tc := range []struct {
		name string
		body string
	}{
		{"uname_exit1", "#!/bin/bash\nexit 1\n"},
		{"uname_empty", "#!/bin/bash\necho ''\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			uDir := t.TempDir()
			writeAt(t, uDir, "bin/uname", tc.body)
			uBin := filepath.Join(uDir, "bin")
			t.Setenv("PATH", uBin+string(os.PathListSeparator)+basePath)
			_, out, code, runs := runShards(t, "",
				[]string{"ev.json", "", "1m"}, "FAKE_NPROC=12")
			if code != 1 || len(runs) != 0 ||
				!strings.Contains(out, wantErr) ||
				!strings.Contains(out, wantFix) {
				t.Fatalf("%s: exit %d runs=%d\n%s",
					tc.name, code, len(runs), out)
			}
		})
	}
}

// TestGoShardsBoundsAndOverflow verifies SHARDS rejects 7+ digit and
// 64-bit-overflow values with exit 64 and exact Repair text, while
// accepting leading-zero and upper-bound 6-digit values (REQ-00-131).
func TestGoShardsBoundsAndOverflow(t *testing.T) {
	t.Parallel()
	const wantErr = "SHARD FAIL: bad shard count."
	const wantFix = "fix: pass a whole number from 1 to 999999 for SHARDS."
	for _, bad := range []string{
		"1000000", "9223372036854775808", "18446744073709551617",
	} {
		_, out, code, runs := runShards(t, "",
			[]string{"ev.json", "", "1m", bad}, "FAKE_NPROC=12")
		if code != 64 || len(runs) != 0 ||
			!strings.Contains(out, wantErr) ||
			!strings.Contains(out, wantFix) {
			t.Errorf("SHARDS=%s: exit %d runs=%d\n%s",
				bad, code, len(runs), out)
		}
	}
	_, out, code, runs := runShards(t, "",
		[]string{"ev.json", "", "1m", "000001"}, "FAKE_NPROC=12")
	if code != 0 || len(runs) != 2 {
		t.Fatalf("SHARDS=000001: exit %d runs=%d\n%s",
			code, len(runs), out)
	}
	_, out, code, runs = runShards(t, "",
		[]string{"ev.json", "", "1m", "999999"}, "FAKE_NPROC=4")
	if code != 0 || len(runs) != 4 {
		t.Fatalf("SHARDS=999999: exit %d runs=%d\n%s",
			code, len(runs), out)
	}
}

type shardFailCase struct {
	name  string
	stubs map[string]string
	args  []string
	extra []string
	want  int
	msgs  []string
}

// failureCases lists the shell, go, and validation failure cases for
// TestGoShardsFailureMessages (REQ-00-131, TC-224).
func failureCases() []shardFailCase {
	listFail := strings.Replace(fakeShardGo,
		"echo ok; exit 0", "echo boom >&2; exit 1", 1)
	pkgFail := strings.Replace(fakeShardGo,
		"printf 'x/internal/gate\\nx/other\\n'; exit 0",
		"echo pkgboom >&2; exit 1", 1)
	return []shardFailCase{
		{"empty_events", nil, []string{"", "", "1m"}, nil, 1,
			[]string{"events file"}},
		{"empty_timeout", nil, []string{"ev.json", "", ""}, nil, 1,
			[]string{"timeout"}},
		{"mktemp_fail", map[string]string{
			"mktemp": "#!/bin/bash\nexit 1\n"},
			[]string{"ev.json", "", "1m"}, nil, 1,
			[]string{"SHARD FAIL: cannot create temp folder.",
				"fix: check TMPDIR permissions and disk space, " +
					"then retry."}},
		{"list_tests_fail", map[string]string{"go": listFail},
			[]string{"ev.json", "", "1m"}, nil, 1,
			[]string{"SHARD FAIL: cannot list the tests of " +
				"./internal/gate.",
				"fix: fix the compile error above, then retry."}},
		{"list_tests_empty", nil, []string{"ev.json", "", "1m"},
			[]string{"TESTS="}, 1,
			[]string{"SHARD FAIL: ./internal/gate lists no tests.",
				"fix: add or restore tests in ./internal/gate, " +
					"then retry."}},
		{"list_pkgs_fail", map[string]string{"go": pkgFail},
			[]string{"ev.json", "", "1m"}, nil, 1,
			[]string{"SHARD FAIL: cannot list Go packages.",
				"fix: fix the Go error above, then retry."}},
		{"bad_timeout", nil, []string{"ev.json", "", "20x"}, nil, 64,
			[]string{"SHARD FAIL: bad timeout.",
				"fix: pass <N>m or <N>s with N from 1 to 999999."}},
		{"pattern_capped", nil, []string{"ev.json", "", "1m", "20"},
			[]string{"FAKE_NPROC=3", "LONG_TESTS=600"}, 1,
			[]string{"the shard count is capped at 2 by the cores.",
				"fix: use a host with more cores or shorten test names."}},
		{"pattern_uncapped", nil, []string{"ev.json", "", "1m", "2"},
			[]string{"FAKE_NPROC=8", "LONG_TESTS=600"}, 1,
			[]string{"raise the shard count.",
				"fix: pass a higher SHARDS value (up to your core cap)."}},
	}
}

// TestGoShardsFailureMessages verifies exact exit codes, SHARD FAIL
// lines, and fix: Repair messages across shell and go failure paths
// (REQ-00-131, TC-224).
func TestGoShardsFailureMessages(t *testing.T) {
	t.Parallel()
	for _, c := range failureCases() {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			_, out, code, _ := runShardsIn(t, t.TempDir(), "",
				c.stubs, c.args, c.extra...)
			if code != c.want {
				t.Fatalf("%s: exit %d, want %d\n%s",
					c.name, code, c.want, out)
			}
			for _, m := range c.msgs {
				if !strings.Contains(out, m) {
					t.Errorf("%s: missing %q in:\n%s", c.name, m, out)
				}
			}
		})
	}
}

// TestGoShardsMergeFailures verifies exact exit codes, SHARD FAIL
// lines, and fix: Repair messages when merging EVENTS or COVER fails,
// including missing shard 0 coverage (REQ-00-131, TC-224, E-139).
func TestGoShardsMergeFailures(t *testing.T) {
	t.Parallel()
	noCov := strings.Replace(fakeShardGo,
		`cov="${a#-coverprofile=}"`, `cov=""`, 1)
	tailFail := "#!/bin/bash\nexit 1\n"
	cases := []struct {
		name  string
		mkDir string
		stubs map[string]string
		args  []string
		msgs  []string
	}{
		{"events_dir", "evdir", nil, []string{"evdir", "", "1m"},
			[]string{"SHARD FAIL: cannot write merged events file.",
				"fix: check EVENTS permissions and disk space, then retry."}},
		{"missing_cov0", "", map[string]string{"go": noCov},
			[]string{"ev.json", "cov.out", "1m"},
			[]string{"SHARD FAIL: missing shard 0 coverage file.",
				"fix: inspect the failing shard output in EVENTS, " +
					"then retry."}},
		{"cover_head_dir", "covdir", nil,
			[]string{"ev.json", "covdir", "1m"},
			[]string{"SHARD FAIL: cannot write merged coverage file.",
				"fix: check COVER permissions and disk space, then retry."}},
		{"cover_tail_fail", "", map[string]string{"tail": tailFail},
			[]string{"ev.json", "cov.out", "1m"},
			[]string{"SHARD FAIL: cannot write merged coverage file.",
				"fix: check COVER permissions and disk space, then retry."}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if c.mkDir != "" {
				if err := os.MkdirAll(filepath.Join(dir, c.mkDir),
					0o755); err != nil {
					t.Fatal(err)
				}
			}
			_, out, code, _ := runShardsIn(t, dir, "", c.stubs, c.args,
				"FAKE_NPROC=4")
			if code != 1 {
				t.Fatalf("%s: exit %d, want 1\n%s", c.name, code, out)
			}
			for _, m := range c.msgs {
				if !strings.Contains(out, m) {
					t.Errorf("%s: missing %q in:\n%s", c.name, m, out)
				}
			}
		})
	}
}
