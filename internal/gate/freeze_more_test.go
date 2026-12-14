// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFirstLine(t *testing.T) {
	if got := firstLine(" a \n b \n"); got != "a" {
		t.Fatalf("got %q", got)
	}
	long := strings.Repeat("x", 300)
	if got := firstLine(long); len(got) != 240 {
		t.Fatalf("got length %d", len(got))
	}
	if got := firstLine(""); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestShortSHA(t *testing.T) {
	if got := shortSHA("0123456789abcdef"); got != "0123456789ab" {
		t.Fatalf("got %q", got)
	}
	if got := shortSHA("abc"); got != "abc" {
		t.Fatalf("got %q", got)
	}
}

func TestReadMessageRejects(t *testing.T) {
	if _, err := readMessage(" "); err == nil {
		t.Fatal("an empty path must fail")
	}
	f, err := os.CreateTemp(t.TempDir(), "msg")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(MaxScanBytes + 1); err != nil {
		t.Fatal(err)
	}
	if _, err := readMessage(f.Name()); err == nil ||
		!strings.Contains(err.Error(), "size cap") {
		t.Fatalf("an oversize message must fail, got %v", err)
	}
}

func TestPushedPathsAndUnpushedCountFailOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := pushedPaths(dir); err == nil {
		t.Fatal("pushedPaths must fail outside a repository")
	}
	if _, err := unpushedCount(dir, "x"); err == nil {
		t.Fatal("unpushedCount must fail outside a repository")
	}
}

func TestFreezeDetachedHeadRefused(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "checkout", "-q", "--detach")
	fakeGHState(t, "[]", "[]")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "current branch") {
		t.Fatalf("want branch refusal, got %v", err)
	}
}

func TestFreezeIssueReadFailure(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"[]")
	t.Setenv("LM_FAKE_ISSUE_ERR", "1")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "cannot read GitHub") {
		t.Fatalf("want issue read refusal, got %v", err)
	}
}

func TestFreezeBadIssuesJSON(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "success"),
		"not json")
	err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false)
	if err == nil || !strings.Contains(err.Error(), "bad JSON") {
		t.Fatalf("want bad-JSON refusal, got %v", err)
	}
}

func TestFreezePushUnbornBranch(t *testing.T) {
	src := freezeRepo(t)
	remote := strings.TrimSpace(gitOut(t, src, "remote", "get-url",
		"origin"))
	dir := filepath.Join(t.TempDir(), "empty")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	runGit(t, dir, "remote", "add", "origin", remote)
	sha := originSHA(t, src)
	fakeGHState(t, runJSON(sha, "completed", "success"), "[]")
	err := CheckFreeze(dir, "", true)
	if err == nil || !strings.Contains(err.Error(), "unpushed commits") {
		t.Fatalf("want unborn-branch refusal, got %v", err)
	}
}

func TestRedactCreds(t *testing.T) {
	got := redactCreds("fatal: https://user:tok@github.com/o/r.git")
	if strings.Contains(got, "tok") ||
		!strings.Contains(got, "{REDACTED}") {
		t.Fatalf("token leaked: %s", got)
	}
}

func TestHooksDropGoDebug(t *testing.T) {
	files := []string{"scripts/hooks/pre-commit.sh",
		"scripts/hooks/post-commit.sh", "scripts/hooks/pre-push.sh",
		"scripts/hooks/commit-msg.sh",
		"scripts/gate.sh", "scripts/tier2.sh", "scripts/ci-check.sh",
		"scripts/review-pack.sh", "scripts/review-sync.sh"}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join("..", "..", f))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "GODEBUG") {
			t.Errorf("%s must drop GODEBUG", f)
		}
	}
}

