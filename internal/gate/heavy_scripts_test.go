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

// runHeavyScript runs scripts/<script> (or an absolute script path)
// in a new folder with a stand-in program, first on the PATH, that
// writes each call to calls.txt and prints REPLY_<word> when its second
// word matches. It returns the calls, output, and exit code.
func runHeavyScript(t *testing.T, script, fake string, args []string,
	env ...string) (string, string, int) {
	t.Helper()
	return runHeavyScriptIn(t, t.TempDir(), script, fake, args, env...)
}

// runHeavyScriptIn runs scripts/<script> (or an absolute script path)
// inside a folder prepared by the caller.
func runHeavyScriptIn(t *testing.T, dir, script, fake string,
	args []string, env ...string) (string, string, int) {
	t.Helper()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls.txt")
	body := "#!/bin/bash\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\n" +
		"for a in \"$@\"; do printf 'ARG:<%s>\\n' \"$a\" >> \"$CALLS\"; " +
		"done\ncase \"${1:-}\" in \"\" | *[!a-z]*) ;; *)\n" +
		"  f=\"FAILFIRST_$1\"; [ -n \"${!f:-}\" ] && exit 3 ;; esac\n" +
		"case \" $* \" in *\" -fuzz=\"*) " +
		"[ -n \"${FAILFUZZ:-}\" ] && exit 4 ;; esac\n" +
		"case \" $* \" in *\" -list \"*) printf '%b' " +
		"\"${REPLY_LIST:-}\"; exit 0 ;; esac\n" +
		"if [ \"${1:-}\" = \"api\" ]; then\n" +
		"  case \" $* \" in *\" --slurp \"*\" --jq \"*) exit 1 ;; esac\n" +
		"  [ -n \"${FAIL_api:-}\" ] && exit 1\n" +
		"  printf '%b' \"${REPLY_api:-}\"; exit 0\n" +
		"fi\n" +
		"case \"${2:-}\" in \"\" | *[!a-z]*) exit 0 ;; esac\n" +
		"f=\"FAIL_$2\"; [ -n \"${!f:-}\" ] && exit 1\n" +
		"r=\"REPLY_$2\"; printf '%b' \"${!r:-}\"\n"
	if err := os.WriteFile(filepath.Join(bin, fake), []byte(body),
		0o700); err != nil {
		t.Fatal(err)
	}
	target := script
	if !filepath.IsAbs(script) {
		target = repoScript(t, script)
	}
	// Parallel Windows Git Bash shards contend on forks; 3m bounds hung runs.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t), append([]string{target},
		args...)...)
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(), append([]string{"CALLS=" + log,
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")},
		env...)...)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("%s: %v", script, err)
	}
	calls, _ := os.ReadFile(log)
	return string(calls), string(out), code
}

// heavyFreeEnv is this process's setting without the values the heavy
// workflow sets, so a test run inside a heavy job sees only its own.
func heavyFreeEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		// GIT_* from a hook (GIT_DIR, GIT_OBJECT_DIRECTORY) would point
		// the script at the outer repo, so they are dropped too.
		return strings.HasPrefix(strings.ToUpper(k), "GIT_") ||
			strings.HasPrefix(k, "GITHUB_") ||
			strings.HasPrefix(k, "REPLY_") ||
			strings.HasPrefix(k, "FAIL") || k == "MODE" ||
			k == "PKGS" || k == "RESULTS" || k == "REASON" ||
			k == "FILES" || k == "CALLS"
	})
}

// reportEnv is the GitHub setting the report script needs.
var reportEnv = []string{"GITHUB_ACTIONS=true", "GITHUB_SHA=c0ffee",
	"GITHUB_SERVER_URL=https://example.test", "GITHUB_REPOSITORY=o/r",
	"GITHUB_RUN_ID=42", "MODE=scoped", "REASON=because",
	"FILES=modules/x/a.go"}

// without drops one KEY=value from env.
func without(env []string, key string) []string {
	return slices.DeleteFunc(append([]string{}, env...), func(kv string) bool {
		return strings.HasPrefix(kv, key+"=")
	})
}

