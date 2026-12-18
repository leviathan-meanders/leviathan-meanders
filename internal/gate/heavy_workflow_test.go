// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// jobBlock returns the lines of one top-level job.
func jobBlock(text, name string) string {
	lines := strings.Split(text, "\n")
	var out []string
	in := false
	for _, ln := range lines {
		if strings.HasPrefix(ln, "  ") && !strings.HasPrefix(ln, "    ") &&
			strings.HasSuffix(ln, ":") {
			key := strings.TrimSuffix(strings.TrimPrefix(ln, "  "), ":")
			in = key == name
		}
		if in {
			out = append(out, ln)
		}
	}
	return strings.Join(out, "\n")
}

// TC-175: the scope names a base of none when the last passed run
// cannot be read, and the plain issue runs only when the report failed.
func TestHeavyWorkflowFallbacks(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	for _, want := range []string{
		"gh run list --repo \"$GITHUB_REPOSITORY\"",
		"--workflow heavy.yml --branch main --status success",
		"--limit 1 --json headSha --jq",
		"') ||\n              base=none",
		"        id: report\n",
		"Open a plain issue if the report failed\n        if: failure() " +
			"&& steps.report.outcome != 'success'",
		`gh issue create --repo "$r" --label ci-failure --title "$t"`,
		`[ "$st" = "OPEN" ] || gh issue reopen "$n" --repo "$r"`,
		"gh issue list --repo \"$r\" --state all --limit 1000 \\\n" +
			"            --label ci-failure",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the heavy workflow lacks %q", want)
		}
	}
	reportJob := jobBlock(text, "report")
	for _, want := range []string{
		"sort_by(.number)",
		"--remove-label ci-failure",
	} {
		if !strings.Contains(reportJob, want) {
			t.Errorf("report job lacks %q", want)
		}
	}
	for _, bad := range []string{
		`gh issue reopen "$n" --repo "$r" || true`,
		`| head -1`,
	} {
		if strings.Contains(reportJob, bad) {
			t.Errorf("report job still contains %q", bad)
		}
	}
	if !strings.Contains(jobBlock(text, "scope"), "set -euo pipefail") {
		t.Error("the scope step does not fail closed")
	}
	checkWorkflowFallback(t, ".github/workflows/heavy.yml")
}

// TC-175, E-140: each scope output feeds the job that reads it (the
// mutate list only in the mutation job), and the producer writes
// every line.
func TestHeavyWorkflowWiring(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	counts := map[string]int{
		"steps.scope.outputs.mode":     1,
		"steps.scope.outputs.packages": 1,
		"steps.scope.outputs.mutate":   1,
		"steps.scope.outputs.files":    1,
		"steps.scope.outputs.reason":   1,
		"needs.scope.outputs.mode":     9,
		"needs.scope.outputs.packages": 5,
		"needs.scope.outputs.mutate":   1,
		"needs.scope.outputs.reason":   1,
		"needs.scope.outputs.files":    1,
	}
	for want, n := range counts {
		if got := strings.Count(text, want); got != n {
			t.Errorf("%s appears %d times, want %d", want, got, n)
		}
	}
	scope := jobBlock(text, "scope")
	for _, want := range []string{
		"go run ./cmd/lm-gate heavy-scope \"$EVENT\" \"${base:-none}\"",
		"| tee -a \"$GITHUB_OUTPUT\"",
		"id: scope",
	} {
		if !strings.Contains(scope, want) {
			t.Errorf("the scope job lacks %q", want)
		}
	}
}

// TC-175, E-140: the mutation job runs 4 shards at once, each through
// scripts/heavy-mutate.sh inside a 75-minute step of a 90-minute job,
// and uploads one report artifact per shard.
func TestHeavyWorkflowMutation(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	mut := jobBlock(text, "mutation")
	for _, want := range []string{
		"    needs: scope\n",
		"    timeout-minutes: 90\n",
		"      fail-fast: false\n",
		"        timeout-minutes: 75\n",
		"MUT: ${{ needs.scope.outputs.mutate }}",
		"SHARD: ${{ matrix.shard }}",
		`run: '"$BASH" scripts/heavy-mutate.sh "$SHARD" 4'`,
		"name: heavy-reports-${{ matrix.shard }}",
		".cache/gremlins-*.json",
	} {
		if !strings.Contains(mut, want) {
			t.Errorf("the mutation job lacks %q", want)
		}
	}
	if n := strings.Count(mut, "scripts/heavy-mutate.sh"); n != 1 {
		t.Errorf("the mutation job calls heavy-mutate.sh %d times", n)
	}
	// The shard list is 1 to 4, written flow or block style.
	flow := "        shard: [1, 2, 3, 4]\n"
	block := "        shard:\n          - 1\n          - 2\n" +
		"          - 3\n          - 4\n"
	if !strings.Contains(mut, flow) && !strings.Contains(mut, block) {
		t.Error("the mutation job lacks the matrix shards 1 to 4")
	}
}

