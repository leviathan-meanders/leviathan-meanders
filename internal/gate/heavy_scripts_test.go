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

// runHeavyScript runs scripts/NAME in a new folder with a stand-in
// program, first on the PATH, that writes each call to calls.txt and
// prints REPLY_<word> for a call whose second word matches. It returns
// the calls, the output, and the exit code.
func runHeavyScript(t *testing.T, name, fake string, args []string,
	env ...string) (string, string, int) {
	t.Helper()
	return runHeavyScriptIn(t, t.TempDir(), name, fake, args, env...)
}

// runHeavyScriptIn is runHeavyScript in a folder the test prepared.
func runHeavyScriptIn(t *testing.T, dir, name, fake string,
	args []string, env ...string) (string, string, int) {
	t.Helper()
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "calls.txt")
	body := "#!/usr/bin/env bash\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\n" +
		"for a in \"$@\"; do printf 'ARG:<%s>\\n' \"$a\" >> \"$CALLS\"; " +
		"done\n" +
		"case \"${1:-}\" in \"\" | *[!a-z]*) ;; *)\n" +
		"  f=\"FAILFIRST_$1\"\n" +
		"  if [ -n \"${!f:-}\" ]; then exit 3; fi ;; esac\n" +
		"case \" $* \" in *\" -fuzz=\"*) f=\"FAILFUZZ\"; " +
		"if [ -n \"${!f:-}\" ]; then exit 4; fi ;; esac\n" +
		"case \" $* \" in *\" -list \"*) printf '%b' " +
		"\"${REPLY_LIST:-}\"; exit 0 ;; esac\n" +
		"case \"${2:-}\" in \"\" | *[!a-z]*) exit 0 ;; esac\n" +
		"f=\"FAIL_$2\"\nif [ -n \"${!f:-}\" ]; then exit 1; fi\n" +
		"r=\"REPLY_$2\"\nprintf '%b' \"${!r:-}\"\n"
	if err := os.WriteFile(filepath.Join(bin, fake), []byte(body),
		0o700); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs(filepath.Join("..", "..", "scripts", name))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t), append([]string{script},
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
		t.Fatalf("%s: %v", name, err)
	}
	calls, _ := os.ReadFile(log)
	return string(calls), string(out), code
}

// heavyFreeEnv is this process's setting without the values the heavy
// workflow sets, so a test run inside a heavy job sees only its own.
func heavyFreeEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch {
		case strings.HasPrefix(k, "GITHUB_"), strings.HasPrefix(k,
			"REPLY_"), strings.HasPrefix(k, "FAIL"):
		case k == "MODE", k == "PKGS", k == "RESULTS", k == "REASON",
			k == "FILES", k == "CALLS":
		default:
			out = append(out, kv)
		}
	}
	return out
}

// reportEnv is the GitHub setting the report script needs.
var reportEnv = []string{"GITHUB_ACTIONS=true", "GITHUB_SHA=c0ffee",
	"GITHUB_SERVER_URL=https://example.test", "GITHUB_REPOSITORY=o/r",
	"GITHUB_RUN_ID=42", "MODE=scoped", "REASON=because",
	"FILES=modules/x/a.go"}

