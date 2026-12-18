// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// installHook copies a real hook into a scratch repository.
func installHook(t *testing.T, dir, name string) {
	t.Helper()
	body := readRepoFile(t, "scripts/hooks/"+name+".sh")
	p := filepath.Join(dir, ".git", "hooks", name)
	if err := os.WriteFile(p, body, 0o755); err != nil {
		t.Fatal(err)
	}
}

// baseRepo makes a main branch with one commit and no hooks.
func baseRepo(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "config", "core.autocrlf", "false")
	writeAt(t, dir, "a.txt", "a\n")
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-q", "-m", "root")
	return dir
}

// writePins writes a vault pin list beside the repository.
func writePins(t *testing.T, dir string, names ...string) {
	t.Helper()
	vault := filepath.Join(filepath.Dir(dir),
		"leviathan-meanders-vault", "policy")
	if err := os.MkdirAll(vault, 0o755); err != nil {
		t.Fatal(err)
	}
	pins := ""
	for _, n := range names {
		sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", ":"+n))
		pins += sha + "  " + n + "\n"
	}
	if err := os.WriteFile(filepath.Join(vault, "gate-pins.txt"),
		[]byte(pins), 0o644); err != nil {
		t.Fatal(err)
	}
}

// commitMsgRepo makes a repository whose pinned gate is gateBody.
func commitMsgRepo(t *testing.T, gateBody string) string {
	t.Helper()
	dir := baseRepo(t)
	writeAt(t, dir, "scripts/gate.sh", gateBody)
	runGit(t, dir, "add", "scripts/gate.sh")
	runGit(t, dir, "commit", "-q", "-m", "gate")
	writePins(t, dir, "scripts/gate.sh")
	installHook(t, dir, "commit-msg")
	return dir
}

