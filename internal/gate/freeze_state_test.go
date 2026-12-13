// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const testFreezeRef = "refs/lm-freeze/main"

func heldJSON(number int) string {
	return fmt.Sprintf(`[{"number":%d,"title":"[CI] job",`+
		`"state":"OPEN","labels":[{"name":"held-for-owner"}]}]`, number)
}

func TestFreezeHeldIssueDoesNotBlockCommit(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		heldJSON(7))
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeHeldIssuePendingRefused(t *testing.T) {
	for _, runs := range []string{"[]", ""} {
		dir := freezeRepo(t)
		r := runs
		if r == "" {
			r = runJSON(originSHA(t, dir), "in_progress", "")
		}
		fakeGHState(t, r, heldJSON(7))
		stage(t, dir, "internal/gate/a_test.go", "package gate\n")
		err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
		if err == nil || !strings.Contains(err.Error(), "no commit") {
			t.Fatalf("runs=%s: want freeze refusal, got %v", r, err)
		}
		err = CheckFreeze(dir, messageFile(t, "fix: x\n\nFixes #7\n"),
			false)
		if err == nil || !strings.Contains(err.Error(), "held issue") {
			t.Fatalf("runs=%s: want held-target refusal, got %v", r, err)
		}
	}
}

func TestFreezeHeldIssueFailedRunIsBlocking(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		heldJSON(7))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "Fixes #") {
		t.Fatalf("want a fix target, got %v", err)
	}
	if err := CheckFreeze(dir, messageFile(t,
		"fix: x\n\nFixes #7\n"), false); err != nil {
		t.Fatalf("a failed run makes the held issue blocking: %v", err)
	}
}

func TestFreezeHeldIssueIsNotAFixTarget(t *testing.T) {
	dir := freezeRepo(t)
	both := fmt.Sprintf(`[{"number":7,"title":"[CI] a","state":"OPEN"},` +
		`{"number":8,"title":"[CI] b","state":"OPEN",` +
		`"labels":[{"name":"held-for-owner"}]}]`)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		both)
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n\nFixes #8\n"), false)
	if err == nil || !strings.Contains(err.Error(), "held issue") {
		t.Fatalf("want held-target refusal, got %v", err)
	}
}

func TestFreezeFixAllowedForFailedRunWithoutIssue(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		"[]")
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	if err := CheckFreeze(dir, messageFile(t, "fix: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeFetchFailureRefused(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "remote", "remove", "origin")
	fakeGHState(t, "[]", "[]")
	for _, push := range []bool{false, true} {
		err := CheckFreeze(dir, messageFile(t, "feat: x\n"), push)
		if err == nil || !strings.Contains(err.Error(), "push URL") {
			t.Fatalf("push=%v: want fetch refusal, got %v", push, err)
		}
	}
}

func TestFreezeRunListErrorRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "[]", "[]")
	t.Setenv("LM_FAKE_RUN_ERR", "1")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "cannot read GitHub") {
		t.Fatalf("want run read refusal, got %v", err)
	}
}

