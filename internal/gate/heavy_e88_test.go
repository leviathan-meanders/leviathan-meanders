// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type e88Repo struct {
	origin, clone, old, fix, newer, side string
}

func e88Commit(t *testing.T, dir, file, body, msg string) string {
	t.Helper()
	writeAt(t, dir, file, body)
	runBareGit(t, dir, "add", "-A")
	runBareGit(t, dir, "-c", "user.name=T", "-c",
		"user.email=t@example.test", "commit", "-q", "-m", msg)
	return strings.TrimSpace(runBareGit(t, dir, "rev-parse", "HEAD"))
}

func makeE88Repo(t *testing.T) e88Repo {
	t.Helper()
	tmp := t.TempDir()
	origin := filepath.Join(tmp, "origin.git")
	clone := filepath.Join(tmp, "clone")
	runBareGit(t, "", "init", "--bare", "-q",
		"--object-format=sha256", "-b", "main", origin)
	runBareGit(t, "", "clone", "-q", origin, clone)
	runBareGit(t, clone, "checkout", "-q", "-B", "main")
	old := e88Commit(t, clone, "a.txt", "old\n", "old")
	fix := e88Commit(t, clone, "a.txt", "fix\n", "fix")
	newer := e88Commit(t, clone, "a.txt", "newer\n", "newer")
	runBareGit(t, clone, "push", "-q", "origin", "main")
	runBareGit(t, clone, "checkout", "-q", "-b", "side", old)
	side := e88Commit(t, clone, "b.txt", "side\n", "side")
	runBareGit(t, clone, "checkout", "-q", "main")
	return e88Repo{
		origin: origin, clone: clone,
		old: old, fix: fix, newer: newer, side: side,
	}
}

// makeStaleE88Repo makes a clone that lacks the fix commit. With
// byName, the fix sits only on another branch of origin, so fetching
// main cannot bring it and the script must fetch it by name.
func makeStaleE88Repo(t *testing.T,
	byName bool) (string, string, string) {
	t.Helper()
	tmp := t.TempDir()
	origin := filepath.Join(tmp, "origin.git")
	writer := filepath.Join(tmp, "writer")
	stale := filepath.Join(tmp, "stale")
	runBareGit(t, "", "init", "--bare", "-q",
		"--object-format=sha256", "-b", "main", origin)
	runBareGit(t, "", "clone", "-q", origin, writer)
	runBareGit(t, writer, "checkout", "-q", "-B", "main")
	old := e88Commit(t, writer, "a.txt", "old\n", "old")
	runBareGit(t, writer, "push", "-q", "origin", "main")
	runBareGit(t, "", "clone", "-q", origin, stale)
	fix := e88Commit(t, writer, "a.txt", "fix\n", "fix")
	e88Commit(t, writer, "a.txt", "newer\n", "newer")
	ref := "main"
	if byName {
		ref = "HEAD:refs/heads/other"
	}
	runBareGit(t, writer, "push", "-q", "origin", ref)
	return stale, old, fix
}