// TC-175: every job reads the scope values it needs, and the heavy
// job no longer holds a mutation step (E-140).
func TestHeavyWorkflowJobs(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	heavy := jobBlock(text, "heavy")
	for _, want := range []string{
		"MODE: ${{ needs.scope.outputs.mode }}",
		"PKGS: ${{ needs.scope.outputs.packages }}",
		"scripts/heavy-bench.sh",
		"scripts/heavy-go.sh race",
		"scripts/heavy-go.sh flaky",
		"scripts/heavy-repro.sh",
	} {
		if !strings.Contains(heavy, want) {
			t.Errorf("the heavy job lacks %q", want)
		}
	}
	for _, bad := range []string{"Mutation tests", "MUT:", "gremlins",
		"heavy-mutate.sh", "heavy-reports"} {
		if strings.Contains(heavy, bad) {
			t.Errorf("the heavy job still holds %q", bad)
		}
	}
	if !strings.Contains(heavy, "needs: scope") ||
		!strings.Contains(heavy, "if: needs.scope.outputs.mode == 'full'") {
		t.Error("the heavy job lacks the scope dependency or guard")
	}
	for _, job := range []string{"fuzz", "windows", "integration"} {
		block := jobBlock(text, job)
		if !strings.Contains(block,
			"PKGS: ${{ needs.scope.outputs.packages }}") {
			t.Errorf("the %s job lacks the scoped packages", job)
		}
		if !strings.Contains(block,
			"MODE: ${{ needs.scope.outputs.mode }}") {
			t.Errorf("the %s job lacks the scope mode", job)
		}
		if !strings.Contains(block, "needs: scope") {
			t.Errorf("the %s job lacks the scope dependency", job)
		}
	}
	if !strings.Contains(jobBlock(text, "fuzz"),
		"scripts/heavy-fuzz.sh") {
		t.Error("the fuzz job does not call the fuzz script")
	}
	if !strings.Contains(jobBlock(text, "windows"),
		"timeout-minutes: 60") {
		t.Error("the windows job lacks timeout-minutes: 60")
	}
}

// TC-175, E-140: the report job carries every job result, mutation
// included, runs on a failure or a cancel, lists every job it needs,
// and merges every shard's report artifact.
func TestHeavyWorkflowReport(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	report := jobBlock(text, "report")
	for _, job := range []string{"scope", "heavy", "mutation", "fuzz",
		"integration", "e2e", "windows", "scans"} {
		if !strings.Contains(report,
			job+"=${{ needs."+job+".result }}") {
			t.Errorf("RESULTS does not carry %s", job)
		}
		if !strings.Contains(report, "\n      - "+job+"\n") {
			t.Errorf("the report job does not need %s", job)
		}
	}
	for _, want := range []string{
		"RESULTS: >-",
		"always() &&",
		"contains(needs.*.result, 'failure')",
		"contains(needs.*.result, 'cancelled')",
		"          pattern: heavy-reports-*\n",
		"          merge-multiple: true\n",
		"          path: reports\n",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("the report job lacks %q", want)
		}
	}
}

// onBlock returns the lines of the top-level "on:" trigger section.
func onBlock(text string) string {
	lines := strings.Split(text, "\n")
	var out []string
	in := false
	for _, ln := range lines {
		if ln == "on:" {
			in = true
			out = append(out, ln)
			continue
		}
		if in && ln != "" && !strings.HasPrefix(ln, " ") &&
			!strings.HasPrefix(ln, "#") {
			break
		}
		if in {
			out = append(out, ln)
		}
	}
	return strings.Join(out, "\n")
}

// REQ-00-096, REQ-00-116, ADR-0020: heavy.yml triggers only nightly
// and on demand (never on push), and ci.yml runs fast Go unit tests
// without -race under a 25-minute job and 18-minute test timeout.
func TestHeavyWorkflowTriggersAndCITimeout(t *testing.T) {
	t.Parallel()
	text := string(readRepoFile(t, ".github/workflows/heavy.yml"))
	on := onBlock(text)
	for _, want := range []string{"schedule:", "workflow_dispatch:"} {
		if !strings.Contains(on, want) {
			t.Errorf("heavy.yml on: block lacks %q:\n%s", want, on)
		}
	}
	if strings.Contains(on, "\n  push:") {
		t.Errorf("heavy.yml on: block must not trigger on push:\n%s", on)
	}
	ci := string(readRepoFile(t, ".github/workflows/ci.yml"))
	testJob := jobBlock(ci, "test")
	for _, want := range []string{
		"timeout-minutes: 25",
		`"$BASH" scripts/go-shards.sh .cache/test.json "" 18m`,
	} {
		if !strings.Contains(testJob, want) {
			t.Errorf("ci.yml test job lacks %q", want)
		}
	}
	if strings.Contains(testJob, "-race") {
		t.Error("ci.yml test job must not run -race on every push")
	}
}

