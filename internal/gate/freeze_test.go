// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// freezeRepo makes a main branch with a bare origin and one commit.
func freezeRepo(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	remote := filepath.Join(base, "origin.git")
	dir := filepath.Join(base, "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, base, "init", "--bare", "-q", remote)
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "config", "core.autocrlf", "false")
	writeAt(t, dir, "base.txt", "x\n")
	runGit(t, dir, "add", "base.txt")
	runGit(t, dir, "commit", "-q", "-m", "root")
	runGit(t, dir, "remote", "add", "origin", remote)
	runGit(t, dir, "push", "-q", "-u", "origin", "main")
	runGit(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	return dir
}

// fakeGHState points the freeze check at the test binary and one
// canned GitHub state.
func fakeGHState(t *testing.T, runs, issues string) {
	t.Helper()
	oldCmd, oldTimeout := ghCommand, freezeTimeout
	oldSlug := freezeRepoSlug
	ghCommand = os.Args[0]
	freezeRepoSlug = func(string) (string, error) { return "o/r", nil }
	t.Setenv("LM_FAKE_GH", "1")
	t.Setenv("LM_FAKE_RUNS", runs)
	t.Setenv("LM_FAKE_ISSUES", issues)
	t.Setenv("SSL_CERT_FILE", "")
	t.Cleanup(func() {
		ghCommand = oldCmd
		freezeTimeout = oldTimeout
		freezeRepoSlug = oldSlug
	})
}

func runJSON(sha, status, conclusion string) string {
	return fmt.Sprintf(`[{"databaseId":1,"headSha":%q,`+
		`"status":%q,"conclusion":%q,`+
		`"createdAt":"2026-12-12T00:00:00Z","event":"push"}]`,
		sha, status, conclusion)
}

func issueJSON(number int, state string) string {
	return fmt.Sprintf(`[{"number":%d,"title":"[CI] job",`+
		`"state":%q}]`, number, state)
}

func messageFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func originSHA(t *testing.T, dir string) string {
	t.Helper()
	return strings.TrimSpace(gitOut(t, dir, "rev-parse", "origin/main"))
}

func stage(t *testing.T, dir, name, body string) {
	t.Helper()
	writeAt(t, dir, name, body)
	runGit(t, dir, "add", name)
}

func wantFreezeFail(t *testing.T, dir, msg, part string) {
	t.Helper()
	err := CheckFreeze(dir, messageFile(t, msg), false)
	if err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("want error with %q, got %v", part, err)
	}
}

func TestFreezeGreenAllowsAnyCommit(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"), "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeRedStatesRefuse(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	cases := []struct{ name, runs, part string }{
		{"no run", "[]", "no heavy run"},
		{"pending", runJSON(sha, "in_progress", ""), "in_progress"},
		{"queued", runJSON(sha, "queued", ""), "queued"},
		{"failed", runJSON(sha, "completed", "failure"), "regression test"},
		{"other commit", runJSON(strings.Repeat(
			"a", 64), "completed", "success"), "no heavy run"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fakeGHState(t, c.runs, "[]")
			wantFreezeFail(t, dir, "feat: x\n", c.part)
		})
	}
}

func TestFreezeFixNeedsTest(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "failure"), "[]")
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	wantFreezeFail(t, dir, "fix: x\n", "regression test")
}

func TestFreezeFixWithTestOrDocs(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "failure"), "[]")
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	if err := CheckFreeze(dir, messageFile(t, "fix: x\n"), false); err != nil {
		t.Fatal(err)
	}
	dir = freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "docs/x.md", "# x\n")
	msg := messageFile(t, "docs: x\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeOpenIssueNeedsFixesLine(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "success"), issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	wantFreezeFail(t, dir, "feat: x\n", "Fixes #")
}

func TestFreezeOpenIssueFixAllowed(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "success"), issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t, "fix: x\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeFixMustNameOpenIssue(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "failure"), issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	wantFreezeFail(t, dir, "fix: x\n\nFixes #8\n", "Fixes #")
	dir = freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "CLOSED"))
	wantFreezeFail(t, dir, "fix: x\n\nFixes #7\n", "Fixes #")
}

func TestFreezePendingFixAllowedForOpenIssue(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "in_progress", ""), issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t, "fix: x\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeUnpushedCommitRefused(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "waiting")
	fakeGHState(t, runJSON(sha, "completed", "success"), "[]")
	wantFreezeFail(t, dir, "feat: x\n", "unpushed")
}

func TestFreezePushGreenAllowsWaitingCommit(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	stage(t, dir, "new.go", "package x\n")
	runGit(t, dir, "commit", "-q", "-m", "feat: waiting")
	fakeGHState(t, runJSON(sha, "completed", "success"), "[]")
	if err := CheckFreeze(dir, "", true); err != nil {
		t.Fatal(err)
	}
}

func TestFreezePushRedRefusesNonFix(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	stage(t, dir, "new.go", "package x\n")
	runGit(t, dir, "commit", "-q", "-m", "feat: waiting")
	fakeGHState(t, runJSON(sha, "completed", "failure"), "[]")
	if err := CheckFreeze(dir, "", true); err == nil ||
		!strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want regression test refusal, got %v", err)
	}
}

func TestFreezePushRedFixAllowed(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	stage(t, dir, "new_test.go", "package x\n")
	runGit(t, dir, "commit", "-q", "-m", "fix: y")
	runGit(t, dir, "commit", "-q", "--amend", "-m",
		"fix: y\n\nFixes #7")
	fakeGHState(t, runJSON(sha, "completed", "failure"), issueJSON(7, "OPEN"))
	if err := CheckFreeze(dir, "", true); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeWrongBranchRefused(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "checkout", "-q", "-b", "feature")
	fakeGHState(t, "[]", "[]")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "only main") {
		t.Fatalf("want only-main refusal, got %v", err)
	}
}