func runE88Report(t *testing.T, dir, sha string,
	extra ...string) (string, string, int) {
	t.Helper()
	_ = os.Remove(filepath.Join(dir, "calls.txt"))
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// No outer repo, global, or system git config may leak in.
	env := append(without(reportEnv, "GITHUB_SHA"),
		"GITHUB_SHA="+sha, "RESULTS=heavy=failure", "REPLY_list=7",
		"GIT_CONFIG_GLOBAL="+empty, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
	env = append(env, extra...)
	return runHeavyScriptIn(t, dir, "heavy-report.sh", "gh", nil, env...)
}

// e88API is the fake gh api output: one "c:<sha>" line per close event,
// oldest first, as the per-page --jq filter prints it.
func e88API(shas ...string) string {
	lines := make([]string, len(shas))
	for i, s := range shas {
		lines[i] = "c:" + s
	}
	return strings.Join(lines, "\n")
}

func assertE88APIArgs(t *testing.T, calls string) {
	t.Helper()
	jq := `.[] | select(.event == "closed") | "c:" + ` +
		`(.commit_id // "")`
	want := []string{
		"ARG:<api>",
		"ARG:<--paginate>",
		"ARG:<repos/o/r/issues/7/events?per_page=100>",
		"ARG:<--jq>",
		"ARG:<" + jq + ">",
	}
	for _, w := range want {
		if !strings.Contains(calls, w) {
			t.Fatalf("missing gh api arg %s\ncalls:\n%s", w, calls)
		}
	}
	// Real gh refuses --slurp with --jq, so the script must not pass it.
	if strings.Contains(calls, "ARG:<--slurp>") {
		t.Fatalf("gh api must not use --slurp\ncalls:\n%s", calls)
	}
}

func assertE88HeldNote(t *testing.T, name, dir, sha, api,
	view string, wantSubs ...string) string {
	t.Helper()
	calls, out, code := runE88Report(t, dir, sha,
		"REPLY_api="+api, "REPLY_view="+view)
	if code != 0 || strings.Contains(calls, "issue reopen") ||
		strings.Contains(calls, "--remove-label held-for-owner") ||
		!strings.Contains(calls, "issue comment 7") ||
		!strings.Contains(calls, "Note (E-88):") {
		t.Fatalf("%s: exit %d\ncalls:\n%s\nout:\n%s",
			name, code, calls, out)
	}
	for _, s := range wantSubs {
		if !strings.Contains(calls, s) {
			t.Fatalf("%s: missing %q\ncalls:\n%s", name, s, calls)
		}
	}
	return calls
}

func assertE88Reopened(t *testing.T, name, dir, sha,
	api string) {
	t.Helper()
	calls, out, code := runE88Report(t, dir, sha,
		"REPLY_api="+api,
		"REPLY_view=CLOSED held-for-owner")
	if code != 0 || !strings.Contains(calls, "issue reopen 7") ||
		!strings.Contains(calls, "issue comment 7") ||
		strings.Contains(calls, "Note (E-88):") ||
		!strings.Contains(calls, "--remove-label held-for-owner") {
		t.Fatalf("%s: exit %d\ncalls:\n%s\nout:\n%s",
			name, code, calls, out)
	}
}

// TC-148, TC-175, E-88: closed issues reopen only when GITHUB_SHA
// descends from the closing commit, or when closed without a commit
// (E-33).
func TestHeavyReportE88Ancestry(t *testing.T) {
	t.Parallel()
	r := makeE88Repo(t)
	calls := assertE88HeldNote(t, "older", r.clone, r.old,
		e88API(r.fix), "CLOSED ci-failure,held-for-owner", r.old, r.fix)
	assertE88APIArgs(t, calls)
	assertE88HeldNote(t, "divergent", r.clone, r.side, e88API(r.fix),
		"CLOSED ci-failure,held-for-owner", r.side, r.fix)
	assertE88Reopened(t, "same", r.clone, r.fix, e88API(r.fix))
	assertE88Reopened(t, "newer", r.clone, r.newer, e88API(r.fix))
	assertE88HeldNote(t, "upper", r.clone, r.old,
		e88API(strings.ToUpper(r.fix)), "CLOSED held-for-owner", r.old)
	assertE88Reopened(t, "no-commit", r.clone, r.old, e88API(""))
	assertE88Reopened(t, "no-events", r.clone, r.old, "")
	// Only the last close counts: a later hand close (no commit)
	// reopens, and a later commit close is checked for ancestry.
	assertE88Reopened(t, "last-hand", r.clone, r.old,
		e88API(r.fix, ""))
	assertE88HeldNote(t, "last-commit", r.clone, r.old,
		e88API("", r.fix), "CLOSED", r.old, r.fix)
	calls, out, code := runE88Report(t, r.clone, r.old,
		"REPLY_view=OPEN held-for-owner", "FAIL_api=1")
	if code != 0 || strings.Contains(calls, "ARG:<api>") ||
		!strings.Contains(calls, "issue comment 7") ||
		!strings.Contains(calls, "--remove-label held-for-owner") {
		t.Fatalf("open issue: exit %d\ncalls:\n%s\nout:\n%s",
			code, calls, out)
	}
	assertE88Reopened(t, "upper-head", r.clone,
		strings.ToUpper(r.newer), e88API(r.fix))
	for _, byName := range []bool{false, true} {
		stale, old, fix := makeStaleE88Repo(t, byName)
		assertE88HeldNote(t, "fetch-fallback", stale, old, e88API(fix),
			"CLOSED ci-failure", old, fix)
		runBareGit(t, stale, "cat-file", "-e", fix+"^{commit}")
	}
}

func assertE88Fails(t *testing.T, name, dir, sha string,
	extra ...string) string {
	t.Helper()
	calls, out, code := runE88Report(t, dir, sha, extra...)
	if code != 1 || strings.Contains(calls, "issue reopen") ||
		strings.Contains(calls, "issue comment") ||
		strings.Contains(calls, "--remove-label") {
		t.Fatalf("%s: exit %d\ncalls:\n%s\nout:\n%s",
			name, code, calls, out)
	}
	return out
}

// cloneE88 gives one subtest its own clone of origin. Each run writes
// calls.txt and bin/ into its directory and may fetch from origin, so
// parallel subtests must never share a clone.
func cloneE88(t *testing.T, origin string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "clone")
	runBareGit(t, "", "clone", "-q", origin, dir)
	return dir
}

