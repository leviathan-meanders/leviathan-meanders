// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runPair builds a two-run gh fixture.
func runPair(a, b string, aBad, bBad bool) string {
	mk := func(id int, sha string, bad bool) string {
		conclusion := "success"
		if bad {
			conclusion = "failure"
		}
		return fmt.Sprintf(`{"databaseId":%d,"headSha":%q,`+
			`"status":"completed","conclusion":%q}`, id, sha, conclusion)
	}
	return "[" + mk(1, a, aBad) + "," + mk(2, b, bBad) + "]"
}

func TestFreezeDeletedTestPlusDocsRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "internal/gate/a_test.go")
	writeAt(t, dir, "docs/x.md", "# x\n")
	runGit(t, dir, "add", "-A")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	msg := messageFile(t, "fix: x\n\nFixes #7\n")
	err := CheckFreeze(dir, msg, false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want deletion-plus-docs refusal, got %v", err)
	}
}

func TestFreezeDeletedTestPlusDocsPushRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test and code")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "internal/gate/a_test.go")
	writeAt(t, dir, "docs/x.md", "# x\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "fix: x\n\nFixes #7")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want push deletion-plus-docs refusal, got %v", err)
	}
}

func TestFreezeUsesPushURL(t *testing.T) {
	dir := freezeRepo(t)
	other := filepath.Join(t.TempDir(), "real.git")
	runGit(t, filepath.Dir(other), "init", "--bare", "-q", other)
	writeAt(t, dir, "new.txt", "n\n")
	runGit(t, dir, "add", "new.txt")
	runGit(t, dir, "commit", "-q", "-m", "new")
	runGit(t, dir, "push", "-q", other, "main")
	runGit(t, dir, "remote", "set-url", "--push", "origin", other)
	fetchSHA := originSHA(t, dir)
	pushSHA := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if fetchSHA == pushSHA {
		t.Fatal("the two URLs do not differ")
	}
	fakeGHState(t, runPair(fetchSHA, pushSHA, false, true), "[]")
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("want the push URL's failed run, got %v", err)
	}
}

func TestFreezeTooManyIssuesRefused(t *testing.T) {
	dir := freezeRepo(t)
	var b strings.Builder
	b.WriteString("[")
	for i := 1; i <= 100; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"number":%d,"title":"[CI] j",`+
			`"state":"OPEN"}`, i)
	}
	b.WriteString("]")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		b.String())
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "close the old ones") {
		t.Fatalf("want issue-cap refusal, got %v", err)
	}
}

func TestGithubSlugPushURL(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "remote", "set-url", "--push", "origin",
		"https://github.com/owner/real.git")
	got, err := githubSlug(dir)
	if err != nil || got != "owner/real" {
		t.Fatalf("got %q %v", got, err)
	}
}

func TestFreeze99HeldIssuesAllowed(t *testing.T) {
	dir := freezeRepo(t)
	var b strings.Builder
	b.WriteString("[")
	for i := 1; i <= 99; i++ {
		if i > 1 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"number":%d,"title":"[CI] j",`+
			`"state":"OPEN","labels":[{"name":"held-for-owner"}]}`, i)
	}
	b.WriteString("]")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		b.String())
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeRefusesTwoPushURLs(t *testing.T) {
	dir := freezeRepo(t)
	first := strings.TrimSpace(gitOut(t, dir, "remote", "get-url",
		"origin"))
	second := filepath.Join(t.TempDir(), "second.git")
	runGit(t, dir, "remote", "set-url", "--add", "--push", "origin",
		first)
	runGit(t, dir, "remote", "set-url", "--add", "--push", "origin",
		second)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "push URLs") {
		t.Fatalf("want multi-push-URL refusal, got %v", err)
	}
	if _, err := githubSlug(dir); err == nil {
		t.Fatal("githubSlug must refuse two push URLs")
	}
}

