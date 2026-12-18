// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TC-258, REQ-00-158: KIND=push names the push checks in the issue
// title and label, and an unknown KIND is refused.
func TestReportKinds(t *testing.T) {
	t.Parallel()
	calls, out, code := runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, "RESULTS=ci=failure security=success",
			"KIND=push")...)
	if code != 0 || !strings.Contains(calls, "[CI] Push job failed: ci") ||
		!strings.Contains(calls, "--label ci-failure,push,severity:high") ||
		!strings.Contains(calls, "The push job") ||
		strings.Contains(calls, "failed: security") {
		t.Errorf("push: exit %d\n%s\n%s", code, calls, out)
	}
	// Push checks have no scope job, so a push issue never points the
	// reader at one, even with no MODE set.
	calls, out, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(without(reportEnv, "MODE"), "RESULTS=ci=failure",
			"KIND=push")...)
	if code != 0 || !strings.Contains(calls, "Scope: push to main") ||
		!strings.Contains(calls, "Changed files: see the run") ||
		strings.Contains(calls, "scope job") {
		t.Errorf("push scope: exit %d\n%s\n%s", code, calls, out)
	}
	_, out, code = runHeavyScript(t, "heavy-report.sh", "gh", nil,
		append(reportEnv, "RESULTS=ci=failure", "KIND=x")...)
	if code != 2 || !strings.Contains(out, "KIND must be") {
		t.Errorf("unknown KIND: %d %s", code, out)
	}
}

// TC-258: push-checks.yml runs ci.yml and security.yml on every push
// to main and weekly, and its report job alone writes issues; ci.yml
// and security.yml run on pull requests and calls only, never on push.
func TestPushChecksWorkflow(t *testing.T) {
	t.Parallel()
	s := string(readRepoFile(t, ".github/workflows/push-checks.yml"))
	if !workflowOK(s) {
		t.Fatal("push-checks.yml is not a hardened workflow")
	}
	_, job, _ := strings.Cut(s, "\n  report:\n")
	for _, w := range []string{"uses: ./.github/workflows/ci.yml",
		"uses: ./.github/workflows/security.yml", "  push:\n",
		"  schedule:\n", "      - main\n"} {
		if !strings.Contains(s, w) {
			t.Errorf("push-checks.yml lacks %q", w)
		}
	}
	for _, w := range []string{"KIND: push", "ci=${{ needs.ci.result }}",
		"security=${{ needs.security.result }}",
		"contains(needs.*.result, 'failure')",
		"contains(needs.*.result, 'cancelled')",
		"\"$BASH\" scripts/heavy-report.sh", "issues: write"} {
		if !strings.Contains(job, w) {
			t.Errorf("push-checks.yml report job lacks %q", w)
		}
	}
	if strings.Contains(s, "pull_request") ||
		strings.Count(s, "issues: write") != 1 {
		t.Error("push-checks.yml: pull_request, or a second issues: write")
	}
	for _, f := range []string{"ci.yml", "security.yml"} {
		w := string(readRepoFile(t, ".github/workflows/"+f))
		if !strings.Contains(w, "  workflow_call:\n") ||
			strings.Contains(w, "\n  push:\n") ||
			strings.Contains(w, "issues: write") {
			t.Errorf("%s must run on calls and PRs only, read-only", f)
		}
	}
}

// TC-264, REQ-00-163: a failed push report still opens a plain issue,
// so a failed push check never goes unreported (E-174).
func TestPushReportFallback(t *testing.T) {
	t.Parallel()
	s := string(readRepoFile(t, ".github/workflows/push-checks.yml"))
	_, job, _ := strings.Cut(s, "\n  report:\n")
	for _, w := range []string{"id: report",
		"if: failure() && steps.report.outcome != 'success'",
		"[CI] Push job failed: report",
		`[ "$st" = "OPEN" ] || gh issue reopen "$n" --repo "$r"`,
		"sort_by(.number)", "--remove-label ci-failure"} {
		if !strings.Contains(job, w) {
			t.Errorf("push-checks.yml report job lacks %q", w)
		}
	}
	for _, bad := range []string{
		`gh issue reopen "$n" --repo "$r" || true`,
		`| head -1`,
	} {
		if strings.Contains(job, bad) {
			t.Errorf("push-checks.yml report job has %q", bad)
		}
	}
	checkWorkflowFallback(t, ".github/workflows/push-checks.yml")
}

// ciGroup is the one approved concurrency block in ci.yml: pull
// request runs share a group, and each push run gets its own.
var ciGroup = strings.Join([]string{"\nconcurrency:\n  group: >-\n",
	"    ci-${{ github.event_name == 'pull_request' && github.ref\n",
	"    || github.run_id }}\n"}, "")

