// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TC-207: lm-gate check refuses every bad no-compile flag set with
// exit 64 before it reads anything. Example: --ci with --no-compile.
func TestCheckNoCompileUsage(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "c.git")
	cases := [][]string{
		{"--ci", "--no-compile"},
		{"--no-compile", "--ci"},
		{"--no-compile", "--no-compile"},
		{"--no-compile", "--bogus"},
		{"--no-compile", "--base", "A"},
		{"--no-compile", "--base", "A", "--head", "B"},
		{"--no-compile", "--git-dir", outside},
		{"--no-compile", "--git-dir", outside, "--head", "B"},
		{"--no-compile", "--report"},
		{"--no-compile", "--report", ""},
		{"--no-compile", "--base", "A", "--base", "A", "--head", "B",
			"--git-dir", outside},
		{"--git-dir", outside, "--base", "A", "--head", "B"},
		{"--base", "A", "--head", "B"},
		{"--report", filepath.Join(root, "r.txt")},
		{"--ci", "--report", filepath.Join(root, "r.txt")},
		{"--no-compile", "--git-dir", outside, "--base", "A",
			"--head", "B"},
	}
	for _, args := range cases {
		if got := check(root, args); got != 64 {
			t.Errorf("check %q: got %d want 64", args, got)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "r.txt")); err == nil {
		t.Error("a refused call wrote a report file")
	}
}

// TC-209: the no-compile path on the staged index writes the report
// file with its header and never checks a receipt. The temp repo has
// no vault, so the deny-list check fails and the code is 1, never 2.
func TestCheckNoCompileReport(t *testing.T) {
	dir, _ := newScopeRepo(t)
	rep := filepath.Join(t.TempDir(), "report.txt")
	out, code := captureStdout(t, func() int {
		return check(dir, []string{"--no-compile", "--report", rep})
	})
	if code != 0 && code != 1 {
		t.Fatalf("exit %d, want 0 or 1\n%s", code, out)
	}
	if strings.Contains(out, "Review receipt") {
		t.Errorf("no-compile checked a receipt:\n%s", out)
	}
	data, err := os.ReadFile(rep)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	head := "Mode: no-compile\nBase: (staged index)\n" +
		"Head: (staged index)\n"
	if !strings.HasPrefix(text, head) {
		t.Errorf("report header wrong:\n%s", text)
	}
	if !strings.Contains(text, out) {
		t.Errorf("report misses the printed text:\n%s\nwant %s",
			text, out)
	}
	verdict := "PRE-REVIEW CHECKS FAILED"
	if code == 0 {
		verdict = "This is NOT a commit pass"
	}
	if !strings.Contains(out, verdict) {
		t.Errorf("verdict %q missing:\n%s", verdict, out)
	}
	for _, s := range reportSkipLines {
		if !strings.Contains(text, s) {
			t.Errorf("report misses %q:\n%s", s, text)
		}
	}
	if got := run([]string{"--root", dir, "verify-head"}); got != 2 {
		t.Errorf("verify-head after no-compile: got %d want 2", got)
	}
	vault := filepath.Join(dir, "..", "leviathan-meanders-vault")
	if _, err := os.Stat(vault); err == nil {
		t.Errorf("no-compile wrote into the vault %s", vault)
	}
}

// reportSkipLines are the SKIPPED and DEFERRED lines the gate prints
// in no-compile mode (internal/gate/nocompile.go). The report file
// must hold each one, so a reader sees what was not checked.
var reportSkipLines = []string{
	"SKIPPED (no-compile): CheckGateFiles reads the trusted checkout",
	"SKIPPED (no-compile): CheckLefthookDisk reads the trusted checkout",
	"SKIPPED (no-compile): checkStrayWorktreeOutputs reads the " +
		"trusted checkout",
	"SKIPPED (no-compile): CheckCache never prunes or creates the " +
		"cache in this mode",
	"SKIPPED (no-compile): the receipt check needs the signed " +
		"52-skill receipt",
	"SKIPPED (no-compile): the freeze check already ran before the " +
		"fetch (S0)",
	"DEFERRED: Rust fmt/clippy/deny/audit, MISRA clang-tidy, " +
		"lake build run after adopt (Tier 1/CI)",
}