// TC-175: one issue per failed job; a repeat comments on the open
// issue, or reopens a closed one; nothing runs outside GitHub.
func TestHeavyReportIssues(t *testing.T) {
	t.Parallel()
	two := "RESULTS=scope=success heavy=failure fuzz=cancelled e2e=skipped"
	calls, out, code := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, two)...)
	ok := code == 0 && strings.Count(calls, "issue create") == 2 &&
		strings.Count(calls, "--label ci-failure,heavy,severity:high") ==
			2 && !strings.Contains(calls, "failed: e2e")
	for _, w := range []string{"--label ci-failure --json",
		"[CI] Heavy job failed: heavy", "[CI] Heavy job failed: fuzz",
		"c0ffee", "Scope: scoped (because)", "modules/x/a.go",
		"Mutation reports: none",
		"https://example.test/o/r/actions/runs/42"} {
		ok = ok && strings.Contains(calls, w)
	}
	for _, l := range []string{"ci-failure", "heavy", "severity:high",
		"held-for-owner"} {
		ok = ok && strings.Contains(calls, "label create "+l+
			" --repo o/r --force")
	}
	if !ok {
		t.Fatalf("two failed jobs: exit %d\n%s\n%s", code, calls, out)
	}
	testReportOneIssue(t)
	testReportFailures(t)
}

// testReportOneIssue checks the mutation summary, with a report named
// after its shard (E-140), and the repeat cases for one failed job.
func testReportOneIssue(t *testing.T) {
	t.Helper()
	one := "RESULTS=heavy=failure"
	dir := t.TempDir()
	writeAt(t, dir, "reports/gremlins-2-1-internal_gate.json",
		"{\"test_efficacy\":97.5,\"mutations_coverage\":98.25}\n")
	writeAt(t, dir, "reports/bad.json", "{}\n")
	calls, _, code := runHeavyScriptIn(t, dir, "heavy-report.sh", "gh", nil,
		append(reportEnv, one)...)
	g := "gremlins-2-1-internal_gate: efficacy 97.5%, " +
		"mutant coverage 98.25%;"
	b := "bad: efficacy unknown%, mutant coverage unknown%;"
	if code != 0 || !strings.Contains(calls, g) ||
		!strings.Contains(calls, b) {
		t.Fatalf("mutation report: exit %d\n%s", code, calls)
	}
	testReportHeldLabel(t, one)
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, "REPLY_list=7",
			"REPLY_view=CLOSED ci-failure")...)
	if code != 0 || !strings.Contains(calls, "issue reopen 7") ||
		!strings.Contains(calls, "issue comment 7") ||
		strings.Contains(calls, "--remove-label held-for-owner") ||
		!strings.Contains(calls, "--state all") {
		t.Fatalf("closed issue: exit %d\n%s", code, calls)
	}
	if _, _, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, `REPLY_list=7\n8`)...); k != 1 {
		t.Fatalf("two issues with one title: exit %d, want 1", k)
	}
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		"GITHUB_ACTIONS=true", one, "GITHUB_SHA=c0ffee",
		"GITHUB_SERVER_URL=https://example.test",
		"GITHUB_REPOSITORY=o/r", "GITHUB_RUN_ID=42")
	if code != 0 || !strings.Contains(calls,
		"Scope: unknown (the scope job failed; read its log)") ||
		!strings.Contains(calls,
			"Changed files: not listed (the scope job failed") {
		t.Fatalf("unknown scope: exit %d\n%s", code, calls)
	}
}

