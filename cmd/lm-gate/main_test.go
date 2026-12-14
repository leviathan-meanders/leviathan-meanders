// SPDX-License-Identifier: Apache-2.0
package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"leviathan-meanders/internal/gate"
)

func TestResultCode(t *testing.T) {
	cases := []struct {
		name     string
		fail     bool
		verified bool
		want     int
	}{
		{"clean and signed", false, true, 0},
		{"clean but unsigned", false, false, 2},
		{"failed checks", true, false, 1},
		{"failed checks and signed", true, true, 1},
	}
	for _, c := range cases {
		r := &gate.Report{}
		if c.fail {
			r.Fail("x", 0, "rule", "fix")
		}
		if got := resultCode(r, c.verified); got != c.want {
			t.Errorf("%s: got %d want %d",
				c.name, got, c.want)
		}
	}
}

// The scan command refuses text past the document cap instead of
// reading it all into memory.
func TestScanRefusesHugeInput(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "big")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(int64(gate.MaxScanBytes) + 1); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	if got := scan(t.TempDir()); got != 1 {
		t.Fatalf("got %d want 1", got)
	}
}

// goTestRepo builds a module with package a, package a/b, and the
// -json files the command cases use.
func goTestRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	f := map[string]string{}
	f["skip"] = write("skip.json",
		`{"Action":"skip","Package":"a","Test":"TestX"}`+"\n")
	f["clean"] = write("clean.json",
		`{"Action":"run","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a"}`+"\n"+
			`{"Action":"run","Package":"a/b","Test":"TestB"}`+"\n"+
			`{"Action":"pass","Package":"a/b","Test":"TestB"}`+"\n"+
			`{"Action":"pass","Package":"a/b"}`+"\n")
	f["one"] = write("one.json",
		`{"Action":"run","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a"}`+"\n")
	f["nofiles"] = write("nofiles.json",
		`{"Action":"skip","Package":"b"}`+"\n")
	f["empty"] = write("empty.json", "")
	f["bad"] = write("bad.json", "not json\n")
	f["missing"] = write("missing.json",
		`{"Action":"run","Package":"a","Test":"TestY"}`+"\n"+
			`{"Action":"pass","Package":"a"}`+"\n")
	write("go.mod", "module a\n\ngo 1.27\n")
	write("a_test.go", "package a\n\nimport \"testing\"\n\n"+
		"func TestX(t *testing.T) {}\n")
	write("b/b_test.go", "package b\n\nimport \"testing\"\n\n"+
		"func TestB(t *testing.T) {}\n")
	for _, g := range [][]string{{"init", "-q"},
		{"add", "go.mod", "a_test.go", "b/b_test.go"}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, g...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", g, err, out)
		}
	}
	return dir, f
}

// TC-18, REQ-00-084: lm-gate gotest refuses a skipped test from the
// official run's -json file, passes a clean run, and fails closed on
// a bad call, a missing file, and an unreadable stream.
func TestGoTestCommand(t *testing.T) {
	dir, f := goTestRepo(t)
	cases := []struct {
		args []string
		want int
	}{
		{[]string{f["skip"]}, 1},
		{[]string{f["clean"]}, 0},
		{[]string{"--tags", "integration", f["clean"]}, 0},
		{[]string{f["missing"]}, 1},
		{[]string{f["bad"]}, 1},
		{[]string{f["nofiles"]}, 1},
		{[]string{f["empty"]}, 1},
		{[]string{filepath.Join(dir, "none.json")}, 1},
		{nil, 64},
		{[]string{f["clean"], f["skip"]}, 64},
		{[]string{"--only", "", f["clean"]}, 64},
		{[]string{"--only", "./none", f["missing"]}, 64},
		{[]string{"--only", "./b/", f["clean"]}, 0},
		{[]string{"--only", ".", f["missing"]}, 1},
		{[]string{"--only", ". ./b", f["one"]}, 1},
		{[]string{"--only", ". ./b", f["clean"]}, 0},
		{[]string{"--tags", "integration", "--only", ".", f["one"]},
			0},
		{[]string{"--only", ".", f["clean"], f["skip"]}, 64},
	}
	for _, c := range cases {
		if got := goTest(dir, c.args); got != c.want {
			t.Errorf("goTest(%v) = %d, want %d", c.args, got, c.want)
		}
	}
	if got := run([]string{"--root", dir, "gotest", f["clean"]}); got != 0 {
		t.Errorf("run gotest = %d, want 0", got)
	}
}

