// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestMain lets a copy of the test binary stand in for git so freeze
// CLI tests fetch a local bare repository offline without insteadOf.
func TestMain(m *testing.M) {
	base := strings.ToLower(filepath.Base(os.Args[0]))
	if base == "git" || base == "git.exe" {
		os.Exit(fakeGit(os.Args[1:]))
	}
	os.Exit(m.Run())
}

func fakeGit(args []string) int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	cfg, err := os.ReadFile(filepath.Join(filepath.Dir(exe),
		"fakegit.txt"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	lines := strings.Split(strings.TrimSpace(string(cfg)), "\n")
	if len(lines) < 2 {
		fmt.Fprintln(os.Stderr, "bad fakegit config")
		return 1
	}
	realGit, remote := lines[0], lines[1]
	out := append([]string(nil), args...)
	isFetch := false
	for _, a := range out {
		if a == "fetch" {
			isFetch = true
			break
		}
	}
	if isFetch {
		for i, a := range out {
			if a == "https://github.com/o/r.git" {
				out[i] = remote
			}
		}
	}
	cmd := exec.Command(realGit, out...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	fmt.Fprintln(os.Stderr, err)
	return 1
}

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return string(out)
}

// fakeToolsBin writes a fake gh and a native git wrapper outside dir.
func fakeToolsBin(t *testing.T, sha, remote string) string {
	t.Helper()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	runs := fmt.Sprintf(`[{"databaseId":1,"headSha":%q,`+
		`"status":"completed","conclusion":"success"}]`, sha)
	ghName, ghBody, gitName := "gh", "", "git"
	if runtime.GOOS == "windows" {
		ghName = "gh.bat"
		ghBody = "@echo off\r\n" +
			"if \"%1\"==\"run\" goto runs\r\n" +
			"echo []\r\nexit /b 0\r\n:runs\r\n" +
			"echo " + runs + "\r\nexit /b 0\r\n"
		gitName = "git.exe"
	} else {
		ghBody = "#!/usr/bin/env bash\n" +
			"if [ \"$1\" = run ]; then\n" +
			"  printf '%s\\n' '" + runs + "'\n" +
			"else\n  echo '[]'\nfi\n"
	}
	if err := os.WriteFile(filepath.Join(bin, ghName), []byte(ghBody),
		0o755); err != nil {
		t.Fatal(err)
	}
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, gitName), self,
		0o755); err != nil {
		t.Fatal(err)
	}
	cfg := realGit + "\n" + remote + "\n"
	if err := os.WriteFile(filepath.Join(bin, "fakegit.txt"),
		[]byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
	return bin
}

// freezeCLIRepo makes a clean main with a plain GitHub origin URL and
// a matching local bare remote for offline fetch tests.
func freezeCLIRepo(t *testing.T) (string, string, string) {
	t.Helper()
	base := t.TempDir()
	remote := filepath.Join(base, "origin.git")
	dir := filepath.Join(base, "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	gitRun(t, base, "init", "--bare", "-q", remote)
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	gitRun(t, dir, "config", "user.email", "t@example.invalid")
	gitRun(t, dir, "config", "user.name", "t")
	gitRun(t, dir, "config", "core.autocrlf", "false")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"),
		[]byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", "a.txt")
	gitRun(t, dir, "commit", "-q", "-m", "root")
	gitRun(t, dir, "push", "-q", remote, "main")
	gitRun(t, dir, "remote", "add", "origin",
		"https://github.com/o/r.git")
	sha := strings.TrimSpace(gitRun(t, dir, "rev-parse", "HEAD"))
	return dir, sha, remote
}

func TestFreezeCLISuccess(t *testing.T) {
	dir, sha, remote := freezeCLIRepo(t)
	bin := fakeToolsBin(t, sha, remote)
	old := os.Getenv("PATH")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+old)
	t.Setenv("SSL_CERT_FILE", "")
	msg := filepath.Join(t.TempDir(), "m")
	if err := os.WriteFile(msg, []byte("feat: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"--root", dir, "freeze",
		"--message", msg}); got != 0 {
		t.Fatalf("commit mode: got %d want 0", got)
	}
	if got := run([]string{"--root", dir, "freeze", "--push"}); got != 0 {
		t.Fatalf("push mode: got %d want 0", got)
	}
	if got := run([]string{"--root", dir, "freeze", "--push",
		"--url", "https://github.com/o/r.git"}); got != 0 {
		t.Fatalf("push mode matching url: got %d want 0", got)
	}
	if got := run([]string{"--root", dir, "freeze", "--push",
		"--url", "https://example.test/other.git"}); got != 1 {
		t.Fatalf("push mode wrong url: got %d want 1", got)
	}
}

func captureStderr(t *testing.T, f func() int) (string, int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	code := f()
	os.Stderr = old
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

// writePlantedGit writes a fake git that creates marker if executed.
func writePlantedGit(t *testing.T, bin, marker string) {
	t.Helper()
	name, body := "git", "#!/usr/bin/env bash\necho ran > \""+
		marker+"\"\nexit 0\n"
	if runtime.GOOS == "windows" {
		name = "git.bat"
		body = "@echo ran > \"" + marker + "\"\r\n@exit /b 0\r\n"
	}
	if err := os.WriteFile(filepath.Join(bin, name), []byte(body),
		0o755); err != nil {
		t.Fatal(err)
	}
}

func assertPlantedRefused(t *testing.T, args []string, marker string) {
	t.Helper()
	errOut, code := captureStderr(t, func() int { return run(args) })
	if code != 1 || !strings.Contains(errOut, "inside the worktree or vault") {
		t.Fatalf("args=%v: got code=%d stderr=%q", args, code, errOut)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("planted git was executed (marker exists): %v", err)
	}
}

func TestFreezeCLICheckToolPathsRefusal(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	sub := filepath.Join(dir, "sub", "deep")
	for _, d := range []string{bin, sub, filepath.Join(dir, ".git")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(t.TempDir(), "ran.txt")
	writePlantedGit(t, bin, marker)
	t.Setenv("PATH", bin)
	assertPlantedRefused(t, []string{"--root", dir, "freeze", "--push"},
		marker)
	assertPlantedRefused(t, []string{"--root", sub, "freeze", "--push"},
		marker)
}

func TestFreezeCLINoRootFlag(t *testing.T) {
	dir, sha, remote := freezeCLIRepo(t)
	bin := fakeToolsBin(t, sha, remote)
	old := os.Getenv("PATH")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+old)
	t.Setenv("SSL_CERT_FILE", "")
	t.Chdir(dir)
	if got := run([]string{"freeze", "--push"}); got != 0 {
		t.Fatalf("no-root clean push: got %d want 0", got)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	if got := run([]string{"freeze", "--push"}); got != 0 {
		t.Fatalf("no-root subdir clean push: got %d want 0", got)
	}
	noGit := t.TempDir()
	t.Chdir(noGit)
	if got := run([]string{"freeze", "--push"}); got != 1 {
		t.Fatalf("no-root non-git dir: got %d want 1", got)
	}
	planted := t.TempDir()
	pbin := filepath.Join(planted, "bin")
	deep := filepath.Join(planted, "sub", "deep")
	for _, d := range []string{pbin, deep, filepath.Join(planted, ".git")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	marker := filepath.Join(t.TempDir(), "ran.txt")
	writePlantedGit(t, pbin, marker)
	t.Chdir(planted)
	t.Setenv("PATH", pbin)
	assertPlantedRefused(t, []string{"freeze", "--push"}, marker)
	t.Chdir(deep)
	assertPlantedRefused(t, []string{"freeze", "--push"}, marker)
}
