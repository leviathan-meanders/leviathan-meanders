// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// workflowText reads the heavy workflow once for the text tests.
func workflowText(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", ".github", "workflows", "heavy.yml")
	body, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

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
	text := workflowText(t)
	for _, want := range []string{
		"gh run list --repo \"$GITHUB_REPOSITORY\"",
		"--workflow heavy.yml --branch main --status success",
		"--limit 1 --json headSha --jq",
		"') ||\n              base=none",
		"        id: report\n",
		"Open a plain issue if the report failed\n        if: failure() " +
			"&& steps.report.outcome != 'success'",
		`gh issue create --repo "$r" --label ci-failure --title "$t"`,
		"gh issue reopen \"$n\" --repo \"$r\" || true",
		"gh issue list --repo \"$r\" --state all --limit 1000 \\\n" +
			"            --label ci-failure",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the heavy workflow lacks %q", want)
		}
	}
	if !strings.Contains(jobBlock(text, "scope"), "set -euo pipefail") {
		t.Error("the scope step does not fail closed")
	}
}

// TC-175, E-140: each scope output feeds the job that reads it (the
// mutate list only in the mutation job), and the producer writes
// every line.
func TestHeavyWorkflowWiring(t *testing.T) {
	t.Parallel()
	text := workflowText(t)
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
	mut := jobBlock(workflowText(t), "mutation")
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
	text := workflowText(t)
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
	text := workflowText(t)
	report := jobBlock(text, "report")
	for _, job := range []string{"scope", "heavy", "mutation", "fuzz",
		"integration", "e2e", "windows"} {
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
	on := onBlock(workflowText(t))
	for _, want := range []string{"schedule:", "workflow_dispatch:"} {
		if !strings.Contains(on, want) {
			t.Errorf("heavy.yml on: block lacks %q:\n%s", want, on)
		}
	}
	if strings.Contains(on, "\n  push:") {
		t.Errorf("heavy.yml on: block must not trigger on push:\n%s", on)
	}
	p := filepath.Join("..", "..", ".github", "workflows", "ci.yml")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	testJob := jobBlock(string(raw), "test")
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