// TC-263, REQ-00-162: no push or heavy run shares a concurrency group,
// because GitHub cancels a pending run in a shared group and a
// cancelled job opens an issue with no repository cause (§3.9.1,
// L-053, E-173).
func TestPushRunsNeverCancelled(t *testing.T) {
	t.Parallel()
	ci := string(readRepoFile(t, ".github/workflows/ci.yml"))
	if strings.Contains(ci, "group: ci-${{ github.ref }}") ||
		!strings.Contains(ci, ciGroup) || countConcurrencyKeys(ci) != 1 {
		t.Error("ci.yml: only the approved top-level concurrency block")
	}
	// push-checks.yml and security.yml also run on every push, and
	// heavy.yml calls heavy-scans.yml; a job-level group in any of them
	// cancels a pending run just the same.
	for _, f := range []string{"push-checks.yml", "security.yml",
		"heavy.yml", "heavy-scans.yml"} {
		s := string(readRepoFile(t, ".github/workflows/"+f))
		if hasConcurrencyKey(s) {
			t.Errorf("%s: a concurrency group cancels a pending run", f)
		}
	}
}

// hasConcurrencyKey reports whether a workflow may set a concurrency
// key anywhere; a comment that names it does not count.
func hasConcurrencyKey(s string) bool {
	return countConcurrencyKeys(s) > 0
}

// yamlTrick matches the YAML features these workflows never need and
// that can spell a key without the plain word: an anchor (&a), an
// alias (*a), a tag (!!str or !t), an explicit key (? ), or a \u or \x
// escape.
var yamlTrick = regexp.MustCompile(strings.Join([]string{
	`(^|[\s,{\[:-])(&[A-Za-z_]|\*[A-Za-z_]|!!|![A-Za-z_][\w-]*\s)`,
	`|(^|[\s,{\[-])\?(\s|$)`,
	`|\\[uUx]`}, ""))

// countConcurrencyKeys counts the lines that may set a concurrency
// key. It fails closed: outside a comment line, any line that holds
// the word concurrency in any case, or uses a YAML trick (yamlTrick),
// counts, whatever follows it.
func countConcurrencyKeys(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		key := strings.TrimLeft(line, " \t")
		if strings.HasPrefix(key, "#") {
			continue
		}
		if strings.Contains(strings.ToLower(key), "concurrency") ||
			yamlTrick.MatchString(key) {
			n++
		}
	}
	return n
}

// TC-263, REQ-00-162: the concurrency guard counts every line that
// names the word or uses a YAML trick, at any indent and in any
// form, and ignores comments and plain keys.
func TestHasConcurrencyKey(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"on: push\nconcurrency:\n  group: x\n",
		"jobs:\n  a:\n    concurrency: push-${{ github.ref }}\n",
		"jobs:\n\ta:\n\t\tconcurrency:\n", "  - concurrency: x\n",
		"  \"concurrency\": x\n", "  concurrency : x\n",
		"  a: {b: 1, concurrency: x}\n", "  &c concurrency: x\n",
		"  !!str concurrency: x\n", "  ? concurrency\n  : x\n",
		"  \"concurr\\u0065ncy\": x\n", "  a: {\"\\x63oncurrency\": x}\n",
		"x: &k y\n", "    *k : grp\n", "  a: {*k : x}\n",
		"  !t x: 1\n", "  ? x\n", "  CONCURRENCY: x\n",
		"name: concurrency\n", "  concurrency-x: 1\n"} {
		if !hasConcurrencyKey(s) {
			t.Errorf("missed a concurrency key in %q", s)
		}
	}
	for _, s := range []string{"# No concurrency: group here\n",
		"  # concurrency: x\n", "  cancel-in-progress: false\n",
		"  run: echo \"a\\nb\"\n", "  - cron: '0 4 * * 1'\n",
		"  paths: ['**/*.md']\n", "  if: a && !b()\n",
		"  run: x=$((1 * 2))\n", "  run: test -n \"$a\" && echo ok\n",
		""} {
		if hasConcurrencyKey(s) {
			t.Errorf("false concurrency key in %q", s)
		}
	}
	if n := countConcurrencyKeys("concurrency:\njobs:\n  a:\n" +
		"    concurrency: x\n"); n != 2 {
		t.Errorf("count: got %d, want 2", n)
	}
}

// runDedupReport runs heavy-report.sh with a fake gh that returns empty
// on the first issue list, creates #42 (or CREATE_REPLY), then returns
// listSecond on the second issue list and viewReply on issue view.
func runDedupReport(t *testing.T, listSecond, viewReply string,
	extraEnv ...string) (string, string, int) {
	t.Helper()
	dir := t.TempDir()
	fb := filepath.Join(t.TempDir(), "fakebin")
	if err := os.MkdirAll(fb, 0o700); err != nil {
		t.Fatal(err)
	}
	seenPath := filepath.Join(dir, "list-seen")
	defURL := "https://github.com/example/repo/issues/42"
	stub := "#!/bin/bash\nprintf '%s\\n' \"$*\" >> \"$CALLS\"\n" +
		"case \"${1:-} ${2:-}\" in\n" +
		"  \"issue list\")\n" +
		"    if [ -f \"$LIST_SEEN\" ]; then\n" +
		"      if [ -n \"${FAIL_SECOND_LIST:-}\" ]; then exit 1; fi\n" +
		"      printf '%b' \"$LIST_SECOND\"\n" +
		"    else : > \"$LIST_SEEN\"; fi ;;\n" +
		"  \"issue create\")\n" +
		"    printf '%s\\n' \"${CREATE_REPLY:-" + defURL + "}\" ;;\n" +
		"  \"issue view\") printf '%s\\n' \"$VIEW_REPLY\" ;;\n" +
		"  \"issue close\")\n" +
		"    if [ -n \"${FAIL_CLOSE:-}\" ]; then exit 1; fi ;;\n" +
		"  \"issue edit\")\n" +
		"    if [ -n \"${FAIL_EDIT:-}\" ]; then exit 1; fi ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(fb, "gh"), []byte(stub),
		0o700); err != nil {
		t.Fatal(err)
	}
	pathEnv := "PATH=" + fb + string(os.PathListSeparator) +
		os.Getenv("PATH")
	extra := []string{
		"LIST_SEEN=" + seenPath,
		"LIST_SECOND=" + listSecond,
		"VIEW_REPLY=" + viewReply,
		"RESULTS=ci=failure",
		"KIND=push",
		pathEnv,
	}
	env := append(append([]string{}, reportEnv...), extra...)
	env = append(env, extraEnv...)
	return runHeavyScriptIn(t, dir, "heavy-report.sh", "unused", nil,
		env...)
}