func testReportHeldLabel(t *testing.T, one string) {
	t.Helper()
	rmLbl := "issue edit 7 --repo o/r --remove-label held-for-owner"
	run := func(extra ...string) (string, int) {
		c, _, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
			append(append([]string{}, reportEnv...), extra...)...)
		return c, k
	}
	c, k := run(one, "REPLY_list=7", "REPLY_view=OPEN held-for-owner")
	if k != 0 || strings.Contains(c, "create --repo") ||
		strings.Contains(c, "issue reopen 7") ||
		!strings.Contains(c, "issue comment 7") ||
		!strings.Contains(c, rmLbl) {
		t.Fatalf("open held issue: exit %d\n%s", k, c)
	}
	c, k = run(one, "REPLY_list=7",
		"REPLY_view=OPEN ci-failure,HELD-FOR-OWNER,heavy")
	if k != 0 || !strings.Contains(c, rmLbl) ||
		!strings.Contains(c, "--json state,labels") ||
		!strings.Contains(c, "ascii_downcase") {
		t.Fatalf("uppercase multi-label held: exit %d\n%s", k, c)
	}
	if _, k := run(one, "REPLY_list=7", "REPLY_view=OPEN held-for-owner",
		"FAIL_edit=1"); k != 1 {
		t.Fatalf("remove-label error must fail: exit %d, want 1", k)
	}
	c, k = run("RESULTS=heavy=cancelled", "REPLY_list=7",
		"REPLY_view=OPEN held-for-owner")
	if k != 0 || strings.Contains(c, "--remove-label held-for-owner") ||
		!strings.Contains(c, "issue comment 7") {
		t.Fatalf("cancel must keep held label: exit %d\n%s", k, c)
	}
}

// TC-175: benchmarks run once for each scoped package, or skip.
func TestHeavyBenchScope(t *testing.T) {
	t.Parallel()
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS=./a ./b")
	if code != 0 || !strings.Contains(calls,
		"test -run=^$ -bench=. -benchtime=1x ./a ./b\n") {
		t.Fatalf("scoped bench: exit %d\n%s", code, calls)
	}
	if c, out, k := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS="); k != 0 || c != "" || !strings.Contains(out, "skipped") {
		t.Fatalf("empty bench: exit %d %q %q", k, c, out)
	}
	if _, _, k := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		"GITHUB_ACTIONS=", "PKGS=./a"); k != 2 {
		t.Fatalf("outside GitHub: exit %d, want 2", k)
	}
	if _, _, k := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS=./a", "FAILFIRST_test=1"); k == 0 {
		t.Fatal("a failing benchmark run must fail the pass")
	}
}

// TC-175: every fuzz target in each scoped package runs, or the pass
// fails when the targets cannot be listed.
func TestHeavyFuzzScope(t *testing.T) {
	t.Parallel()
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a ./b", "REPLY_LIST=FuzzA\\nFuzzB\\n")
	if code != 0 || !strings.Contains(calls, "test ./a -list ^Fuzz\n") ||
		!strings.Contains(calls, "test ./b -list ^Fuzz\n") ||
		!strings.Contains(calls, "test ./a -run=^$ -fuzz=^FuzzA$ "+
			"-fuzztime=60s\n") ||
		!strings.Contains(calls, "test ./b -run=^$ -fuzz=^FuzzB$ "+
			"-fuzztime=60s\n") {
		t.Fatalf("scoped fuzz: exit %d\n%s", code, calls)
	}
	if c, out, k := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS="); k != 0 || c != "" ||
		!strings.Contains(out, "skipped") {
		t.Fatalf("empty fuzz: exit %d %q %q", k, c, out)
	}
	if _, _, k := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a", "FAILFIRST_test=1"); k != 1 {
		t.Fatalf("failed list: exit %d, want 1", k)
	}
	if _, _, k := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a", "REPLY_LIST=FuzzA\\n",
		"FAILFUZZ=1"); k == 0 {
		t.Fatal("a failing fuzz run must fail the pass")
	}
	if _, _, k := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "PKGS=./a"); k != 2 {
		t.Fatalf("missing mode: exit %d, want 2", k)
	}
}