func TestGhReadRefusesRelativePath(t *testing.T) {
	dir := t.TempDir()
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".bat"
	}
	for _, n := range []string{"gh" + ext, "git" + ext} {
		if err := os.WriteFile(filepath.Join(dir, n),
			[]byte("@echo []\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	old := ghCommand
	ghCommand = "." + string(filepath.Separator) + "gh" + ext
	t.Cleanup(func() { ghCommand = old })
	if _, err := ghRead(context.Background(), dir, "run",
		"list"); err == nil || !strings.Contains(err.Error(), "relative") {
		t.Fatalf("want relative-path refusal, got %v", err)
	}
	cmd := exec.Command(os.Args[0])
	cmd.Dir = dir
	cmd.Env = []string{"LM_CHECK_REL_TOOL=1",
		"LM_CHECK_ROOT=" + t.TempDir(), "GODEBUG=execerrdot=0",
		"PATH=.", "PATHEXT=.COM;.EXE;.BAT;.CMD"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("CheckToolPaths relative check failed: %v: %s",
			err, out)
	}
}

func TestCappedWriterAtAndPastLimit(t *testing.T) {
	w := &cappedWriter{max: 4096}
	if _, err := w.Write(make([]byte, 4096)); err != nil || w.over {
		t.Fatalf("at cap: err=%v over=%v", err, w.over)
	}
	if _, err := w.Write([]byte("x")); err == nil || !w.over {
		t.Fatalf("past cap: err=%v over=%v", err, w.over)
	}
	w2 := &cappedWriter{max: 4}
	if _, err := w2.Write([]byte("12345")); err == nil || !w2.over {
		t.Fatalf("first overflow: err=%v over=%v", err, w2.over)
	}
	if _, err := w2.Write([]byte("a")); err == nil || w2.buf.Len() != 0 {
		t.Fatalf("second write after overflow: err=%v len=%d",
			err, w2.buf.Len())
	}
}

func TestFreezeDefaultTimeout(t *testing.T) {
	if freezeTimeout != 60*time.Second {
		t.Fatalf("freezeTimeout is %s, want 60 s", freezeTimeout)
	}
}

func TestSafeEnvDropsGoDebug(t *testing.T) {
	t.Setenv("GODEBUG", "execerrdot=0")
	t.Setenv("GH_DEBUG", "api")
	t.Setenv("GH_REPO", "other/repo")
	t.Setenv("GH_HOST", "evil.example")
	t.Setenv("LM_KEEP_ENV", "1")
	for i, env := range [][]string{safeEnv(), ghEnv()} {
		kept := false
		for _, kv := range env {
			u := strings.ToUpper(kv)
			if strings.HasPrefix(u, "GODEBUG=") || (i == 1 &&
				(strings.HasPrefix(u, "GH_DEBUG=") ||
					strings.HasPrefix(u, "GH_REPO=") ||
					(strings.HasPrefix(u, "GH_HOST=") &&
						kv != "GH_HOST=github.com"))) {
				t.Fatalf("blocked env survived: %s", kv)
			}
			kept = kept || kv == "LM_KEEP_ENV=1"
		}
		if !kept {
			t.Fatal("LM_KEEP_ENV=1 dropped after filtered var")
		}
	}
}

func TestGhStderrRedacted(t *testing.T) {
	dir := freezeRepo(t)
	fakeGHState(t, "[]", "[]")
	t.Setenv("LM_FAKE_STDERR",
		"fatal: https://user:tok@github.com/o/r.git")
	_, err := ghRead(context.Background(), dir, "run", "list")
	if err == nil || strings.Contains(err.Error(), "tok") ||
		!strings.Contains(err.Error(), "{REDACTED}") {
		t.Fatalf("want redacted stderr, got %v", err)
	}
}

func TestCommitMsgHookClearsGoDebug(t *testing.T) {
	body := "if [ \"${GODEBUG+set}\" = set ]; then exit 9; fi\nexit 0\n"
	dir := commitMsgRepo(t, body)
	msg := messageFile(t, "feat: x\n")
	out, code := runHook(t, dir, "commit-msg", []string{msg}, "",
		"GODEBUG=execerrdot=0")
	if code != 0 {
		t.Fatalf("GODEBUG survived hook: %d %s", code, out)
	}
}

func TestClosingNumbersAll(t *testing.T) {
	nums := broadClosingNumbers("Fixes #0, #1, #2\nCloses o/r#3", "o/r")
	if len(nums) != 3 || nums[0] != 1 || nums[1] != 2 ||
		nums[2] != 3 {
		t.Fatalf("got %v", nums)
	}
	if got := broadClosingNumbers("Fixes #0", "o/r"); len(got) != 0 {
		t.Fatalf("#0 must be ignored, got %v", got)
	}
}

func TestGhReadRefusesToolInsideWorktree(t *testing.T) {
	dir := freezeRepo(t)
	binDir := filepath.Join(dir, ".cache", "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "gh"
	if runtime.GOOS == "windows" {
		name = "gh.bat"
	}
	if err := os.WriteFile(filepath.Join(binDir, name),
		[]byte("@echo []\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir)
	old := ghCommand
	ghCommand = "gh"
	t.Cleanup(func() { ghCommand = old })
	_, err := ghRead(context.Background(), dir, "run", "list")
	if err == nil || !strings.Contains(err.Error(), "inside") {
		t.Fatalf("want inside-worktree refusal, got %v", err)
	}
}

func TestCheckToolPaths(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "repo")
	bin := filepath.Join(dir, "bin")
	vaultBin := filepath.Join(base, "leviathan-meanders-vault", "bin")
	for _, d := range []string{bin, vaultBin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := CheckToolPaths(dir); err != nil {
		t.Fatalf("clean PATH must pass: %v", err)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".bat"
	}
	for _, p := range []string{
		filepath.Join(bin, "git"+ext),
		filepath.Join(vaultBin, "gh"+ext),
	} {
		if err := os.WriteFile(p, []byte("@echo []\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldPath := os.Getenv("PATH")
	t.Setenv("PATH", bin)
	if err := CheckToolPaths(dir); err == nil {
		t.Fatal("a tool inside the worktree must be refused")
	}
	t.Chdir(dir)
	if err := CheckToolPaths("."); err == nil {
		t.Fatal("a tool inside a relative root must be refused")
	}
	t.Setenv("PATH", vaultBin+string(os.PathListSeparator)+oldPath)
	if err := CheckToolPaths(dir); err == nil {
		t.Fatal("a tool inside the vault must be refused")
	}
	t.Setenv("PATH", t.TempDir())
	if err := CheckToolPaths(dir); err == nil {
		t.Fatal("missing git must fail closed")
	}
	gitOnly := t.TempDir()
	if err := os.WriteFile(filepath.Join(gitOnly, "git"+ext),
		[]byte("@echo ok\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", gitOnly)
	if err := CheckToolPaths(dir); err != nil {
		t.Fatalf("missing optional gh must pass: %v", err)
	}
}

func TestGitCappedAtAndPastLimit(t *testing.T) {
	dir := freezeRepo(t)
	body := strings.Repeat("a", 64)
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", body)
	want := body + "\n\n"
	got, err := gitCapped(dir, len(want), "log", "-1", "--format=%B",
		"HEAD")
	if err != nil || got != want {
		t.Fatalf("at cap: got %q err=%v want %q", got, err, want)
	}
	if _, err := gitCapped(dir, len(want)-1, "log", "-1", "--format=%B",
		"HEAD"); err == nil || !strings.Contains(err.Error(), "size cap") {
		t.Fatalf("past cap: want size-cap refusal, got %v", err)
	}
	if _, err := gitCapped(dir, MaxScanBytes, "log", "-1", "--format=%B",
		"refs/heads/no-such"); err == nil ||
		strings.Contains(err.Error(), "size cap") {
		t.Fatalf("bad ref must fail without size-cap error, got %v", err)
	}
	if err := freezeFail(context.Background(), "gh run", ""); err == nil ||
		!strings.Contains(err.Error(), "the command failed") {
		t.Fatalf("empty stderr fallback: got %v", err)
	}
	runGit(t, dir, "remote", "remove", "origin")
	if err := checkResolvedPushURL(dir, "x"); err == nil {
		t.Fatal("missing origin must fail checkResolvedPushURL")
	}
	runGit(t, dir, "remote", "add", "origin", "https://github.com/a/b.git")
	runGit(t, dir, "remote", "set-url", "--add", "--push", "origin",
		"https://github.com/a/b.git")
	runGit(t, dir, "remote", "set-url", "--add", "--push", "origin",
		"https://github.com/c/d.git")
	if err := checkResolvedPushURL(dir,
		"https://github.com/a/b.git"); err == nil {
		t.Fatal("two resolved push URLs must fail checkResolvedPushURL")
	}
}

func TestInsideToolCaseAndLink(t *testing.T) {
	base := t.TempDir()
	wantCase := runtime.GOOS == "windows"
	if got := insideTool(filepath.Join(base, "Repo"),
		filepath.Join(base, "repo", "git")); got != wantCase {
		t.Fatalf("case check: got %v want %v", got, wantCase)
	}
	dir := filepath.Join(base, "work")
	bin := filepath.Join(dir, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "outside-link")
	if runtime.GOOS == "windows" {
		out, err := exec.Command("cmd", "/c", "mklink", "/J", link,
			bin).CombinedOutput()
		if err != nil {
			t.Fatalf("mklink: %v: %s", err, out)
		}
	} else if err := os.Symlink(filepath.Join("work", "bin"),
		link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	tool := filepath.Join(link, "git")
	if err := os.WriteFile(tool, []byte("x\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !insideTool(dir, tool) {
		t.Fatal("a link pointing into the worktree must be refused")
	}
}