// without drops one KEY=value from env.
func without(env []string, key string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, key+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// TC-175: one issue per failed job; a repeat comments on the open
// issue, or reopens a closed one; nothing runs outside GitHub.
func TestHeavyReportIssues(t *testing.T) {
	two := "RESULTS=scope=success heavy=failure fuzz=cancelled e2e=skipped"
	calls, out, code := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, two)...)
	if code != 0 || strings.Count(calls, "issue create") != 2 ||
		strings.Count(calls, "--label ci-failure,heavy,severity:high") !=
			2 ||
		!strings.Contains(calls, "--label ci-failure --json") ||
		!strings.Contains(calls, "[CI] Heavy job failed: heavy") ||
		!strings.Contains(calls, "[CI] Heavy job failed: fuzz") ||
		strings.Contains(calls, "failed: e2e") ||
		!strings.Contains(calls, "c0ffee") ||
		!strings.Contains(calls, "Scope: scoped (because)") ||
		!strings.Contains(calls, "label create ci-failure --repo "+
			"o/r --force") ||
		!strings.Contains(calls, "label create heavy --repo o/r --force") ||
		!strings.Contains(calls, "label create severity:high --repo "+
			"o/r --force") ||
		!strings.Contains(calls, "label create held-for-owner --repo "+
			"o/r --force") ||
		!strings.Contains(calls, "modules/x/a.go") ||
		!strings.Contains(calls, "Mutation reports: none") ||
		!strings.Contains(calls, "https://example.test/o/r/actions/runs/42") {
		t.Fatalf("two failed jobs: exit %d\n%s\n%s", code, calls, out)
	}
	testReportOneIssue(t)
	testReportFailures(t)
}

// testReportOneIssue checks the mutation summary and the repeat cases
// for one failed job.
func testReportOneIssue(t *testing.T) {
	t.Helper()
	one := "RESULTS=heavy=failure"
	// Each mutation report is summed up in the issue by its name.
	dir := t.TempDir()
	// Gremlins v0.8.0 writes compact JSON, with no space after ":".
	writeAt(t, dir, "reports/gremlins-1-internal_gate.json",
		"{\"test_efficacy\":97.5,\"mutations_coverage\":98.25}\n")
	writeAt(t, dir, "reports/bad.json", "{}\n")
	calls, _, code := runHeavyScriptIn(t, dir, "heavy-report.sh", "gh", nil,
		append(reportEnv, one)...)
	if code != 0 || !strings.Contains(calls, "gremlins-1-internal_gate: "+
		"efficacy 97.5%, mutant coverage 98.25%;") ||
		!strings.Contains(calls, "bad: efficacy unknown%, "+
			"mutant coverage unknown%;") {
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
	_, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, `REPLY_list=7\n8`)...)
	if code != 1 {
		t.Fatalf("two issues with one title: exit %d, want 1", code)
	}
	// A missing mode and reason read as unknown in the issue body.
	env := []string{"GITHUB_ACTIONS=true", one, "GITHUB_SHA=c0ffee",
		"GITHUB_SERVER_URL=https://example.test",
		"GITHUB_REPOSITORY=o/r", "GITHUB_RUN_ID=42"}
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		env...)
	if code != 0 || !strings.Contains(calls,
		"Scope: unknown (the scope job failed; read its log)") ||
		!strings.Contains(calls,
			"Changed files: not listed (the scope job failed") {
		t.Fatalf("unknown scope: exit %d\n%s", code, calls)
	}
}

func testReportHeldLabel(t *testing.T, one string) {
	t.Helper()
	calls, _, code := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, "REPLY_list=7",
			"REPLY_view=OPEN held-for-owner")...)
	if code != 0 || strings.Contains(calls, "create --repo") ||
		strings.Contains(calls, "issue reopen 7") ||
		!strings.Contains(calls, "issue comment 7") ||
		!strings.Contains(calls, "issue edit 7 --repo o/r "+
			"--remove-label held-for-owner") {
		t.Fatalf("open held issue: exit %d\n%s", code, calls)
	}
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, "REPLY_list=7",
			"REPLY_view=OPEN ci-failure,HELD-FOR-OWNER,heavy")...)
	if code != 0 || !strings.Contains(calls, "issue edit 7 --repo o/r "+
		"--remove-label held-for-owner") ||
		!strings.Contains(calls, "--json state,labels") ||
		!strings.Contains(calls, "ascii_downcase") {
		t.Fatalf("uppercase multi-label held issue: exit %d\n%s",
			code, calls)
	}
	_, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, one, "REPLY_list=7",
			"REPLY_view=OPEN held-for-owner", "FAIL_edit=1")...)
	if code != 1 {
		t.Fatalf("remove-label error must fail: exit %d, want 1", code)
	}
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, "RESULTS=heavy=cancelled", "REPLY_list=7",
			"REPLY_view=OPEN held-for-owner")...)
	if code != 0 ||
		strings.Contains(calls, "--remove-label held-for-owner") ||
		!strings.Contains(calls, "issue comment 7") {
		t.Fatalf("cancel must keep the held label: exit %d\n%s",
			code, calls)
	}
}

