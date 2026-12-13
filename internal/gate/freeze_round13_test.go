// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A graft can hide an unpushed commit, so the freeze refuses one.
// A graft or shallow file refuses the commit and the push.
func TestFreezeHistoryFilesRefused(t *testing.T) {
	cases := []struct {
		name string
		make func(*testing.T, string)
	}{
		{"grafts", func(t *testing.T, dir string) {
			if err := os.MkdirAll(filepath.Join(dir, ".git", "info"),
				0o755); err != nil {
				t.Fatal(err)
			}
			writeAt(t, dir, ".git/info/grafts", "graft\n")
		}},
		{"shallow", func(t *testing.T, dir string) {
			writeAt(t, dir, ".git/shallow", "shallow\n")
		}},
	}
	for _, c := range cases {
		for _, push := range []bool{false, true} {
			dir := freezeRepo(t)
			c.make(t, dir)
			err := CheckFreeze(dir, messageFile(t, "feat: x\n"),
				push)
			if err == nil || !strings.Contains(err.Error(),
				"graft") {
				t.Fatalf("%s push=%v: want refusal, got %v",
					c.name, push, err)
			}
		}
	}
}

// A push of a feature while a blocking issue is open is refused.
func TestFreezePushOpenIssueRefusesFeature(t *testing.T) {
	dir := freezeRepo(t)
	writeAt(t, dir, "internal/gate/a.go", "package gate\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "feat: x")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		issueJSON(7, "OPEN"))
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "Fixes #") {
		t.Fatalf("want Fixes # refusal, got %v", err)
	}
}

// A fix with no blocking issue must not name an issue to close.
func TestFreezePushNoIssueRejectsClosingKeyword(t *testing.T) {
	for _, msg := range []string{"Fixes #999", "Fix #999"} {
		dir := freezeRepo(t)
		writeAt(t, dir, "internal/gate/a_test.go", "package gate\n")
		runGit(t, dir, "add", "-A")
		runGit(t, dir, "commit", "-q", "-m", "fix: x\n\n"+msg)
		fakeGHState(t, runJSON(originSHA(t, dir), "completed",
			"failure"), "[]")
		err := CheckFreeze(dir, "", true)
		if err == nil ||
			!strings.Contains(err.Error(), "no closing keyword") {
			t.Fatalf("%q: want no-closing-keyword refusal, got %v",
				msg, err)
		}
	}
}

// A closing keyword and its reference may be split by a newline.
func TestBroadClosingNumbersNewline(t *testing.T) {
	got := broadClosingNumbers("Fixes\n#5", "o/r")
	if len(got) != 1 || got[0] != 5 {
		t.Fatalf("newline closing clause must be caught, got %v", got)
	}
}

// Every closing keyword form, including the singulars, is caught.
func TestBroadClosingNumbersKeywords(t *testing.T) {
	cases := []struct {
		msg  string
		want []int
	}{
		{"Fix #8", []int{8}},
		{"Close #8", []int{8}},
		{"Resolve #8", []int{8}},
		{"Fixes #1,\n#8", []int{1, 8}},
	}
	for _, c := range cases {
		got := broadClosingNumbers(c.msg, "o/r")
		if len(got) != len(c.want) {
			t.Errorf("%q: got %v want %v", c.msg, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%q: got %v want %v", c.msg, got, c.want)
				break
			}
		}
	}
}

// Case folding covers an uppercase test path and doc extension.
func TestPathCaseFolding(t *testing.T) {
	if !isTestPath("internal/gate/A_TEST.GO") {
		t.Error("an uppercase test path must count")
	}
	if !isDocPath("README.MD") {
		t.Error("an uppercase doc extension must count")
	}
	if isTestPath("docs/A_TEST.GO") {
		t.Error("a docs/ path is never a test path")
	}
}

// GitHub's documented SSH hosts and the port 443 form are accepted.
func TestParseSlugSSH(t *testing.T) {
	for _, u := range []string{
		"ssh://git@github.com:22/owner/repo.git",
		"ssh://git@github.com:443/owner/repo.git",
		"ssh://git@ssh.github.com/owner/repo.git",
		"ssh://git@ssh.github.com:22/owner/repo.git",
		"ssh://git@ssh.github.com:443/owner/repo.git",
	} {
		got, err := parseSlug(u)
		if err != nil || got != "owner/repo" {
			t.Errorf("%q: got %q %v", u, got, err)
		}
	}
}

// A held issue becomes blocking after every repository failure.
func TestFreezeHeldIssueFailureConclusions(t *testing.T) {
	for _, conclusion := range []string{
		"failure", "timed_out", "action_required", "stale",
	} {
		dir := freezeRepo(t)
		fakeGHState(t, runJSON(originSHA(t, dir), "completed",
			conclusion), heldJSON(7))
		stage(t, dir, "internal/gate/a_test.go", "package gate\n")
		err := CheckFreeze(dir, messageFile(t, "fix: x\n"), false)
		if err == nil || !strings.Contains(err.Error(), "Fixes #") {
			t.Fatalf("%s: want a fix target, got %v", conclusion, err)
		}
		if err := CheckFreeze(dir, messageFile(t,
			"fix: x\n\nFixes #7\n"), false); err != nil {
			t.Fatalf("%s: the held issue must be nameable: %v",
				conclusion, err)
		}
	}
}

// The repository-failure set is exact.
func TestRepoFailure(t *testing.T) {
	for _, c := range []string{"failure", "timed_out",
		"action_required", "stale"} {
		if !repoFailure(c) {
			t.Errorf("%q must be a repository failure", c)
		}
	}
	for _, c := range []string{"success", "cancelled", "skipped", ""} {
		if repoFailure(c) {
			t.Errorf("%q must not be a repository failure", c)
		}
	}
}