// childEnv carries the no-compile call into a fresh test process.
const childEnv = "LM_GATE_NOCOMPILE_CHILD"

// TC-209: with --git-dir the candidate is read from a bare scratch
// repo under .cache/untrusted, and no receipt is checked: the code is
// 0 or 1, never 2, and the report names the given revs. A head that
// is not in the bare repo fails with a code other than 0 and 64, and
// writes no report. Each call runs in a fresh process, because the
// object Git folder is process state that must not leak into the
// other tests here.
func TestCheckNoCompileGitDir(t *testing.T) {
	if call := os.Getenv(childEnv); call != "" {
		runNoCompileChild(t, strings.Split(call, "\n"))
		return
	}
	dir, base := newScopeRepo(t)
	commitScope(t, dir, "docs/y.md", "y\n", "head")
	head := scopeHead(t, dir)
	bare := filepath.Join(dir, ".cache", "untrusted", "c.git")
	if err := os.MkdirAll(filepath.Dir(bare), 0o700); err != nil {
		t.Fatal(err)
	}
	gitScope(t, dir, "init", "-q", "--bare", "--template=", bare)
	gitScope(t, bare, "fetch", "-q", dir, "HEAD:refs/heads/main")
	rep := filepath.Join(t.TempDir(), "report.txt")
	runChild(t, "TestCheckNoCompileGitDir", childEnv,
		[]string{dir, bare, base, head, rep})
	data, err := os.ReadFile(rep)
	if err != nil {
		t.Fatal(err)
	}
	want := "Mode: no-compile\nBase: " + base + "\nHead: " + head + "\n"
	if !strings.HasPrefix(string(data), want) {
		t.Errorf("report header wrong:\n%s", data)
	}
	badRep := filepath.Join(t.TempDir(), "bad.txt")
	runChild(t, "TestCheckNoCompileGitDir", childEnv,
		[]string{dir, bare, base, strings.Repeat("0", len(head)),
			badRep, childBadHead})
	if _, err := os.Stat(badRep); err == nil {
		t.Error("a bad --head wrote a report")
	}
}

// childBadHead marks a child call whose --head is not in the repo.
const childBadHead = "bad-head"

// runChild runs the named test in a fresh process with call in the
// env variable key, plus any extra environment, and fails on error.
func runChild(t *testing.T, name, key string, call []string,
	extra ...string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+name+"$",
		"-test.count=1")
	cmd.Env = append(os.Environ(), key+"="+strings.Join(call, "\n"))
	cmd.Env = append(cmd.Env, extra...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child run %q failed: %v\n%s", call, err, out)
	}
}

// runNoCompileChild runs one no-compile call in the child process.
// Two fields are the repo and the report: the staged-index mode. Five
// fields are the repo, the bare repo, base, head, and the report: the
// --git-dir mode. A sixth field childBadHead wants a failure.
func runNoCompileChild(t *testing.T, call []string) {
	args := []string{"--no-compile"}
	switch {
	case len(call) == 2:
		args = append(args, "--report", call[1])
	case len(call) == 5 || len(call) == 6 && call[5] == childBadHead:
		args = append(args, "--git-dir", call[1], "--base", call[2],
			"--head", call[3], "--report", call[4])
	default:
		t.Fatalf("bad child call %q", call)
	}
	out, code := captureStdout(t, func() int {
		return check(call[0], args)
	})
	if len(call) == 6 {
		if code == 0 || code == 64 {
			t.Fatalf("bad --head: exit %d, want a failure\n%s",
				code, out)
		}
		return
	}
	if code != 0 && code != 1 {
		t.Fatalf("exit %d, want 0 or 1\n%s", code, out)
	}
	if strings.Contains(out, "Review receipt") {
		t.Errorf("no-compile checked a receipt:\n%s", out)
	}
}
