// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"slices"
	"strings"
)

// freezeVerdict is the pure status outcome before checking a fix body.
type freezeVerdict struct {
	why      string
	blocking []ghIssue
}

// freezeStatus applies the freeze status rules to one state read.
// A zero verdict and nil error mean the commit or push may go ahead.
func freezeStatus(st freezeState, message string,
	push bool) (freezeVerdict, error) {
	if err := checkUnpushed(st.Unpushed, push); err != nil {
		return freezeVerdict{}, err
	}
	run := newestRun(st)
	blocking, held := splitIssues(st.Issues, run)
	if namesIssue(held, broadClosingNumbers(message, st.Repo)) {
		return freezeVerdict{}, fmt.Errorf("a held issue may not be " +
			"closed by a commit; only the owner closes it")
	}
	return runVerdict(st.Remote, run, blocking, push)
}

func checkUnpushed(unpushed int, push bool) error {
	if !push && unpushed > 0 {
		return unpushedError(unpushed)
	}
	if push && unpushed > 1 {
		return fmt.Errorf("local main has %d unpushed commits; "+
			"push one commit at a time so each waits for its "+
			"heavy run", unpushed)
	}
	return nil
}

func splitIssues(issues []ghIssue, run *ghRun) ([]ghIssue, []ghIssue) {
	if run != nil && repoFailure(run.Conclusion) {
		return issues, nil
	}
	return blockingIssues(issues), heldIssues(issues)
}

func runVerdict(remote string, run *ghRun, blocking []ghIssue,
	push bool) (freezeVerdict, error) {
	act := "commit"
	if push {
		act = "push"
	}
	if run == nil {
		why := fmt.Sprintf("there is no heavy run on the newest "+
			"commit of main (%s)", shortSHA(remote))
		if len(blocking) > 0 {
			return freezeVerdict{why: why, blocking: blocking}, nil
		}
		return freezeVerdict{}, fmt.Errorf("%s; no %s is made",
			why, act)
	}
	switch {
	case run.Status != "completed":
		why := fmt.Sprintf("the heavy run on main is %s", run.Status)
		if len(blocking) == 0 {
			return freezeVerdict{}, fmt.Errorf("%s; no %s is made",
				why, act)
		}
		return freezeVerdict{why: why, blocking: blocking}, nil
	case run.Conclusion != "success":
		why := fmt.Sprintf("the heavy run on main (%s) failed",
			shortSHA(remote))
		return freezeVerdict{why: why, blocking: blocking}, nil
	case len(blocking) > 0:
		why := fmt.Sprintf("%d ci-failure issue(s) are open",
			len(blocking))
		return freezeVerdict{why: why, blocking: blocking}, nil
	default:
		return freezeVerdict{}, nil
	}
}

// repoFailure reports a heavy run conclusion that is a repository
// failure, so a held issue blocks the next commit again (E-97).
func repoFailure(conclusion string) bool {
	switch conclusion {
	case "failure", "timed_out", "action_required", "stale":
		return true
	}
	return false
}

// heldIssues returns the issues the owner holds open under E-97.
func heldIssues(issues []ghIssue) []ghIssue {
	out := make([]ghIssue, 0, len(issues))
	for _, is := range issues {
		if isHeld(is) {
			out = append(out, is)
		}
	}
	return out
}

// blockingIssues drops the issues the owner holds open under E-97.
// Such an issue blocks a release, not a commit.
func blockingIssues(issues []ghIssue) []ghIssue {
	out := make([]ghIssue, 0, len(issues))
	for _, is := range issues {
		if !isHeld(is) {
			out = append(out, is)
		}
	}
	return out
}

// isHeld reports the owner's held-for-owner label.
func isHeld(is ghIssue) bool {
	for _, l := range is.Labels {
		if strings.EqualFold(l.Name, heldLabel) {
			return true
		}
	}
	return false
}