// TC-175: benchmarks run once for each scoped package, or skip.
func TestHeavyBenchScope(t *testing.T) {
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS=./a ./b")
	if code != 0 || !strings.Contains(calls,
		"test -run=^$ -bench=. -benchtime=1x ./a ./b\n") {
		t.Fatalf("scoped bench: exit %d\n%s", code, calls)
	}
	calls, out, code := runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS=")
	if code != 0 || calls != "" || !strings.Contains(out, "skipped") {
		t.Fatalf("empty bench: exit %d %q %q", code, calls, out)
	}
	_, _, code = runHeavyScript(t, "heavy-bench.sh", "go", nil,
		"GITHUB_ACTIONS=", "PKGS=./a")
	if code != 2 {
		t.Fatalf("outside GitHub: exit %d, want 2", code)
	}
	_, _, code = runHeavyScript(t, "heavy-bench.sh", "go", nil,
		on, "PKGS=./a", "FAILFIRST_test=1")
	if code == 0 {
		t.Fatal("a failing benchmark run must fail the pass")
	}
}

// TC-175: every fuzz target in each scoped package runs, or the pass
// fails when the targets cannot be listed.
func TestHeavyFuzzScope(t *testing.T) {
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a ./b", "REPLY_LIST=FuzzA\\nFuzzB\\n")
	if code != 0 || !strings.Contains(calls, "test ./a -list ^Fuzz\n") ||
		!strings.Contains(calls, "test ./b -list ^Fuzz\n") ||
		!strings.Contains(calls,
			"test ./a -run=^$ -fuzz=^FuzzA$ -fuzztime=60s\n") ||
		!strings.Contains(calls,
			"test ./b -run=^$ -fuzz=^FuzzB$ -fuzztime=60s\n") {
		t.Fatalf("scoped fuzz: exit %d\n%s", code, calls)
	}
	calls, out, code := runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=")
	if code != 0 || calls != "" || !strings.Contains(out, "skipped") {
		t.Fatalf("empty fuzz: exit %d %q %q", code, calls, out)
	}
	_, _, code = runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a", "FAILFIRST_test=1")
	if code != 1 {
		t.Fatalf("failed list: exit %d, want 1", code)
	}
	_, _, code = runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "MODE=scoped", "PKGS=./a", "REPLY_LIST=FuzzA\\n",
		"FAILFUZZ=1")
	if code == 0 {
		t.Fatal("a failing fuzz run must fail the pass")
	}
	_, _, code = runHeavyScript(t, "heavy-fuzz.sh", "go", nil,
		on, "PKGS=./a")
	if code != 2 {
		t.Fatalf("missing mode: exit %d, want 2", code)
	}
}