// extractFallbackScript returns the plain-issue fallback shell script
// from a workflow's report step, with set -eo pipefail prepended.
func extractFallbackScript(t *testing.T, wfPath string) string {
	t.Helper()
	lines := strings.Split(string(readRepoFile(t, wfPath)), "\n")
	step := "- name: Open a plain issue if the report failed"
	inStep, inRun := false, false
	var body []string
	for _, ln := range lines {
		if !inStep {
			inStep = strings.TrimSpace(ln) == step
		} else if !inRun {
			if strings.HasPrefix(ln, "      - ") {
				break
			}
			inRun = strings.TrimSpace(ln) == "run: |"
		} else if ln == "" {
			body = append(body, "")
		} else if strings.HasPrefix(ln, "          ") {
			body = append(body, ln[10:])
		} else {
			break
		}
	}
	if len(body) == 0 {
		t.Fatalf("%s: fallback script not found", wfPath)
	}
	return "set -eo pipefail\n" + strings.Join(body, "\n") + "\n"
}

// runFallbackScript runs script against a fake gh binary and returns
// combined output, recorded calls, and exit code.
func runFallbackScript(t *testing.T, script, firstList,
	secondList string, extraEnv ...string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	sp := filepath.Join(dir, "script.sh")
	if err := os.WriteFile(sp, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	gh := "#!/bin/bash\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\n" +
		"case \"${1:-} ${2:-}\" in\n" +
		"  \"label create\") ;;\n" +
		"  \"issue list\") if [ -f \"$LIST_SEEN\" ]; then\n" +
		"    [ -n \"${SECOND_LIST:-}\" ] && printf '%s\\n' " +
		"\"$SECOND_LIST\"\n" +
		"  else : > \"$LIST_SEEN\"; [ -n \"${FIRST_LIST:-}\" ] && " +
		"printf '%s\\n' \"$FIRST_LIST\"\n  fi ;;\n" +
		"  \"issue create\") echo \"https://github.com/o/r/issues/42\" ;;\n" +
		"  \"issue reopen\") [ -n \"${FAIL_REOPEN:-}\" ] && exit 1 ;;\n" +
		"  \"issue close\") [ -n \"${FAIL_CLOSE:-}\" ] && exit 1 ;;\n" +
		"  \"issue edit\") [ -n \"${FAIL_EDIT:-}\" ] && exit 1 ;;\n" +
		"esac\nexit 0\n"
	writeExec(t, filepath.Join(bin, "gh"), gh)
	callsPath := filepath.Join(dir, "calls.txt")
	cmd := exec.Command(gitBash(t), sp)
	cmd.Dir = dir
	cmd.WaitDelay = waitDelay
	cmd.Env = append(append(heavyFreeEnv(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CALLS="+callsPath, "LIST_SEEN="+filepath.Join(dir, "seen"),
		"FIRST_LIST="+firstList, "SECOND_LIST="+secondList,
		"GITHUB_REPOSITORY=o/r", "GITHUB_SERVER_URL=https://github.com",
		"GITHUB_RUN_ID=99", "GITHUB_SHA=deadbeef"), extraEnv...)
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	calls, _ := os.ReadFile(callsPath)
	return string(out), string(calls), code
}

// checkWorkflowFallback verifies all 6 fallback and dedup cases.
func checkWorkflowFallback(t *testing.T, wfPath string) {
	t.Helper()
	s := extractFallbackScript(t, wfPath)
	out, calls, code := runFallbackScript(t, s, "7 OPEN", "")
	if code != 0 || !strings.Contains(calls, "issue comment 7") ||
		strings.Contains(calls, "issue reopen") ||
		strings.Contains(calls, "issue create") {
		t.Fatalf("open: exit %d\n%s\n%s", code, calls, out)
	}
	out, calls, code = runFallbackScript(t, s, "7 CLOSED", "")
	if code != 0 || !strings.Contains(calls, "issue reopen 7") ||
		!strings.Contains(calls, "issue comment 7") {
		t.Fatalf("closed: exit %d\n%s\n%s", code, calls, out)
	}
	out, calls, code = runFallbackScript(t, s, "", "42 OPEN")
	if code != 0 || !strings.Contains(calls, "issue create") ||
		strings.Contains(calls, "issue close") ||
		strings.Contains(calls, "issue edit") {
		t.Fatalf("race win: exit %d\n%s\n%s", code, calls, out)
	}
	rm := "issue edit 42 --repo o/r --remove-label ci-failure"
	for _, st := range []string{"12 CLOSED", "12 OPEN"} {
		out, calls, code = runFallbackScript(t, s, "", st)
		re := strings.Contains(calls, "issue reopen 12")
		if code != 0 || !strings.Contains(calls, "issue close 42") ||
			!strings.Contains(calls, rm) || re != (st == "12 CLOSED") ||
			!strings.Contains(calls, "issue comment 12") {
			t.Fatalf("race lose %s: exit %d\n%s\n%s", st, code, calls, out)
		}
	}
	for _, c := range [][3]string{{"7 CLOSED", "", "FAIL_REOPEN=1"},
		{"", "12 CLOSED", "FAIL_REOPEN=1"}, {"", "12 CLOSED", "FAIL_CLOSE=1"},
		{"", "12 CLOSED", "FAIL_EDIT=1"}} {
		if out, _, code = runFallbackScript(t, s, c[0], c[1], c[2]); code == 0 {
			t.Fatalf("%s: exit 0\n%s", c[2], out)
		}
	}
}