// writeScope writes one file, making its folders.
func writeScope(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// gitScope runs one git command in dir and fails the test on error.
func gitScope(t *testing.T, dir string, args ...string) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// scopeHead is the current commit ID.
func scopeHead(t *testing.T, dir string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").
		Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

// newScopeRepo builds a module with one package, a doc, and one base
// commit, and returns the folder and the base commit ID.
func newScopeRepo(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	for rel, body := range map[string]string{
		"go.mod":    "module a\n\ngo 1.27\n",
		"a/a.go":    "package a\n",
		"docs/x.md": "x\n",
	} {
		writeScope(t, dir, rel, body)
	}
	for _, g := range [][]string{{"init", "-q"}, {"add", "-A"},
		{"-c", "commit.gpgSign=false", "-c", "user.name=t", "-c",
			"user.email=t@example.test", "commit", "-q", "-m",
			"base"}} {
		gitScope(t, dir, g...)
	}
	return dir, scopeHead(t, dir)
}

// commitScope writes one change and commits it.
func commitScope(t *testing.T, dir, rel, body, msg string) {
	t.Helper()
	writeScope(t, dir, rel, body)
	gitScope(t, dir, "add", "-A")
	gitScope(t, dir, "-c", "commit.gpgSign=false", "-c", "user.name=t",
		"-c", "user.email=t@example.test", "commit", "-q", "-m", msg)
}

// captureStdout runs f with standard output on a pipe and returns
// what it printed and its code.
func captureStdout(t *testing.T, f func() int) (string, int) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Read while f runs: a long report would fill the pipe and block
	// f forever if the read waited until f returned.
	type result struct {
		out []byte
		err error
	}
	done := make(chan result, 1)
	go func() {
		b, err := io.ReadAll(r)
		done <- result{b, err}
	}()
	old := os.Stdout
	os.Stdout = w
	code := f()
	os.Stdout = old
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	res := <-done
	out, err := res.out, res.err
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	return string(out), code
}

// checkScope runs heavy-scope and compares its output and code.
func checkScope(t *testing.T, dir, name string, args []string,
	want string, code int) {
	t.Helper()
	out, got := captureStdout(t, func() int {
		return heavyScope(dir, args)
	})
	if got != code || out != want {
		t.Errorf("%s: exit %d, want %d\n%s\nwant %s", name, got, code,
			out, want)
	}
}

// The tree command prints the receipt tree hash the reviews file needs.
// It binds the file modes too, so it differs from the Git tree hash.
func TestTreeCommand(t *testing.T) {
	dir := t.TempDir()
	writeScope(t, dir, "go.mod", "module a\n\ngo 1.27\n")
	gitScope(t, dir, "init", "-q")
	gitScope(t, dir, "add", "-A")
	idx, err := gate.LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := gate.TreeHash(idx)
	raw, err := exec.Command("git", "-C", dir, "write-tree").Output()
	if err != nil {
		t.Fatal(err)
	}
	if gitTree := strings.TrimSpace(string(raw)); want == gitTree {
		t.Fatal("the receipt tree must differ from the Git tree")
	}
	out, code := captureStdout(t, func() int { return treeHash(dir) })
	if code != 0 || strings.TrimSpace(out) != want {
		t.Fatalf("tree = %q, code %d, want %q", out, code, want)
	}
	out, code = captureStdout(t, func() int {
		return run([]string{"--root", dir, "tree"})
	})
	if code != 0 || strings.TrimSpace(out) != want {
		t.Fatalf("run tree = %q, code %d, want %q", out, code, want)
	}
}

// TC-173: lm-gate heavy-scope prints every step-output line and fails
// closed on a bad call or a head it cannot read.
func TestHeavyScopeCommand(t *testing.T) {
	dir, base := newScopeRepo(t)
	commitScope(t, dir, "docs/x.md", "x\n\nmore\n", "docs")
	doc := scopeHead(t, dir)
	checkScope(t, dir, "docs push", []string{"push", base, doc},
		"mode=scoped\nreason=the push changed no Go package\n"+
			"packages=\nmutate=\nfiles=\"docs/x.md\"\n", 0)
	commitScope(t, dir, "a/a.go", "package a\n\n// x\n", "code")
	code := scopeHead(t, dir)
	cases := []struct {
		name string
		args []string
		want string
		code int
	}{
		{"code push", []string{"push", doc, code},
			"mode=scoped\nreason=the push changed only these packages\n" +
				"packages=./a\nmutate=./a\nfiles=\"a/a.go\"\n", 0},
		{"two files", []string{"push", base, code},
			"mode=scoped\nreason=the push changed only these packages\n" +
				"packages=./a\nmutate=./a\n" +
				"files=\"a/a.go\", \"docs/x.md\"\n", 0},
		{"schedule", []string{"schedule", "none", code},
			"mode=full\nreason=a schedule run tests everything\n" +
				"packages=./a\nmutate=./a\nfiles=\n", 0},
		{"bad head", []string{"push", base, "nothere"}, "", 1},
		{"bad call", []string{"push", base}, "", 64},
	}
	for _, c := range cases {
		checkScope(t, dir, c.name, c.args, c.want, c.code)
	}
	out, got := captureStdout(t, func() int {
		return run([]string{"--root", dir, "heavy-scope", "schedule",
			"none", "HEAD"})
	})
	if got != 0 || !strings.HasPrefix(out, "mode=full\n") {
		t.Errorf("run heavy-scope = %d\n%s", got, out)
	}
}

func TestFreezeUsage(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"freeze"},
		{"freeze", "--message"},
		{"freeze", "--push", "--url"},
		{"freeze", "--push", "--url", ""},
		{"freeze", "--push", "--url", " "},
		{"freeze", "--message", "m", "--url", "x"},
		{"freeze", "--message", "m", "--url", ""},
		{"freeze", "--push", "--message", "x"},
		{"freeze", "--push", "--message", ""},
		{"freeze", "--message", ""},
		{"freeze", "--wat"},
	}
	for _, args := range cases {
		full := append([]string{"--root", dir}, args...)
		if got := run(full); got != 64 {
			t.Errorf("%v: got %d want 64", args, got)
		}
	}
}

func TestFreezeRefusal(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("git", "-C", dir, "init", "-q")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	cmd = exec.Command("git", "-C", dir, "symbolic-ref", "HEAD",
		"refs/heads/main")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git symbolic-ref: %v: %s", err, out)
	}
	msg := filepath.Join(t.TempDir(), "m")
	if err := os.WriteFile(msg, []byte("feat: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := run([]string{"--root", dir, "freeze", "--message", msg}); got != 1 {
		t.Fatalf("got %d want 1", got)
	}
	if got := run([]string{"--root", dir, "freeze", "--push"}); got != 1 {
		t.Fatalf("push mode: got %d want 1", got)
	}
}