func TestFreezeReadArgs(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	t.Setenv("LM_FAKE_CHECK_ARGS", "1")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeReadsFreshOrigin(t *testing.T) {
	dir := freezeRepo(t)
	remote := strings.TrimSpace(gitOut(t, dir, "remote", "get-url",
		"origin"))
	other := filepath.Join(t.TempDir(), "other")
	runGit(t, filepath.Dir(other), "clone", "-q", remote, "other")
	runGit(t, other, "config", "user.email", "t@example.invalid")
	runGit(t, other, "config", "user.name", "t")
	writeAt(t, other, "new.txt", "n\n")
	runGit(t, other, "add", "new.txt")
	runGit(t, other, "commit", "-q", "-m", "new")
	runGit(t, other, "push", "-q", "origin", "main")
	newSHA := strings.TrimSpace(gitOut(t, other, "rev-parse", "HEAD"))
	if newSHA == originSHA(t, dir) {
		t.Fatal("the second clone did not advance origin")
	}
	fakeGHState(t, runJSON(newSHA, "completed", "success"), "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestReadFreezeRefBad(t *testing.T) {
	dir := freezeRepo(t)
	p := filepath.Join(dir, ".git", "refs", "lm-freeze", "main")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("not a commit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readFreezeRef(dir, testFreezeRef); err == nil ||
		!strings.Contains(err.Error(), "origin/main") {
		t.Fatalf("want origin/main refusal, got %v", err)
	}
}

func TestReadFreezeRefIgnoresFetchHead(t *testing.T) {
	dir := freezeRepo(t)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-ref", testFreezeRef, "HEAD")
	if err := os.WriteFile(filepath.Join(dir, ".git", "FETCH_HEAD"),
		[]byte(strings.Repeat("a", 64)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := readFreezeRef(dir, testFreezeRef)
	if err != nil || got != head {
		t.Fatalf("got %q %v want %q", got, err, head)
	}
}

func TestStagedPathsBrokenIndex(t *testing.T) {
	dir := freezeRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".git", "index"),
		[]byte("broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := stagedPaths(dir); err == nil ||
		!strings.Contains(err.Error(), "staged change") {
		t.Fatalf("want staged-change refusal, got %v", err)
	}
}

func TestGhReadCap(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "[]", "[]")
	pad := MaxScanBytes - len("[]")
	t.Setenv("LM_FAKE_PAD", strconv.Itoa(pad))
	out, err := ghRead(context.Background(), dir, "run", "list")
	if err != nil || len(out) != MaxScanBytes {
		t.Fatalf("at cap: len=%d err=%v", len(out), err)
	}
	t.Setenv("LM_FAKE_PAD", strconv.Itoa(pad+1))
	if _, err := ghRead(context.Background(), dir, "run", "list"); err == nil ||
		!strings.Contains(err.Error(), "memory cap") {
		t.Fatalf("past cap: want memory-cap refusal, got %v", err)
	}
}

func TestPushedPathsTooMany(t *testing.T) {
	dir := freezeRepo(t)
	for i := 0; i < 5000; i++ {
		name := fmt.Sprintf("p%05d.txt", i)
		if err := os.WriteFile(filepath.Join(dir, name),
			[]byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "at limit")
	paths, _, err := pushedPaths(dir)
	if err != nil || len(paths) != 5000 {
		t.Fatalf("at limit: len=%d err=%v", len(paths), err)
	}
	runGit(t, dir, "rm", "-q", "base.txt")
	runGit(t, dir, "commit", "-q", "--amend", "--no-edit")
	if _, _, err := pushedPaths(dir); err == nil ||
		!strings.Contains(err.Error(), "too many paths") {
		t.Fatalf("5000 added + 1 deleted must fail, got %v", err)
	}
	runGit(t, dir, "checkout", "HEAD~1", "--", "base.txt")
	name := fmt.Sprintf("p%05d.txt", 5000)
	if err := os.WriteFile(filepath.Join(dir, name),
		[]byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", name)
	runGit(t, dir, "commit", "-q", "--amend", "--no-edit")
	if _, _, err := pushedPaths(dir); err == nil ||
		!strings.Contains(err.Error(), "too many paths") {
		t.Fatalf("past limit: want path-cap refusal, got %v", err)
	}
}

func TestReadMessageAtLimit(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "msg")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(MaxScanBytes); err != nil {
		t.Fatal(err)
	}
	msg, err := readMessage(f.Name())
	if err != nil || len(msg) != MaxScanBytes {
		t.Fatalf("at cap: len=%d err=%v", len(msg), err)
	}
}

func TestParseSlug(t *testing.T) {
	cases := []struct {
		url  string
		want string
		ok   bool
	}{
		{"https://github.com/owner/repo.git", "owner/repo", true},
		{"https://github.com/owner/repo/", "owner/repo", true},
		{"http://github.com/owner/repo.git", "", false},
		{"git@github.com:owner/repo.git", "owner/repo", true},
		{"ssh://git@github.com/owner/repo.git", "owner/repo", true},
		{"https://example.test/owner/repo", "", false},
		{"https://github.com/owner/repo?token=x", "", false},
		{"https://github.com/owner", "", false},
		{"https://github.com//repo", "", false},
		{"https://github.com/owner/.git", "", false},
		{"git@github.com:owner/repo/extra", "", false},
	}
	for _, c := range cases {
		got, err := parseSlug(c.url)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("%q: got %q %v want %q %v",
				c.url, got, err, c.want, c.ok)
		}
	}
}

func TestFreezeRepoLock(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	t.Setenv("LM_FAKE_CHECK_ENV", "1")
	t.Setenv("GH_REPO", "evil/fork")
	t.Setenv("GH_HOST", "evil.example")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeFixNamesSecondOpenIssue(t *testing.T) {
	dir := freezeRepo(t)
	both := fmt.Sprintf(`[{"number":6,"title":"[CI] a","state":"CLOSED"},` +
		`{"number":7,"title":"[CI] b","state":"OPEN"}]`)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		both)
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t, "fix: x\n\nFixes #6\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeNoIssueDocsOnlyRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		"[]")
	stage(t, dir, "docs/x.md", "# x\n")
	err := CheckFreeze(dir, messageFile(t, "docs: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want docs-only refusal, got %v", err)
	}
}

func TestFreezeOpenIssueCodeOnlyRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n\nFixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want code-only refusal, got %v", err)
	}
}

func TestFreezeNoRunOpenIssueFix(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "[]", issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t, "fix: x\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
	dir = freezeRepo(t)
	fakeGHState(t, "[]", issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n\nFixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want test refusal, got %v", err)
	}
}

func TestFreezeDeletedTestCommitRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "internal/gate/a_test.go")
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		"[]")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want deletion refusal, got %v", err)
	}
}

func TestFreezeDeletedTestPushRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test and code")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "internal/gate/a_test.go")
	writeAt(t, dir, "internal/gate/a.go", "package gate\n// change\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "fix: x")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		"[]")
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want push deletion refusal, got %v", err)
	}
}

func TestGithubSlug(t *testing.T) {
	dir := freezeRepo(t)
	if _, err := githubSlug(dir); err == nil {
		t.Fatal("a local origin is not a GitHub URL")
	}
	runGit(t, dir, "remote", "set-url", "origin",
		"https://github.com/owner/repo.git")
	got, err := githubSlug(dir)
	if err != nil || got != "owner/repo" {
		t.Fatalf("got %q %v", got, err)
	}
	runGit(t, dir, "remote", "remove", "origin")
	if _, err := githubSlug(dir); err == nil {
		t.Fatal("a missing origin must fail")
	}
}
