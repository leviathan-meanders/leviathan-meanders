// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// hookRepo makes a repository whose pre-commit hook is the real
// scripts/hooks/pre-commit.sh, which lefthook.yml runs. The hook is
// copied into .git/hooks, so the test never sets the hook folder
// setting (REQ-00-125). There is no vault beside it, so a commit that
// passes the index check stops at "the gate pins are missing".
func hookRepo(t *testing.T) string {
	t.Helper()
	dir := plainRepo(t)
	hook, err := os.ReadFile(filepath.Join("..", "..", "scripts",
		"hooks", "pre-commit.sh"))
	if err != nil {
		t.Fatal(err)
	}
	hooks := filepath.Join(dir, ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), hook,
		0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

// plainRepo makes an empty repository with no hook.
func plainRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "config", "core.autocrlf", "false")
	return dir
}

func isolatedHookEnv(t *testing.T) []string {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			env = append(env, kv)
		}
	}
	return append(env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
}

// commitOutput commits with the hook in .git/hooks. Git reads no
// global or system config here, so a hook folder set on the machine
// cannot hide the hook under test.
func commitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "commit",
		"-q", "-m", "x"}, args...)...)
	cmd.Env = isolatedHookEnv(t)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("the commit must stop: there is no vault")
	}
	return string(out)
}

// TestPreCommitIndexCheck: a plain commit passes the index check; a
// commit -a, which uses a lock index, is refused.
func TestPreCommitIndexCheck(t *testing.T) {
	t.Parallel()
	dir := hookRepo(t)
	f := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(f, []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "a.txt")
	out := commitOutput(t, dir)
	if !strings.Contains(out, "gate pins are missing") {
		t.Fatalf("a plain commit must pass the index check: %s", out)
	}
	if err := os.WriteFile(f, []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out = commitOutput(t, dir, "-a")
	if !strings.Contains(out, "partial index commits") {
		t.Fatalf("commit -a must be refused: %s", out)
	}
}

// pushRepo makes a committed repository with pinned stand-in scripts
// and a vault beside it, so the real pre-push hook reaches its
// checkout checks.
func pushRepo(t *testing.T) string {
	t.Helper()
	dir := plainRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"),
		[]byte(".cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "scripts"),
		0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"gate.sh", "tier2.sh"} {
		p := filepath.Join(dir, "scripts", s)
		if err := os.WriteFile(p, []byte("exit 9\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "x")
	pins := ""
	for _, s := range []string{"scripts/gate.sh", "scripts/tier2.sh"} {
		out, err := exec.Command("git", "-C", dir, "rev-parse",
			":"+s).Output()
		if err != nil {
			t.Fatal(err)
		}
		pins += strings.TrimSpace(string(out)) + " " + s + "\n"
	}
	pol := filepath.Join(filepath.Dir(dir), "leviathan-meanders-vault",
		"policy")
	if err := os.MkdirAll(pol, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pol, "gate-pins.txt"),
		[]byte(pins), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func prePush(t *testing.T, dir, stdin string) string {
	t.Helper()
	cmd := exec.Command(gitBash(t), filepath.Join("..", "..",
		"scripts", "hooks", "pre-push.sh"), "origin", "x")
	abs, err := filepath.Abs(cmd.Args[1])
	if err != nil {
		t.Fatal(err)
	}
	cmd.Args[1] = abs
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Env = isolatedHookEnv(t)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("the push must be blocked")
	}
	return string(out)
}

// TestPrePushChecksTheCheckout covers TC-114: untracked files, or a
// pushed main that is not HEAD, stop the push before Tier 2 runs.
func TestPrePushChecksTheCheckout(t *testing.T) {
	t.Parallel()
	dir := pushRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("n\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	if out := prePush(t, dir, ""); !strings.Contains(out,
		"commit or stash changes") {
		t.Fatalf("untracked file: %s", out)
	}
	if err := os.Remove(filepath.Join(dir, "new.txt")); err != nil {
		t.Fatal(err)
	}
	other := strings.Repeat("a", 40)
	line := "refs/heads/main " + other + " refs/heads/main " + other + "\n"
	out := prePush(t, dir, line)
	if !strings.Contains(out, "pushed main is not the checked-out") {
		t.Fatalf("main is not HEAD: %s", out)
	}
	if strings.Contains(out, "Tier 2") {
		t.Fatalf("Tier 2 must not run: %s", out)
	}
}