// runHook starts a real hook and returns its output and exit code.
func runHook(t *testing.T, dir, name string, args []string,
	stdin string, extra ...string) (string, int) {
	t.Helper()
	hook := filepath.Join(dir, ".git", "hooks", name)
	cmd := exec.Command(gitBash(t), hook)
	cmd.Args = append(cmd.Args, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	over := map[string]string{}
	for _, kv := range extra {
		k, v, _ := strings.Cut(kv, "=")
		over[strings.ToUpper(k)] = v
	}
	empty := writeAt(t, t.TempDir(), "empty.gitconfig", "")
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if _, ok := over[up]; ok || strings.HasPrefix(up, "GIT_") ||
			strings.HasPrefix(up, "LM_HOOK_ARG") {
			continue
		}
		cmd.Env = append(cmd.Env, kv)
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1")
	for _, kv := range extra {
		cmd.Env = append(cmd.Env, kv)
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		return string(out), 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return string(out), ee.ExitCode()
	}
	t.Fatalf("hook: %v", err)
	return "", -1
}

func TestCommitMsgHookPassesAndFails(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	msg := messageFile(t, "feat: x\n")
	if out, code := runHook(t, dir, "commit-msg", []string{msg}, ""); code != 0 {
		t.Fatalf("want pass, got %d: %s", code, out)
	}
	dir = commitMsgRepo(t, "exit 5\n")
	if _, code := runHook(t, dir, "commit-msg", []string{msg}, ""); code != 5 {
		t.Fatalf("want 5, got %d", code)
	}
}

func TestCommitMsgHookRefusals(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	out, code := runHook(t, dir, "commit-msg", nil, "")
	if code != 1 || !strings.Contains(out, "message file") {
		t.Fatalf("wrong args: %d %s", code, out)
	}
	pins := filepath.Join(filepath.Dir(dir), "leviathan-meanders-vault",
		"policy", "gate-pins.txt")
	if err := os.Remove(pins); err != nil {
		t.Fatal(err)
	}
	out, code = runHook(t, dir, "commit-msg", []string{"m"}, "")
	if code != 1 || !strings.Contains(out, "gate pins are missing") {
		t.Fatalf("missing pins: %d %s", code, out)
	}
	if err := os.WriteFile(pins, []byte(strings.Repeat("a", 64)+
		"  scripts/gate.sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code = runHook(t, dir, "commit-msg", []string{"m"}, "")
	if code != 1 || !strings.Contains(out, "not pinned") {
		t.Fatalf("pin mismatch: %d %s", code, out)
	}
}

const fakeGNUTimeout = "#!/bin/bash\n" +
	"if [ \"${1:-}\" = \"--version\" ]; then\n" +
	"  echo 'timeout (GNU coreutils) 9.4'\n  exit 0\nfi\n" +
	"exit \"${LM_FAKE_TIMEOUT_CODE:-124}\"\n"

func fakeTimeoutPATH(t *testing.T, script string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "timeout"),
		[]byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin + string(os.PathListSeparator) + os.Getenv("PATH")
}

func TestCommitMsgHookTimeout(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	path := fakeTimeoutPATH(t, fakeGNUTimeout)
	for _, code := range []string{"124", "137"} {
		out, got := runHook(t, dir, "commit-msg",
			[]string{messageFile(t, "x\n")}, "",
			"PATH="+path, "LM_FAKE_TIMEOUT_CODE="+code)
		// The message check is the first timed step (60 s).
		if got != 1 || !strings.Contains(out, "longer than 60") {
			t.Fatalf("timeout %s: %d %s", code, got, out)
		}
	}
}

// prePushFreezeRepo pins a logging gate with gateBody and a Tier 2
// script that records that it ran.
func prePushFreezeRepo(t *testing.T, gateBody string) string {
	t.Helper()
	dir := baseRepo(t)
	gate := "#!/bin/bash\n" +
		"printf '%s\\n' \"$*\" >> \"$LOG\"\n" + gateBody + "\n"
	tier := "#!/bin/bash\nprintf 'tier2\\n' >> \"$T2LOG\"\n" +
		"exit 0\n"
	writeAt(t, dir, ".gitignore", ".cache/\n")
	writeAt(t, dir, "scripts/gate.sh", gate)
	writeAt(t, dir, "scripts/tier2.sh", tier)
	writeAt(t, dir, "scripts/watch-run.sh",
		string(readRepoFile(t, "scripts/watch-run.sh")))
	runGit(t, dir, "add", ".gitignore", "scripts")
	runGit(t, dir, "commit", "-q", "-m", "scripts")
	writePins(t, dir, "scripts/gate.sh", "scripts/tier2.sh",
		"scripts/watch-run.sh")
	installHook(t, dir, "pre-push")
	return dir
}

func TestPrePushFreezeOnlyForMain(t *testing.T) {
	t.Parallel()
	dir := prePushFreezeRepo(t, "exit 0")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	log := filepath.Join(t.TempDir(), "args.log")
	t2 := filepath.Join(t.TempDir(), "tier2.log")
	tag := "refs/tags/v1 " + head + " refs/tags/v1 " + zero + "\n"
	if out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		tag, "LOG="+log, "T2LOG="+t2); code != 0 {
		t.Fatalf("tag push: %d %s", code, out)
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "freeze --push") {
		t.Fatal("a tag push must not run the freeze check")
	}
	log = filepath.Join(t.TempDir(), "args.log")
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	if out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		main, "LOG="+log, "T2LOG="+t2); code != 0 {
		t.Fatalf("main push: %d %s", code, out)
	}
	data, err = os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "freeze --push --url x") {
		t.Fatalf("a main push must pass --url to freeze: %s", data)
	}
}

func TestPrePushFreezeFailureStopsTier2(t *testing.T) {
	t.Parallel()
	gate := "case \"$*\" in *\"freeze --push\"*) exit 1;; esac\n" +
		"exit 0"
	dir := prePushFreezeRepo(t, gate)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	log := filepath.Join(t.TempDir(), "args.log")
	t2 := filepath.Join(t.TempDir(), "tier2.log")
	if err := os.WriteFile(t2, []byte("sentinel\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	if out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		main, "LOG="+log, "T2LOG="+t2); code == 0 {
		t.Fatalf("a refused freeze must fail the push: %s", out)
	}
	data, err := os.ReadFile(t2)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "sentinel\n" {
		t.Fatalf("Tier 2 ran after a refused freeze: %s", data)
	}
}

func TestCommitMsgHookArgs(t *testing.T) {
	t.Parallel()
	body := "#!/bin/bash\n" +
		"printf '%s\\n' \"$*\" >> \"$LOG\"\ncat \"$3\" >> \"$LOG\"\n" +
		"exit 0\n"
	dir := commitMsgRepo(t, body)
	msg := messageFile(t, "feat: unique-123\n")
	sp := "msg with space.txt"
	writeAt(t, dir, sp, "feat: space-456\n")
	for _, c := range []struct {
		target, want string
		args, extra  []string
	}{
		{msg, "unique-123", []string{msg}, nil},
		{sp, "space-456", nil, []string{"LM_HOOK_ARG1=" + sp}},
	} {
		log := filepath.Join(t.TempDir(), "log")
		env := append([]string{"LOG=" + log}, c.extra...)
		if out, code := runHook(t, dir, "commit-msg", c.args, "",
			env...); code != 0 {
			t.Fatalf("%s: %d %s", c.target, code, out)
		}
		data, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "freeze --message "+c.target) ||
			!strings.Contains(string(data), c.want) {
			t.Fatalf("%s: bad log: %s", c.target, data)
		}
	}
}

