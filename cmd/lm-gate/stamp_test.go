// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// stampRepo makes a repo root with an owner-only vault key beside it.
func stampRepo(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	pol := filepath.Join(base, "leviathan-meanders-vault", "policy")
	for _, d := range []string{root, pol} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	key := filepath.Join(pol, "gate.key")
	if err := os.WriteFile(key, []byte(strings.Repeat("k", 32)),
		0o600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		u, err := user.Current()
		if err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("icacls", key, "/inheritance:r",
			"/grant:r", u.Username+":(R)").CombinedOutput()
		if err != nil {
			t.Fatalf("icacls: %v: %s", err, out)
		}
	}
	return root
}

// TC-222, REQ-00-132: "lm-gate tier2-stamp" writes a stamp and checks
// it; only the same tree and context pass, and bad input never does.
func TestTier2StampCommand(t *testing.T) {
	root := stampRepo(t)
	tree, ctx := strings.Repeat("b", 64), "linux-amd64-go1.27.5"
	stamp := func(a ...string) (string, int) {
		return captureStdout(t, func() int {
			return run(append([]string{"--root", root,
				"tier2-stamp"}, a...))
		})
	}
	edge := strings.Repeat("e", 64)
	if _, code := stamp("write", edge, "95.0", ctx); code != 0 {
		t.Fatalf("95.0 is the floor itself; write exit %d", code)
	}
	if out, code := stamp("check", edge, ctx); code != 0 ||
		strings.TrimSpace(out) != "95.0" {
		t.Fatalf("95.0 check = %q, %d", out, code)
	}
	if _, code := stamp("write", tree, "96.4", ctx); code != 0 {
		t.Fatalf("write exit %d", code)
	}
	if out, code := stamp("check", tree, ctx); code != 0 ||
		strings.TrimSpace(out) != "96.4" {
		t.Fatalf("check = %q, %d", out, code)
	}
	other := strings.Repeat("c", 64)
	for _, a := range [][]string{{"check", other, ctx},
		{"check", tree, "windows-amd64-go1.27.5"}} {
		if out, code := stamp(a...); code != 1 || out != "" {
			t.Errorf("%v = %q, %d; want exit 1 and no output", a,
				out, code)
		}
	}
	p := filepath.Join(root, ".cache", "tier2", tree+".stamp")
	forged := "tier2-stamp-v1|" + tree + "|99.9|" + ctx + "|" +
		strings.Repeat("0", 64) + "\n"
	if err := os.WriteFile(p, []byte(forged), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, code := stamp("check", tree, ctx); code != 1 || out != "" {
		t.Errorf("forged stamp = %q, %d", out, code)
	}
}

// TC-222: bad write values fail, and bad shapes are usage errors.
func TestTier2StampCommandRefusals(t *testing.T) {
	root := stampRepo(t)
	tree, ctx := strings.Repeat("b", 64), "ctx"
	for _, a := range [][]string{{"write", "x", "96.4", ctx},
		{"write", tree, "96", ctx}, {"write", tree, "50.0", ctx},
		{"write", tree, "94.9", ctx}} {
		if code := run(append([]string{"--root", root,
			"tier2-stamp"}, a...)); code == 0 || code == 64 {
			t.Errorf("%v exit %d; want a refusal", a, code)
		}
	}
	for _, a := range [][]string{{}, {"write", tree, "96.4"},
		{"check", tree}, {"check", tree, ctx, "x"},
		{"erase", tree, ctx}} {
		if code := run(append([]string{"--root", root,
			"tier2-stamp"}, a...)); code != 64 {
			t.Errorf("%v exit %d; want 64", a, code)
		}
	}
}