// fixDecision accepts only the fix commit while main is red.
func fixDecision(issues []ghIssue, repo, rawText, cleanText string,
	changed, deleted []string, push bool, why string) error {
	nums := closingNumbers(rawText, repo)
	if !push {
		clean := closingNumbers(cleanText, repo)
		if !slices.Equal(nums, clean) {
			return fmt.Errorf("%s; a closing keyword in a comment line "+
				"is ambiguous; put Fixes #N on a plain line", why)
		}
		nums = clean
	}
	if len(issues) == 0 && len(nums) > 0 {
		return fmt.Errorf("%s; no closing keyword is allowed when no "+
			"blocking ci-failure issue is open", why)
	}
	if len(issues) > 0 && !namesIssue(issues, nums) {
		return fmt.Errorf("%s; only a fix with Fixes #<open "+
			"ci-failure issue> may be made", why)
	}
	if len(issues) == 0 && !hasTestPath(changed) {
		return fmt.Errorf("%s; the fix must carry a regression test",
			why)
	}
	if !hasRegressionTest(changed, deleted) {
		return fmt.Errorf("%s; the fix must carry a regression test",
			why)
	}
	return nil
}

// namesIssue reports whether any number in nums is an open issue.
func namesIssue(issues []ghIssue, nums []int) bool {
	for _, n := range nums {
		if openIssue(issues, n) {
			return true
		}
	}
	return false
}

// hasTestPath reports at least one changed test path.
func hasTestPath(changed []string) bool {
	for _, p := range changed {
		if isTestPath(p) {
			return true
		}
	}
	return false
}

// newestRun picks the newest heavy run for the newest commit of main.
func newestRun(st freezeState) *ghRun {
	var best *ghRun
	for i := range st.Runs {
		r := &st.Runs[i]
		if r.HeadSHA != st.Remote {
			continue
		}
		if best == nil || r.DatabaseID >= best.DatabaseID {
			best = r
		}
	}
	return best
}

// openIssue reports whether number is one of the open issues.
func openIssue(issues []ghIssue, number int) bool {
	for _, is := range issues {
		if is.Number == number &&
			(is.State == "" || is.State == "OPEN") {
			return true
		}
	}
	return false
}

// hasRegressionTest reports whether the change carries a test. A
// change that touches only documentation needs none.
func hasRegressionTest(changed, deleted []string) bool {
	if hasTestPath(changed) {
		return true
	}
	for _, p := range changed {
		if !isDocPath(p) {
			return false
		}
	}
	for _, p := range deleted {
		if !isDocPath(p) {
			return false
		}
	}
	return len(changed)+len(deleted) > 0
}

// isTestPath names the paths that count as a regression test. A path
// under docs/ is never counted as a test.
func isTestPath(p string) bool {
	low := strings.ToLower(p)
	if isDocPath(p) || strings.HasPrefix(low, "docs/") {
		return false
	}
	if strings.HasSuffix(low, "_test.go") ||
		strings.HasSuffix(low, "_test.rs") ||
		strings.HasSuffix(low, "_test.cu") ||
		strings.HasSuffix(low, ".feature") {
		return true
	}
	for _, pre := range []string{"test/", "tests/", "testdata/"} {
		if strings.HasPrefix(low, pre) || strings.Contains(low, "/"+pre) {
			return true
		}
	}
	return false
}

// isDocPath reports a documentation-only path by extension, so code
// placed under docs/ does not qualify for the docs-only exemption.
func isDocPath(p string) bool {
	low := strings.ToLower(p)
	for _, suf := range []string{".md", ".txt", ".rst", ".adoc"} {
		if strings.HasSuffix(low, suf) {
			return true
		}
	}
	return false
}

// shortSHA shows the first 12 characters of a commit ID.
func shortSHA(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

// unpushedError is the refusal for a commit stacked on one GitHub
// never saw (TC-164).
func unpushedError(n int) error {
	return fmt.Errorf("local main has %d unpushed commit(s); "+
		"push them and wait for the heavy run before the next commit", n)
}
