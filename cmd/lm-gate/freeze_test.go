// SPDX-License-Identifier: Apache-2.0
package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type freezeCall struct {
	root    string
	msg     string
	pushURL string
	push    bool
}

func stubFreeze(t *testing.T,
	fn func(root, msg, pushURL string, push bool) error) {
	t.Helper()
	prev := checkFreeze
	checkFreeze = fn
	t.Cleanup(func() { checkFreeze = prev })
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

// freezeCLIRepo makes a clean main repository in a temp directory.
func freezeCLIRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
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
	return dir
}

func sameDir(t *testing.T, got, want string) {
	t.Helper()
	gi, err := os.Stat(got)
	if err != nil {
		t.Fatalf("stat got %q: %v", got, err)
	}
	wi, err := os.Stat(want)
	if err != nil {
		t.Fatalf("stat want %q: %v", want, err)
	}
	if !os.SameFile(gi, wi) {
		t.Fatalf("root mismatch: got %q want %q", got, want)
	}
}

func TestFreezeCLISuccess(t *testing.T) {
	dir := freezeCLIRepo(t)
	msg := filepath.Join(t.TempDir(), "m")
	if err := os.WriteFile(msg, []byte("feat: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var gotCall freezeCall
	var retErr error
	stubFreeze(t, func(root, m, url string, push bool) error {
		gotCall = freezeCall{root, m, url, push}
		return retErr
	})
	if got := run([]string{"--root", dir, "freeze",
		"--message", msg}); got != 0 {
		t.Fatalf("commit mode: got %d want 0", got)
	}
	want := freezeCall{root: dir, msg: msg}
	if gotCall != want {
		t.Fatalf("commit args: got %+v want %+v", gotCall, want)
	}
	if got := run([]string{"--root", dir, "freeze", "--push"}); got != 0 {
		t.Fatalf("push mode: got %d want 0", got)
	}
	want = freezeCall{root: dir, push: true}
	if gotCall != want {
		t.Fatalf("push args: got %+v want %+v", gotCall, want)
	}
	const url = "https://github.com/o/r.git"
	if got := run([]string{"--root", dir, "freeze", "--push",
		"--url", url}); got != 0 {
		t.Fatalf("push mode matching url: got %d want 0", got)
	}
	want = freezeCall{root: dir, pushURL: url, push: true}
	if gotCall != want {
		t.Fatalf("push url args: got %+v want %+v", gotCall, want)
	}
	retErr = errors.New("push URL does not match origin")
	const bad = "https://example.test/other.git"
	errOut, got := captureStderr(t, func() int {
		return run([]string{"--root", dir, "freeze", "--push",
			"--url", bad})
	})
	if got != 1 {
		t.Fatalf("push mode refusal: got %d want 1", got)
	}
	want = freezeCall{root: dir, pushURL: bad, push: true}
	if gotCall != want {
		t.Fatalf("refusal args: got %+v want %+v", gotCall, want)
	}
	if !strings.Contains(errOut, "GATE FAIL: "+retErr.Error()) ||
		!strings.Contains(errOut, "  fix:") {
		t.Fatalf("refusal stderr: %q", errOut)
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

func assertNoRootPlantedRefused(t *testing.T) {
	t.Helper()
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

func TestFreezeCLINoRootFlag(t *testing.T) {
	dir := freezeCLIRepo(t)
	var gotCall freezeCall
	var called bool
	stubFreeze(t, func(root, m, url string, push bool) error {
		called = true
		gotCall = freezeCall{root, m, url, push}
		return nil
	})
	t.Chdir(dir)
	if got := run([]string{"freeze", "--push"}); got != 0 {
		t.Fatalf("no-root clean push: got %d want 0", got)
	}
	sameDir(t, gotCall.root, dir)
	if !called || gotCall.msg != "" || gotCall.pushURL != "" ||
		!gotCall.push {
		t.Fatalf("no-root args: called=%v %+v", called, gotCall)
	}
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	called = false
	t.Chdir(sub)
	if got := run([]string{"freeze", "--push"}); got != 0 {
		t.Fatalf("no-root subdir clean push: got %d want 0", got)
	}
	sameDir(t, gotCall.root, dir)
	if !called || gotCall.msg != "" || gotCall.pushURL != "" ||
		!gotCall.push {
		t.Fatalf("subdir args: called=%v %+v", called, gotCall)
	}
	noGit := t.TempDir()
	called = false
	t.Chdir(noGit)
	errOut, got := captureStderr(t, func() int {
		return run([]string{"freeze", "--push"})
	})
	if got != 1 || called ||
		!strings.Contains(errOut, "not inside a Git repository") {
		t.Fatalf("no-root non-git: code=%d called=%v stderr=%q",
			got, called, errOut)
	}
	assertNoRootPlantedRefused(t)
}