// TC-258, E-188, REQ-00-116, REQ-00-158: concurrent runs that both
// create an issue for the same job converge on the lowest issue
// number, close the higher duplicate, and reopen or comment on the
// winning issue.
func TestHeavyReportConcurrentDuplicateIssueDedup(t *testing.T) {
	t.Parallel()
	closeMsg := "issue close 42 --repo o/r --comment " +
		"Duplicate of #41 (created concurrently)."
	rmLbl := "issue edit 42 --repo o/r --remove-label ci-failure"
	// Open winner: #42 loses to #41, closes #42, comments on #41.
	calls, out, code := runDedupReport(t, `41\n42\n`,
		"OPEN ci-failure,push,severity:high")
	if code != 0 || !strings.Contains(calls, closeMsg) ||
		!strings.Contains(calls, rmLbl) ||
		!strings.Contains(calls, "issue view 41 --repo o/r") ||
		strings.Contains(calls, "issue reopen 41") ||
		!strings.Contains(calls, "issue comment 41 --repo o/r") {
		t.Fatalf("open winner: exit %d\n%s\n%s", code, calls, out)
	}
	// Closed winner: #42 loses to #41, closes #42, reopens & comments #41.
	calls, out, code = runDedupReport(t, `41\n42\n`,
		"CLOSED ci-failure,push,severity:high")
	if code != 0 || !strings.Contains(calls, closeMsg) ||
		!strings.Contains(calls, rmLbl) ||
		!strings.Contains(calls, "issue reopen 41 --repo o/r") ||
		!strings.Contains(calls, "issue comment 41 --repo o/r") {
		t.Fatalf("closed winner: exit %d\n%s\n%s", code, calls, out)
	}
	// This run wins (#42 < #43): keeps #42 open with no duplicate comment.
	calls, out, code = runDedupReport(t, `42\n43\n`, "")
	if code != 0 || strings.Contains(calls, "issue close") ||
		strings.Contains(calls, "issue comment") {
		t.Fatalf("lowest winner: exit %d\n%s\n%s", code, calls, out)
	}
}

// TC-258, E-188, REQ-00-116, REQ-00-158: create_issue_dedup fails
// closed when its post-create list, close, or label edit fails, and
// leaves a non-numeric create URL untouched.
func TestHeavyReportDedupFailures(t *testing.T) {
	t.Parallel()
	// Post-create gh issue list failure must fail the run.
	calls, out, code := runDedupReport(t, "", "", "FAIL_SECOND_LIST=1")
	if code == 0 || !strings.Contains(calls, "issue create") ||
		strings.Count(calls, "issue list") != 2 {
		t.Fatalf("second list fail: exit %d\n%s\n%s", code, calls, out)
	}
	// Duplicate gh issue close failure must fail the run before edit.
	calls, out, code = runDedupReport(t, `41\n42\n`, "", "FAIL_CLOSE=1")
	if code == 0 || !strings.Contains(calls, "issue close 42") ||
		strings.Contains(calls, "issue edit") {
		t.Fatalf("close fail: exit %d\n%s\n%s", code, calls, out)
	}
	// Duplicate gh issue edit --remove-label failure must fail the run.
	calls, out, code = runDedupReport(t, `41\n42\n`, "", "FAIL_EDIT=1")
	if code == 0 || !strings.Contains(calls, "issue edit 42") ||
		strings.Contains(calls, "issue view") {
		t.Fatalf("edit fail: exit %d\n%s\n%s", code, calls, out)
	}
	// Non-numeric create URL returns cleanly without dedup or comment.
	badURL := "CREATE_REPLY=" +
		"https://github.com/example/repo/issues/notanumber"
	calls, out, code = runDedupReport(t, `41\n42\n`, "", badURL)
	if code != 0 || strings.Count(calls, "issue list") != 1 ||
		strings.Contains(calls, "issue close") ||
		strings.Contains(calls, "issue comment") {
		t.Fatalf("non-numeric url: exit %d\n%s\n%s", code, calls, out)
	}
}