func TestFreezeDeletedDocsKeepExemption(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "docs/old.md", "# old\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "docs")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "docs/old.md")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	msg := messageFile(t, "docs: remove old\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezePushHeldIssueAllowed(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		heldJSON(7))
	if err := CheckFreeze(dir, "", true); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeUppercaseHeldLabel(t *testing.T) {
	dir := freezeRepo(t)
	issues := `[{"number":7,"title":"[CI] j","state":"OPEN",` +
		`"labels":[{"name":"HELD-FOR-OWNER"}]}]`
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		issues)
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
}

func TestFreezeDeletedCodePlusDocsRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "code")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "rm", "-q", "internal/gate/a.go")
	writeAt(t, dir, "docs/x.md", "# x\n")
	runGit(t, dir, "add", "-A")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	msg := messageFile(t, "fix: x\n\nFixes #7\n")
	err := CheckFreeze(dir, msg, false)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want deleted-code refusal, got %v", err)
	}
}

func TestFreezeRenamedTestPushRefused(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "test")
	runGit(t, dir, "push", "-q", "origin", "main")
	runGit(t, dir, "config", "diff.renames", "true")
	if err := os.MkdirAll(filepath.Join(dir, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "mv", "internal/gate/a_test.go", "docs/guide.md")
	runGit(t, dir, "commit", "-q", "-m", "fix: x\n\nFixes #7")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "regression test") {
		t.Fatalf("want renamed-test refusal, got %v", err)
	}
}

func TestFreezeFetchErrorRefused(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	msg := messageFile(t, "feat: x\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(t.TempDir(), "missing.git")
	runGit(t, dir, "remote", "set-url", "--push", "origin", missing)
	err := CheckFreeze(dir, msg, false)
	if err == nil || !strings.Contains(err.Error(), "cannot read GitHub") {
		t.Fatalf("want fetch-error refusal, got %v", err)
	}
}

func TestFreezePushTwoCommitsRefused(t *testing.T) {
	dir := freezeRepo(t)
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "commit", "-q", "-m", "feat: smuggled")
	stage(t, dir, "docs/x.md", "# x\n")
	runGit(t, dir, "commit", "-q", "-m", "docs: cover\n\nFixes #7")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "unpushed commits") {
		t.Fatalf("want multi-commit push refusal, got %v", err)
	}
}

func TestFreezePushInsteadOfRefused(t *testing.T) {
	dir := freezeRepo(t)
	orig := strings.TrimSpace(gitOut(t, dir, "remote", "get-url",
		"origin"))
	other := filepath.Join(t.TempDir(), "other.git")
	runGit(t, dir, "config", "url."+other+".pushInsteadOf", orig)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "pushInsteadOf") {
		t.Fatalf("want pushInsteadOf refusal, got %v", err)
	}
}

func TestFreezePushURLMismatchRefused(t *testing.T) {
	dir := freezeRepo(t)
	orig := strings.TrimSpace(gitOut(t, dir, "remote", "get-url",
		"origin"))
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	err := CheckFreezeWithURL(dir, "", "https://example.test/x.git", true)
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("want URL-mismatch refusal, got %v", err)
	}
	if err := CheckFreezeWithURL(dir, "", orig, true); err != nil {
		t.Fatalf("matching URL must pass: %v", err)
	}
}