// e88FailCase is one fail-closed case. file, when set, is written in
// the clone with body first; nongit runs in a plain empty directory.
type e88FailCase struct {
	name, sha, api, file, body string
	extra                      []string
	nongit                     bool
}

func e88FailCases(r e88Repo) []e88FailCase {
	fix := e88API(r.fix)
	cs := []e88FailCase{
		{name: "fail-api", sha: r.old, extra: []string{"FAIL_api=1"}},
	}
	badAPI := []struct{ name, val string }{
		{"null", "null"}, {"noprefix", r.fix},
		{"short", e88API("short")},
		{"hex39", e88API(strings.Repeat("a", 39))},
		{"hex41", e88API(strings.Repeat("a", 41))},
		{"hex63", e88API(strings.Repeat("a", 63))},
		{"hex65", e88API(strings.Repeat("a", 65))},
		{"nonhex40", e88API("g" + strings.Repeat("0", 39))},
		{"badline", fix + "\nbogus"},
		{"badfirst", "bogus\n" + fix},
		{"dash", e88API("-" + r.fix[1:])},
		{"spaces", "   "},
	}
	for _, b := range badAPI {
		cs = append(cs, e88FailCase{name: "bad-api-" + b.name,
			sha: r.old, api: b.val})
	}
	return append(cs,
		e88FailCase{name: "bad-sha", sha: "c0ffee", api: fix},
		e88FailCase{name: "nongit", sha: r.old, api: fix, nongit: true},
		e88FailCase{name: "missing-close", sha: r.old,
			api: e88API(strings.Repeat("d", 64))},
		e88FailCase{name: "missing-head",
			sha: strings.Repeat("e", 64), api: fix},
		e88FailCase{name: "shallow", sha: r.old, api: fix,
			file: ".git/shallow", body: r.old + "\n"},
		e88FailCase{name: "grafts", sha: r.old, api: fix,
			file: ".git/info/grafts", body: r.fix + " " + r.old + "\n"},
	)
}

// TC-175, E-88: ancestry verification fails closed on API errors, bad
// SHAs, missing commits, non-git directories, and shallow/grafted repos.
// The cases run as parallel subtests; each gets its own clone of one
// shared origin (cloneE88), which is only read.
func TestHeavyReportE88FailClosed(t *testing.T) {
	t.Parallel()
	r := makeE88Repo(t)
	for _, tc := range e88FailCases(r) {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			if !tc.nongit {
				dir = cloneE88(t, r.origin)
			}
			if tc.file != "" {
				writeAt(t, dir, tc.file, tc.body)
			}
			extra := append([]string{"REPLY_view=CLOSED"}, tc.extra...)
			if tc.api != "" {
				extra = append(extra, "REPLY_api="+tc.api)
			}
			out := assertE88Fails(t, tc.name, dir, tc.sha, extra...)
			if tc.name == "missing-close" &&
				!strings.Contains(out, "not found on origin") {
				t.Errorf("missing close commit not named:\n%s", out)
			}
		})
	}
}

// TC-175, E-88: heavy.yml report job fetches full history (no
// --depth=1) for $GITHUB_SHA and main before running heavy-report.sh.
func TestHeavyReportCheckoutFullHistory(t *testing.T) {
	t.Parallel()
	p := filepath.Join("..", "..", ".github", "workflows", "heavy.yml")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !workflowOK(s) {
		t.Fatal("heavy.yml failed workflowOK")
	}
	var reportJob string
	for _, job := range workflowJobs(s) {
		if strings.HasPrefix(job, "  report:\n") {
			reportJob = job
			break
		}
	}
	if reportJob == "" {
		t.Fatal("heavy.yml has no report job")
	}
	for _, bad := range []string{"--depth", "--shallow-", "--deepen"} {
		if strings.Contains(reportJob, bad) {
			t.Fatalf("report job must fetch full history, not %s", bad)
		}
	}
	for _, want := range []string{
		`git fetch -q --no-tags origin "$GITHUB_SHA" main` + "\n",
		`git checkout -q --detach "$GITHUB_SHA"` + "\n",
		"scripts/heavy-report.sh"} {
		if !strings.Contains(reportJob, want) {
			t.Errorf("report job missing %q", want)
		}
	}
}