// testReportFailures checks that every failed gh call fails the script
// and that a run outside GitHub does nothing.
func testReportFailures(t *testing.T) {
	t.Helper()
	one := "RESULTS=heavy=failure"
	for _, r := range []string{"RESULTS=bad$job=failure", "RESULTS=heavy"} {
		if c, _, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
			append(reportEnv, r)...); k != 1 || strings.Contains(c, "issue") {
			t.Fatalf("%s: exit %d\n%s", r, k, c)
		}
	}
	for _, fail := range [][]string{{"FAIL_list=1"}, {"FAIL_create=1"},
		{"REPLY_list=7", "FAIL_view=1"},
		{"REPLY_list=7", "REPLY_view=CLOSED", "FAIL_reopen=1"},
		{"REPLY_list=7", "REPLY_view=OPEN", "FAIL_comment=1"}} {
		if _, _, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
			append(append(reportEnv, one), fail...)...); k != 1 {
			t.Errorf("gh failing with %v: exit %d, want 1", fail, k)
		}
	}
	base := append(append([]string{}, reportEnv...), one)
	for _, key := range []string{"RESULTS", "GITHUB_SHA",
		"GITHUB_SERVER_URL", "GITHUB_REPOSITORY", "GITHUB_RUN_ID"} {
		if c, out, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
			without(base, key)...); k != 2 || c != "" ||
			!strings.Contains(out, key) {
			t.Errorf("without %s: exit %d %q %q", key, k, c, out)
		}
	}
	env := append(without(reportEnv, "GITHUB_ACTIONS"),
		"GITHUB_ACTIONS=false", one)
	if c, out, k := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		env...); k != 2 || c != "" ||
		!strings.Contains(out, "only on GitHub") {
		t.Fatalf("outside GitHub: exit %d %q %q", k, c, out)
	}
}

// TC-175: the race and integration passes test the scope, or every
// package in a full run, and check every scoped test ran.
func TestHeavyGoScope(t *testing.T) {
	t.Parallel()
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a ./b")
	if code != 0 || !strings.Contains(calls,
		"test -json -race -count=1 -timeout=30m ./a ./b\n") ||
		!strings.Contains(calls, "run ./cmd/lm-gate gotest "+
			"--only ./a ./b .cache/race.json") ||
		!strings.Contains(calls, "ARG:<./a ./b>") {
		t.Fatalf("scoped race: exit %d\n%s", code, calls)
	}
	calls, _, code = runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"integration"}, on, "MODE=full", "PKGS=./a")
	if code != 0 || !strings.Contains(calls,
		"test -json -tags=integration -count=1 -timeout=30m ./...") ||
		!strings.Contains(calls,
			"gotest --tags integration .cache/integration.json") {
		t.Fatalf("full integration: exit %d\n%s", code, calls)
	}
	if c, _, k := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a",
		"FAILFIRST_test=1"); k == 0 ||
		!strings.Contains(c, "gotest --only ./a") {
		t.Fatalf("failing go test: exit %d\n%s", k, c)
	}
	if _, _, k := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a",
		"FAILFIRST_run=1"); k == 0 {
		t.Fatal("a failing gotest check must fail the pass")
	}
	if c, out, k := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS="); k != 0 ||
		c != "" || !strings.Contains(out, "skipped") {
		t.Fatalf("empty scope: exit %d %q %q", k, c, out)
	}
	for _, c := range []struct {
		args, env []string
		want      int
	}{
		{[]string{"race"}, []string{on}, 2},
		{[]string{"race"}, []string{on, "MODE=odd"}, 2},
		{[]string{"lint"}, []string{on, "MODE=full"}, 64},
		{nil, []string{on, "MODE=full"}, 64},
		{[]string{"race"}, []string{"GITHUB_ACTIONS=", "MODE=full"}, 2},
	} {
		if c0, _, k := runHeavyScript(t, "heavy-go.sh", "go", c.args,
			c.env...); k != c.want || c0 != "" {
			t.Errorf("%v %v: exit %d, calls %q", c.args, c.env, k, c0)
		}
	}
}

// TestHeavyFlakyScope verifies flaky mode runs -shuffle=on -count=3 and
// refuses to run outside GitHub Actions.
func TestHeavyFlakyScope(t *testing.T) {
	t.Parallel()
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"flaky"}, on, "MODE=scoped", "PKGS=./a")
	if code != 0 || !strings.Contains(calls,
		"test -json -shuffle=on -count=3 -timeout=30m ./a\n") ||
		!strings.Contains(calls,
			"run ./cmd/lm-gate gotest --only ./a .cache/flaky.json") {
		t.Fatalf("scoped flaky: exit %d\n%s", code, calls)
	}
	if c, _, k := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"flaky"}, "GITHUB_ACTIONS=", "MODE=full"); k != 2 ||
		c != "" {
		t.Fatalf("flaky outside GH: exit %d %q", k, c)
	}
}