func TestCommitMsgHookMissingTimeout(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	path := fakeTimeoutPATH(t, "#!/bin/bash\nexit 1\n")
	out, code := runHook(t, dir, "commit-msg",
		[]string{messageFile(t, "x\n")}, "", "PATH="+path)
	if code != 1 || !strings.Contains(out, "GNU timeout is missing") {
		t.Fatalf("missing timeout: %d %s", code, out)
	}
}

func TestCommitMsgHookTimeoutArgs(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	fake := "#!/bin/bash\n" +
		"if [ \"${1:-}\" = \"--version\" ]; then\n" +
		"  echo 'timeout (GNU coreutils) 9.4'\n  exit 0\nfi\n" +
		"printf '%s\\n' \"$@\" >> \"$TLOG\"\nexit 0\n"
	path := fakeTimeoutPATH(t, fake)
	tlog := filepath.Join(t.TempDir(), "timeout.log")
	out, code := runHook(t, dir, "commit-msg",
		[]string{messageFile(t, "x\n")}, "", "PATH="+path,
		"TLOG="+tlog)
	if code != 0 {
		t.Fatalf("timeout args: %d %s", code, out)
	}
	data, err := os.ReadFile(tlog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "--kill-after=5\n70\n") {
		t.Fatalf("the 70 s hard stop is missing: %s", data)
	}
}

func TestPrePushFreezeTimeoutArgs(t *testing.T) {
	t.Parallel()
	dir := prePushFreezeRepo(t, "exit 0")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	fake := "#!/bin/bash\n" +
		"if [ \"${1:-}\" = \"--version\" ]; then\n" +
		"  echo 'timeout (GNU coreutils) 9.4'\n  exit 0\nfi\n" +
		"printf '%s\\n' \"$@\" >> \"$TLOG\"\nexit 0\n"
	path := fakeTimeoutPATH(t, fake)
	scratchDir := t.TempDir()
	tlog := filepath.Join(scratchDir, "timeout.log")
	log := filepath.Join(scratchDir, "args.log")
	t2 := filepath.Join(scratchDir, "t2.log")
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	if out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		main, "PATH="+path, "TLOG="+tlog, "LOG="+log,
		"T2LOG="+t2); code != 0 {
		t.Fatalf("pre-push: %d %s", code, out)
	}
	data, err := os.ReadFile(tlog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "--kill-after=10\n70\n") {
		t.Fatalf("the pre-push 70 s hard stop is missing: %s", data)
	}
}

func TestPostCommitBudget(t *testing.T) {
	t.Parallel()
	body := readRepoFile(t, "scripts/hooks/post-commit.sh")
	if !strings.Contains(string(body),
		"timeout --kill-after=10 4100 git push") {
		t.Fatal("the auto-push budget must cover the freeze step " +
			"and both Tier 2 attempts (4010 s plus margin)")
	}
}

func TestPrePushRefusesOtherRemote(t *testing.T) {
	t.Parallel()
	dir := prePushFreezeRepo(t, "exit 0")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	log := filepath.Join(t.TempDir(), "args.log")
	t2 := filepath.Join(t.TempDir(), "tier2.log")
	out, code := runHook(t, dir, "pre-push", []string{"backup", "x"},
		main, "LOG="+log, "T2LOG="+t2)
	if code == 0 || !strings.Contains(out, "only the origin remote") {
		t.Fatalf("non-origin push: %d %s", code, out)
	}
	out, code = runHook(t, dir, "pre-push", []string{"origin"},
		main, "LOG="+log, "T2LOG="+t2)
	if code == 0 || !strings.Contains(out, "only the origin remote") {
		t.Fatalf("missing push URL: %d %s", code, out)
	}
}