// A configured commentString is honored.
func TestFreezeCommentString(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "config", "core.commentString", ";")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n; Fixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("a commentString keyword must be ambiguous: %v", err)
	}
	if err := CheckFreeze(dir, messageFile(t,
		"fix: x\n\nFixes #7\n"), false); err != nil {
		t.Fatalf("a plain Fixes line must pass: %v", err)
	}
}

// The gh read is pinned to github.com.
func TestGhEnvPinsHost(t *testing.T) {
	t.Setenv("GH_HOST", "evil.test")
	t.Setenv("GH_REPO", "evil/fork")
	found := false
	for _, kv := range ghEnv() {
		if strings.HasPrefix(kv, "GH_HOST=") {
			found = true
			if kv != "GH_HOST=github.com" {
				t.Fatalf("wrong host: %q", kv)
			}
		}
		if strings.HasPrefix(kv, "GH_REPO=") {
			t.Fatalf("GH_REPO was kept: %q", kv)
		}
	}
	if !found {
		t.Fatal("GH_HOST=github.com is missing")
	}
}

// A `-c` comment override is honored by git stripspace.
func TestFreezeCommentOverride(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.commentChar'=';'")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n; Fixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("a -c comment keyword must be ambiguous: %v", err)
	}
	t.Setenv("git_config_count", "0")
	kept := false
	for _, kv := range configEnv() {
		if strings.EqualFold(kv, "git_config_count=0") {
			kept = true
		}
	}
	if !kept {
		t.Fatal("lowercase git_config_count dropped by configEnv")
	}
}

// Git's configured comment character is stripped before the fix scan.
func TestFreezeCommentChar(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "config", "core.commentChar", ";")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n; Fixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("a semicolon comment must be ambiguous: %v", err)
	}
	cut := "fix: x\n; ------------------------ >8 ------------------------\n" +
		"Fixes #7\n"
	if err := CheckFreeze(dir, messageFile(t, cut), false); err == nil ||
		!strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("a semicolon scissors line must be ambiguous: %v", err)
	}
	if err := CheckFreeze(dir, messageFile(t,
		"fix: x\n\nFixes #7\n"), false); err != nil {
		t.Fatalf("a real Fixes line must pass: %v", err)
	}
}

// A closing keyword on a comment line is ambiguous and refused.
func TestFreezeCommentClosingAmbiguous(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	err := CheckFreeze(dir, messageFile(t, "fix: x\n# Fixes #7\n"), false)
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("want ambiguous comment refusal, got %v", err)
	}
	if err := CheckFreeze(dir, messageFile(t,
		"fix: x\n\nFixes #7\n"), false); err != nil {
		t.Fatalf("a plain Fixes line must pass: %v", err)
	}
}

// A non-scissors >8 comment must not hide a fix for an open issue.
func TestFreezeGreaterThanEightCommentNotScissors(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t,
		"fix: x\n# values >8 are rejected\n\nFixes #7\n")
	if err := CheckFreeze(dir, msg, false); err != nil {
		t.Fatalf("a >8 comment must not hide Fixes #7: %v", err)
	}
}

// A push reads raw closing keywords on verbatim # lines without
// --strip-comments.
func TestFreezePushVerbatimCommentLine(t *testing.T) {
	dir := freezeRepo(t)
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	runGit(t, dir, "commit", "-q", "--cleanup=verbatim",
		"-m", "fix: x\n\n# Fixes #7\n")
	sha := originSHA(t, dir)
	fakeGHState(t, runJSON(sha, "completed", "failure"),
		issueJSON(7, "OPEN"))
	if err := CheckFreeze(dir, "", true); err != nil {
		t.Fatalf("push with open issue and # Fixes #7 must pass: %v",
			err)
	}
	fakeGHState(t, runJSON(sha, "completed", "failure"), "[]")
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "no closing keyword") {
		t.Fatalf("push with no open issue must reject # Fixes #7: %v",
			err)
	}
}

// core.commentChar=auto and core.commentString=auto are refused
// fail-closed because git commit chooses the character from the buffer.
func TestFreezeCommentCharAutoRefused(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "config", "core.commentChar", "auto")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	msg := messageFile(t, "fix: x\n# heading\n; Fixes #7\n")
	if err := CheckFreeze(dir, msg, false); err == nil ||
		!strings.Contains(err.Error(), "auto is not allowed") {
		t.Fatalf("core.commentChar=auto must fail closed: %v", err)
	}
	dir2 := freezeRepo(t)
	runGit(t, dir2, "config", "core.commentString", "auto")
	fakeGHState(t, runJSON(originSHA(t, dir2), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir2, "internal/gate/a_test.go", "package gate\n")
	if err := CheckFreeze(dir2, msg, false); err == nil ||
		!strings.Contains(err.Error(), "auto is not allowed") {
		t.Fatalf("core.commentString=auto must fail closed: %v", err)
	}
	dir3 := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir3), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir3, "internal/gate/a_test.go", "package gate\n")
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.commentChar'='auto'")
	if err := CheckFreeze(dir3, msg, false); err == nil ||
		!strings.Contains(err.Error(), "auto is not allowed") {
		t.Fatalf("-c commentChar=auto must fail closed: %v", err)
	}
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.commentChar'='AUTO'")
	if err := CheckFreeze(dir3, msg, false); err == nil ||
		!strings.Contains(err.Error(), "auto is not allowed") {
		t.Fatalf("-c commentChar=AUTO must fail closed: %v", err)
	}
	t.Setenv("GIT_CONFIG_PARAMETERS", "'bad")
	if err := CheckFreeze(dir3, msg, false); err == nil ||
		!strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("malformed GIT_CONFIG_PARAMETERS must fail closed: %v",
			err)
	}
}