func TestFreezeClosingKeywordsAndComments(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	fakeGHState(t, runJSON(sha, "completed", "success"), heldJSON(8))
	for _, msg := range []string{
		"fix: x\n\nCloses o/r#8\n",
		"fix: x\n\nResolves https://github.com/o/r/issues/8\n",
		"fix: x\n\nFixes #1, #8\n",
		"fix: x\n\nFix #8\n",
		"fix: x\n\nClose #8\n",
		"fix: x\n\nResolve #8\n",
		"fix: x\n\nFixes #1,\n#8\n",
	} {
		err := CheckFreeze(dir, messageFile(t, msg), false)
		if err == nil || !strings.Contains(err.Error(), "held issue") {
			t.Fatalf("%q: want held refusal, got %v", msg, err)
		}
	}
	fakeGHState(t, runJSON(sha, "completed", "failure"),
		`[{"number":7,"title":"[CI] j","state":""}]`)
	for _, bad := range []string{
		"fix: x\n\nFixes #999, #7\n",
		"# Fixes #7\nfix: x\n",
		"fix: x\n# ------------------------ >8 ------------------------\n" +
			"Fixes #7\n",
		"fix: x\n# ------------------------ >8 ------------------------ " +
			"cut\nFixes #7\n",
	} {
		err := CheckFreeze(dir, messageFile(t, bad), false)
		if err == nil || !strings.Contains(err.Error(), "Fixes #") {
			t.Fatalf("%q: want Fixes refusal, got %v", bad, err)
		}
	}
	okMsg := "fix: x\n\nFixes #999, fixes #7\n"
	if err := CheckFreeze(dir, messageFile(t, okMsg), false); err != nil {
		t.Fatalf("repeated keyword with empty state must pass: %v", err)
	}
	commented := "# leading comment\nfix: check x >8\n\nFixes #7\n"
	if err := CheckFreeze(dir, messageFile(t, commented), false); err != nil {
		t.Fatalf("leading comment and plain >8 must pass: %v", err)
	}
}

func TestFreezePushNoRunAndPendingSayPush(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	for _, runs := range []string{"[]",
		runJSON(sha, "in_progress", "")} {
		fakeGHState(t, runs, "[]")
		err := CheckFreeze(dir, "", true)
		if err == nil || !strings.Contains(err.Error(), "no push is made") {
			t.Fatalf("runs=%s: want push wording, got %v", runs, err)
		}
	}
}

func TestFreezeRefUniqueAndDropped(t *testing.T) {
	a, b := freezeRefName(), freezeRefName()
	if a == b || !strings.HasPrefix(a, "refs/lm-freeze/") ||
		!strings.HasPrefix(b, "refs/lm-freeze/") {
		t.Fatalf("refs must be unique under refs/lm-freeze/: %q %q", a, b)
	}
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatal(err)
	}
	if left := strings.TrimSpace(gitOut(t, dir, "for-each-ref",
		"refs/lm-freeze")); left != "" {
		t.Fatalf("leftover freeze ref after pass: %s", left)
	}
	fakeGHState(t, "[]", "[]")
	_ = CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if left := strings.TrimSpace(gitOut(t, dir, "for-each-ref",
		"refs/lm-freeze")); left != "" {
		t.Fatalf("leftover freeze ref after fail: %s", left)
	}
}

func TestFreezeInsteadOfSlugSplitRefused(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "remote", "set-url", "origin",
		"https://github.com/green/fork.git")
	runGit(t, dir, "config",
		"url.https://github.com/owner/real.git.insteadOf",
		"https://github.com/green/fork.git")
	if _, err := githubSlug(dir); err == nil ||
		!strings.Contains(err.Error(), "changes the GitHub repository") {
		t.Fatalf("slug-changing insteadOf must fail, got %v", err)
	}
	dirNonGH := freezeRepo(t)
	runGit(t, dirNonGH, "remote", "set-url", "origin",
		"https://github.com/owner/repo.git")
	runGit(t, dirNonGH, "config",
		"url.https://example.test/evil.git.insteadOf",
		"https://github.com/owner/repo.git")
	if _, err := githubSlug(dirNonGH); err == nil ||
		!strings.Contains(err.Error(), "changes the GitHub repository") {
		t.Fatalf("non-GitHub insteadOf must fail, got %v", err)
	}
	dir2 := freezeRepo(t)
	runGit(t, dir2, "remote", "set-url", "origin",
		"https://github.com/owner/repo.git")
	runGit(t, dir2, "config",
		"url.ssh://git@github.com/owner/repo.git.insteadOf",
		"https://github.com/owner/repo.git")
	got, err := githubSlug(dir2)
	if err != nil || got != "owner/repo" {
		t.Fatalf("same-slug insteadOf must pass: got %q %v", got, err)
	}
}
