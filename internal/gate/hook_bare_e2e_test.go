// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func isolatedBareEnv(t *testing.T) []string {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return append(safeEnv(),
		"GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func runBareGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	full := args
	if dir != "" {
		full = append([]string{"-C", dir}, args...)
	}
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = isolatedBareEnv(t)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func setupBareSHA256Clone(t *testing.T) (string, string, string) {
	t.Helper()
	return setupBareSHA256Stub(t, "#!/bin/bash\nexit 9\n")
}

func setupBareSHA256Stub(t *testing.T, stub string) (string, string, string) {
	t.Helper()
	sandboxDir := t.TempDir()
	bare := filepath.Join(sandboxDir, "remote.git")
	work := filepath.Join(sandboxDir, "work")
	runBareGit(t, "", "init", "--bare", "-q",
		"--object-format=sha256", bare)
	runBareGit(t, "", "clone", "-q", bare, work)
	runBareGit(t, work, "config", "user.email", "t@example.invalid")
	runBareGit(t, work, "config", "user.name", "t")
	runBareGit(t, work, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(work, ".gitignore"),
		[]byte(".cache/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	scripts := filepath.Join(work, "scripts")
	if err := os.MkdirAll(scripts, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"gate.sh", "tier2.sh"} {
		p := filepath.Join(scripts, s)
		if err := os.WriteFile(p, []byte(stub), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(scripts, "watch-run.sh"),
		readRepoFile(t, "scripts/watch-run.sh"), 0o644); err != nil {
		t.Fatal(err)
	}
	runBareGit(t, work, "add", "-A")
	runBareGit(t, work, "commit", "-q", "-m", "init")
	runBareGit(t, work, "push", "-q", "origin", "HEAD:refs/heads/main")
	writeGatePins(t, sandboxDir, work)
	return sandboxDir, bare, work
}

func writeGatePins(t *testing.T, sandboxDir, work string) {
	t.Helper()
	var pins strings.Builder
	for _, rel := range []string{"scripts/gate.sh", "scripts/tier2.sh",
		"scripts/watch-run.sh"} {
		sha := strings.TrimSpace(runBareGit(t, work, "rev-parse", ":"+rel))
		pins.WriteString(sha + " " + rel + "\n")
	}
	pol := filepath.Join(sandboxDir, "leviathan-meanders-vault", "policy")
	if err := os.MkdirAll(pol, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pol, "gate-pins.txt"),
		[]byte(pins.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runPrePushHook(t *testing.T, work, remote, url,
	stdin string) (string, int) {
	t.Helper()
	return runPrePushHookArgs(t, work, []string{remote, url}, stdin)
}

func runPrePushHookArgs(t *testing.T, work string, args []string,
	stdin string, extra ...string) (string, int) {
	t.Helper()
	hook := repoScript(t, "hooks/pre-push.sh")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, gitBash(t),
		append([]string{hook}, args...)...)
	cmd.Dir = work
	cmd.Env = append(isolatedBareEnv(t), extra...)
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = waitDelay
	out, err := cmd.CombinedOutput()
	code := 0
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("pre-push: %v", err)
	}
	return string(out), code
}

// TestHookBareSHA256Clone verifies bare SHA-256 init and clone report
// sha256 object format under isolated git configuration.
func TestHookBareSHA256Clone(t *testing.T) {
	t.Parallel()
	_, bare, work := setupBareSHA256Clone(t)
	for _, dir := range []string{bare, work} {
		got := strings.TrimSpace(runBareGit(t, dir, "rev-parse",
			"--show-object-format"))
		if got != "sha256" {
			t.Fatalf("%s object format = %q, want sha256", dir, got)
		}
	}
}

// TestHookBareSafeEnvStripsGitVars verifies safeEnv strips GIT_DIR,
// GIT_INDEX_FILE, GIT_WORK_TREE, and GIT_CONFIG_* variables.
func TestHookBareSafeEnvStripsGitVars(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_DIR", "/bad/git-dir")
	t.Setenv("GIT_INDEX_FILE", "/bad/index")
	t.Setenv("GIT_WORK_TREE", "/bad/work-tree")
	hasNoReplace := false
	for _, kv := range safeEnv() {
		name, _, _ := strings.Cut(kv, "=")
		upper := strings.ToUpper(name)
		switch upper {
		case "GIT_DIR", "GIT_INDEX_FILE", "GIT_WORK_TREE",
			"GIT_CONFIG_GLOBAL", "GIT_CONFIG_NOSYSTEM":
			t.Errorf("safeEnv kept %q", kv)
		}
		if kv == "GIT_NO_REPLACE_OBJECTS=1" {
			hasNoReplace = true
		}
	}
	if !hasNoReplace {
		t.Error("safeEnv did not set GIT_NO_REPLACE_OBJECTS=1")
	}
}

// TestHookBarePrePushRefusals verifies the real pre-push hook refuses
// non-origin remotes and dirty or untracked checkouts.
func TestHookBarePrePushRefusals(t *testing.T) {
	t.Parallel()
	_, bare, work := setupBareSHA256Clone(t)
	out, code := runPrePushHook(t, work, "upstream", bare, "")
	if code == 0 || !strings.Contains(out,
		"only the origin remote may be pushed") {
		t.Fatalf("non-origin remote: exit %d\n%s", code, out)
	}
	gatePath := filepath.Join(work, "scripts", "gate.sh")
	if err := os.WriteFile(gatePath, []byte("#!/bin/bash\nexit 1\n"),
		0o644); err != nil {
		t.Fatal(err)
	}
	out, code = runPrePushHook(t, work, "origin", bare, "")
	if code == 0 || !strings.Contains(out,
		"commit or stash changes before pushing") {
		t.Fatalf("dirty checkout: exit %d\n%s", code, out)
	}
	runBareGit(t, work, "checkout", "--", "scripts/gate.sh")
	untracked := filepath.Join(work, "untracked.txt")
	if err := os.WriteFile(untracked, []byte("u\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = runPrePushHook(t, work, "origin", bare, "")
	if code == 0 || !strings.Contains(out,
		"commit or stash changes before pushing") {
		t.Fatalf("untracked checkout: exit %d\n%s", code, out)
	}
}

// TestHookBarePrePushCleanPass verifies the real pre-push hook exits 0
// for a clean committed SHA-256 checkout pushing main with pinned stubs.
func TestHookBarePrePushCleanPass(t *testing.T) {
	t.Parallel()
	_, bare, work := setupBareSHA256Stub(t,
		"#!/bin/bash\nexit 0\n")
	headSHA := strings.TrimSpace(runBareGit(t, work, "rev-parse", "HEAD"))
	stdin := "refs/heads/main " + headSHA + " refs/heads/main " +
		headSHA + "\n"
	out, code := runPrePushHook(t, work, "origin", bare, stdin)
	if code != 0 {
		t.Fatalf("clean pre-push pass: exit %d\n%s", code, out)
	}
	out, code = runPrePushHookArgs(t, work, nil, stdin,
		"LM_HOOK_ARG1=origin", "LM_HOOK_ARG2="+bare)
	if code != 0 {
		t.Fatalf("env-arg pre-push pass: exit %d\n%s", code, out)
	}
}