// testReportFailures checks that every failed gh call fails the script
// and that a run outside GitHub does nothing.
func testReportFailures(t *testing.T) {
	t.Helper()
	one := "RESULTS=heavy=failure"
	calls, out, code := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, "RESULTS=bad$job=failure")...)
	if code != 1 || strings.Contains(calls, "issue") {
		t.Fatalf("odd job name: exit %d\n%s", code, calls)
	}
	// A pair without "=" fails closed.
	calls, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, "RESULTS=heavy")...)
	if code != 1 || strings.Contains(calls, "issue") {
		t.Fatalf("pair without =: exit %d\n%s", code, calls)
	}
	// Every failed gh call fails the script, so the plain fallback
	// issue step runs (TC-175, L-017).
	for _, fail := range [][]string{{"FAIL_list=1"}, {"FAIL_create=1"},
		{"REPLY_list=7", "FAIL_view=1"},
		{"REPLY_list=7", "REPLY_view=CLOSED", "FAIL_reopen=1"},
		{"REPLY_list=7", "REPLY_view=OPEN", "FAIL_comment=1"}} {
		_, _, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
			append(append(reportEnv, one), fail...)...)
		if code != 1 {
			t.Errorf("gh failing with %v: exit %d, want 1", fail, code)
		}
	}
	// Each required variable is required on its own.
	base := append(append([]string{}, reportEnv...), one)
	for _, key := range []string{"RESULTS", "GITHUB_SHA",
		"GITHUB_SERVER_URL", "GITHUB_REPOSITORY", "GITHUB_RUN_ID"} {
		calls, out, code = runHeavyScript(t, "heavy-report.sh", "gh",
			nil, without(base, key)...)
		if code != 2 || calls != "" || !strings.Contains(out, key) {
			t.Errorf("without %s: exit %d %q %q", key, code, calls, out)
		}
	}
	// With every variable set but not on GitHub, the script refuses.
	env := append(without(reportEnv, "GITHUB_ACTIONS"),
		"GITHUB_ACTIONS=false", one)
	calls, out, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		env...)
	if code != 2 || calls != "" || !strings.Contains(out, "only on GitHub") {
		t.Fatalf("outside GitHub: exit %d %q %q", code, calls, out)
	}
}

// TC-175: the race and integration passes test the scope, or every
// package in a full run, and check every scoped test ran.
func TestHeavyGoScope(t *testing.T) {
	on := "GITHUB_ACTIONS=true"
	calls, _, code := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a ./b")
	if code != 0 || !strings.Contains(calls,
		"test -json -race -count=1 -timeout=30m ./a ./b\n") ||
		!strings.Contains(calls,
			"run ./cmd/lm-gate gotest --only ./a ./b .cache/race.json") ||
		!strings.Contains(calls, "ARG:<./a ./b>") {
		t.Fatalf("scoped race: exit %d\n%s", code, calls)
	}
	calls, _, code = runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"integration"}, on, "MODE=full", "PKGS=./a")
	if code != 0 || !strings.Contains(calls,
		"test -json -tags=integration -count=1 -timeout=30m ./...") ||
		!strings.Contains(calls, "gotest --tags integration "+
			".cache/integration.json") {
		t.Fatalf("full integration: exit %d\n%s", code, calls)
	}
	// A failing go test fails the pass, and the gotest check still
	// runs; a failing gotest check fails it too.
	calls, _, code = runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a", "FAILFIRST_test=1")
	if code == 0 || !strings.Contains(calls, "gotest --only ./a") {
		t.Fatalf("failing go test: exit %d\n%s", code, calls)
	}
	_, _, code = runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=./a", "FAILFIRST_run=1")
	if code == 0 {
		t.Fatal("a failing gotest check must fail the pass")
	}
	calls, out, code := runHeavyScript(t, "heavy-go.sh", "go",
		[]string{"race"}, on, "MODE=scoped", "PKGS=")
	if code != 0 || calls != "" || !strings.Contains(out, "skipped") {
		t.Fatalf("empty scope: exit %d %q %q", code, calls, out)
	}
	for _, c := range []struct {
		args []string
		env  []string
		want int
	}{
		{[]string{"race"}, []string{on}, 2},
		{[]string{"race"}, []string{on, "MODE=odd"}, 2},
		{[]string{"lint"}, []string{on, "MODE=full"}, 64},
		{nil, []string{on, "MODE=full"}, 64},
		{[]string{"race"}, []string{"GITHUB_ACTIONS=", "MODE=full"}, 2},
	} {
		calls, _, code := runHeavyScript(t, "heavy-go.sh", "go", c.args,
			c.env...)
		if code != c.want || calls != "" {
			t.Errorf("%v %v: exit %d, calls %q", c.args, c.env, code, calls)
		}
	}
}