func TestFreezeUnreadableStateRefused(t *testing.T) {
	dir := freezeRepo(t)
	old, oldSlug := ghCommand, freezeRepoSlug
	ghCommand = "lm-gate-no-such-gh"
	freezeRepoSlug = func(string) (string, error) { return "o/r", nil }
	t.Setenv("SSL_CERT_FILE", "")
	t.Cleanup(func() { ghCommand = old; freezeRepoSlug = oldSlug })
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "cannot read GitHub") {
		t.Fatalf("want unreadable refusal, got %v", err)
	}
}

func TestFreezeTimeoutRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "[]", "[]")
	freezeTimeout = 150 * time.Millisecond
	t.Setenv("LM_FAKE_DELAY", "2")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "longer than") {
		t.Fatalf("want timeout refusal, got %v", err)
	}
}

func TestFreezeBadJSONRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "not json", "[]")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "bad JSON") {
		t.Fatalf("want bad-JSON refusal, got %v", err)
	}
}

func TestFreezeNewestRunWins(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	asc := fmt.Sprintf(`[{"databaseId":1,"headSha":%q,`+
		`"status":"completed","conclusion":"success"},`+
		`{"databaseId":2,"headSha":%q,"status":"completed",`+
		`"conclusion":"failure"}]`, sha, sha)
	fakeGHState(t, asc, "[]")
	wantFreezeFail(t, dir, "feat: x\n", "failed")
	descFail := fmt.Sprintf(`[{"databaseId":2,"headSha":%q,`+
		`"status":"completed","conclusion":"failure"},`+
		`{"databaseId":1,"headSha":%q,"status":"completed",`+
		`"conclusion":"success"}]`, sha, sha)
	fakeGHState(t, descFail, "[]")
	wantFreezeFail(t, dir, "feat: x\n", "failed")
	descPass := fmt.Sprintf(`[{"databaseId":2,"headSha":%q,`+
		`"status":"completed","conclusion":"success"},`+
		`{"databaseId":1,"headSha":%q,"status":"completed",`+
		`"conclusion":"failure"}]`, sha, sha)
	fakeGHState(t, descPass, "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
	tie := fmt.Sprintf(`[{"databaseId":2,"headSha":%q,`+
		`"status":"completed","conclusion":"failure"},`+
		`{"databaseId":2,"headSha":%q,"status":"completed",`+
		`"conclusion":"success"}]`, sha, sha)
	fakeGHState(t, tie, "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatalf("tie ID later entry must win: %v", err)
	}
}

func TestFreezeMissingMessageRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"), "[]")
	err := CheckFreeze(dir, filepath.Join(t.TempDir(), "none"), false)
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("want message refusal, got %v", err)
	}
}

func TestFixesNumber(t *testing.T) {
	cases := []struct {
		msg  string
		num  int
		want bool
	}{
		{"Fixes #7\n", 7, true},
		{"fix: x\n\nFixes: #12\n", 12, true},
		{"fixes  #3", 3, true},
		{"Closes #7", 7, true},
		{"Fixed #7", 7, true},
		{"Resolves #7", 7, true},
		{"Fix #7", 7, true},
		{"Close #7", 7, true},
		{"Resolve #7", 7, true},
		{"Closed #7", 7, true},
		{"Resolved #7", 7, true},
		{"Fixes o/r#7", 7, true},
		{"Fixes https://github.com/o/r/issues/7", 7, true},
		{"Fixes http://github.com/o/r/issues/7", 0, false},
		{"Fixes #07", 0, false},
		{"# note >8\nFixes #7", 7, true},
		{"Fixes other/r#7", 0, false},
		{"Fixes #1, #2", 1, true},
		{"Mentions #9 only", 0, false},
		{"fix: mention #9 only", 0, false},
		{"Fixes #0", 0, false},
		{"Fixes #", 0, false},
		{"Refs #7", 0, false},
		{"Fixes #123456789", 123456789, true},
		{"Fixes #1234567890", 0, false},
	}
	for _, c := range cases {
		nums := closingNumbers(c.msg, "o/r")
		got, ok := 0, len(nums) > 0
		if ok {
			got = nums[0]
		}
		if got != c.num || ok != c.want {
			t.Errorf("%q: got %d %v want %d %v",
				c.msg, got, ok, c.num, c.want)
		}
	}
}

func TestHasRegressionTest(t *testing.T) {
	cases := []struct {
		paths []string
		want  bool
	}{
		{[]string{"internal/gate/a_test.go"}, true},
		{[]string{"internal/gate/a_test.rs"}, true},
		{[]string{"kernel_test.cu"}, true},
		{[]string{"spec.feature"}, true},
		{[]string{"test/a.json"}, true},
		{[]string{"tests/x.json"}, true},
		{[]string{"a/b/testdata/x"}, true},
		{[]string{"notes.txt"}, true},
		{[]string{"notes.rst"}, true},
		{[]string{"notes.adoc"}, true},
		{[]string{"docs/x.md", "README.md"}, true},
		{[]string{"docs/helper.go"}, false},
		{[]string{"internal/gate/a.go"}, false},
		{[]string{"docs/x.md", "internal/gate/a.go"}, false},
		{nil, false},
	}
	for _, c := range cases {
		if got := hasRegressionTest(c.paths, nil); got != c.want {
			t.Errorf("%v: got %v want %v", c.paths, got, c.want)
		}
	}
}
