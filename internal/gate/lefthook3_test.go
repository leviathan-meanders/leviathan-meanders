// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Attack-round tests for the Lefthook move (ADR-0005): the hook files
// fail closed, Lefthook may not rewrite them, the pinned binary
// survives the cache prune, and the main switch is banned at any value.

// TC-197, E-120: lefthook.yml must hold "no_auto_install: true", or
// Lefthook rewrites the fail-closed hook files with its own.
func TestLefthookNoAutoInstall(t *testing.T) {
	swap := func(repl string) string {
		return strings.Replace(goodLefthook, "no_auto_install: true\n",
			repl, 1)
	}
	for name, src := range map[string]string{
		"missing":  swap(""),
		"false":    swap("no_auto_install: false\n"),
		"no value": swap("no_auto_install:\n"),
		"nested": strings.Replace(goodLefthook, "      use_stdin: true\n",
			"      use_stdin: true\n      no_auto_install: true\n", 1),
	} {
		if line, msg, _ := lefthookFinding(src); msg != lefthookShapeMsg ||
			line < 1 {
			t.Errorf("%s: want the shape finding, got %d %q",
				name, line, msg)
		}
	}
	if !strings.HasSuffix(goodLefthook, "\nno_auto_install: true\n") {
		t.Fatal("the fixture must end with no_auto_install: true")
	}
}

// stubRepo makes a repository with the real stubs.sh and a stand-in
// binary that prints its arguments and hook env vars.
func stubRepo(t *testing.T) (string, string, string) {
	t.Helper()
	src := readText(t, filepath.Join("..", "..", "scripts", "hooks",
		"stubs.sh"))
	dir := filepath.Join(t.TempDir(), "repo")
	writeAt(t, dir, "scripts/hooks/stubs.sh", src)
	rel := ".cache/tools/lefthook-2.3.2/fake"
	body := "#!/bin/sh\nprintf 'FAKE %s|argc=%s|a1=%s|a2=%s|\\n' " +
		"\"$*\" \"${LM_HOOK_ARGC:-}\" \"${LM_HOOK_ARG1:-}\" " +
		"\"${LM_HOOK_ARG2:-}\"\n"
	p := writeAt(t, dir, rel, body)
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(body))
	runGit(t, dir, "init", "-q")
	return dir, rel, hex.EncodeToString(sum[:])
}

// cleanEnv is the test environment without Git's hook or Lefthook
// switch variables, comparing variable names case-insensitively.
func cleanEnv(extra ...string) []string {
	lh := "LEFT" + "HOOK"
	env := []string{}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if !strings.HasPrefix(up, "GIT_") && !strings.HasPrefix(up, lh) {
			env = append(env, kv)
		}
	}
	return append(env, extra...)
}

// runHookArgs runs one written hook file with args and returns its
// output and whether it passed.
func runHookArgs(t *testing.T, dir, hook string, args []string,
	env ...string) (string, bool) {
	t.Helper()
	p := filepath.Join(dir, ".git", "hooks", hook)
	cmd := exec.Command(gitBash(t), append([]string{p}, args...)...)
	cmd.Dir = dir
	cmd.Env = cleanEnv(env...)
	out, err := cmd.CombinedOutput()
	return string(out), err == nil
}

// runHookFile runs one written hook file with default args.
func runHookFile(t *testing.T, dir, hook string, env ...string) (
	string, bool) {
	t.Helper()
	return runHookArgs(t, dir, hook, []string{"origin", "x"}, env...)
}

// TC-196, E-118: the hook files run only the pinned binary, check its
// SHA-256 every time, ignore overrides, export args, and fail closed.
func TestLefthookStubsFailClosed(t *testing.T) {
	dir, rel, sum := stubRepo(t)
	cmd := exec.Command(gitBash(t), "scripts/hooks/stubs.sh", rel, sum)
	cmd.Dir = dir
	cmd.Env = cleanEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("stubs.sh: %v: %s", err, out)
	}
	other := t.TempDir()
	lh := writeAt(t, other, "lefthook", "#!/bin/sh\necho PATH-COPY\n")
	if err := os.Chmod(lh, 0o755); err != nil {
		t.Fatal(err)
	}
	path := other + string(os.PathListSeparator) + os.Getenv("PATH")
	for _, h := range []string{"pre-commit", "commit-msg",
		"post-commit", "pre-push"} {
		out, ok := runHookFile(t, dir, h, "PATH="+path)
		if !ok || !strings.Contains(out, "FAKE run "+h) {
			t.Errorf("%s must run the pinned binary: %s", h, out)
		}
	}
	out, ok := runHookArgs(t, dir, "commit-msg",
		[]string{"msg with space.txt", "second arg"}, "PATH="+path)
	wantEnv := "|argc=2|a1=msg with space.txt|a2=second arg|"
	if !ok || !strings.Contains(out, wantEnv) {
		t.Errorf("commit-msg args env mismatch: got %q", out)
	}
	for _, kv := range []string{lhName + "=0",
		strings.ToLower(lhName) + "=0", lhName + "=",
		lhName + "_EXCLUDE=gate", lhName + "_BIN=/bin/true",
		lhName + "_CONFIG=x.yml"} {
		if out, ok := runHookFile(t, dir, "pre-push", kv); ok ||
			!strings.Contains(out, "a Lefthook switch is set") {
			t.Errorf("%s must fail closed: %s", kv, out)
		}
	}
	if out, ok := runHookFile(t, dir, "pre-push",
		lhName+"_VERBOSE=0"); !ok {
		t.Errorf("another Lefthook variable must pass: %s", out)
	}
	bin := filepath.Join(dir, filepath.FromSlash(rel))
	writeFile(t, bin, "#!/bin/sh\nexit 0\n")
	if out, ok := runHookFile(t, dir, "pre-commit"); ok ||
		!strings.Contains(out, "differs from its pin") {
		t.Errorf("a changed binary must fail closed: %s", out)
	}
	if err := os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	if out, ok := runHookFile(t, dir, "pre-push"); ok ||
		!strings.Contains(out, "HOOK FAIL") {
		t.Errorf("a missing binary must fail closed: %s", out)
	}
}

// TC-196: stubs.sh refuses a path outside .cache/tools/ and a bad pin,
// and writes no hook file then.
func TestLefthookStubsRefuse(t *testing.T) {
	dir, rel, sum := stubRepo(t)
	for _, args := range [][]string{
		{"x/lefthook", sum}, {".cache/tools/../x", sum},
		{".cache/tools/a\"b", sum}, {rel, "abc"}, {rel},
	} {
		cmd := exec.Command(gitBash(t),
			append([]string{"scripts/hooks/stubs.sh"}, args...)...)
		cmd.Dir = dir
		cmd.Env = cleanEnv()
		if out, err := cmd.CombinedOutput(); err == nil ||
			!strings.Contains(string(out), "HOOKS FAIL") {
			t.Errorf("%q must be refused: %s", args, out)
		}
	}
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if _, err := os.Stat(hook); err == nil {
		t.Fatal("no hook file may be written after a refusal")
	}
}

// TC-195, E-118: install.sh makes the pinned binary read-only, which
// the 7-day prune keeps (ADR-0003), and writes the fail-closed hook
// files after the Lefthook install.
func TestLefthookInstallKeepsBinary(t *testing.T) {
	inst := readText(t, filepath.Join("..", "..", "scripts", "hooks",
		"install.sh"))
	ro := strings.Index(inst, "chmod 0555 \"$BIN\"")
	lh := strings.Index(inst, "\"$BIN\" install --reset-hooks-path")
	st := strings.Index(inst,
		"\"$BASH\" scripts/hooks/stubs.sh \"$REL\" \"$WANT\"")
	if ro < 0 || lh < 0 || st < 0 || ro > lh || lh > st {
		t.Fatalf("install order: read-only %d, install %d, stubs %d",
			ro, lh, st)
	}
	root := t.TempDir()
	keep := writeAt(t, root, ".cache/tools/lefthook-2.3.2/bin", "x")
	gone := writeAt(t, root, ".cache/old-unit/bin", "x")
	if err := os.Chmod(keep, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(keep, 0o755) })
	old := time.Now().Add(-8 * 24 * time.Hour)
	for _, p := range []string{keep, gone, filepath.Dir(gone)} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	checkCache(root, r, maxCacheBytes, maxCacheEntries)
	if _, err := os.Stat(keep); err != nil || !r.OK() {
		t.Errorf("the read-only pinned binary must be kept: %+v",
			r.Findings)
	}
	if _, err := os.Stat(gone); err == nil {
		t.Error("an old writable unit must still be pruned")
	}
}

// TC-195: the install pins equal the ADR-0005 pin table, and HOOKS
// covers all four hooks.
func TestLefthookPinsMatchADR(t *testing.T) {
	root := filepath.Join("..", "..")
	adr := readText(t, filepath.Join(root, "docs", "adr",
		"0005-lefthook-replaces-githooks.md"))
	inst := readText(t, filepath.Join(root, "scripts", "hooks",
		"install.sh"))
	for _, pin := range []struct{ asset, key string }{
		{"lefthook_2.3.2_Linux_x86_64", "SHA_LINUX"},
		{"lefthook_2.3.2_Windows_x86_64.exe", "SHA_WINDOWS"},
	} {
		at := strings.Index(adr, "| `"+pin.asset+"` |")
		if at < 0 {
			t.Fatalf("ADR-0005 has no row for %s", pin.asset)
		}
		row, _, _ := strings.Cut(adr[at:], "\n")
		cells := strings.Split(row, "`")
		want := cells[len(cells)-2]
		if len(want) != 64 ||
			!strings.Contains(inst, pin.key+"=\""+want+"\"\n") {
			t.Errorf("%s: install.sh does not pin %q", pin.asset, want)
		}
	}
	if !strings.Contains(inst, "VERSION=\"2.3.2\"\n") {
		t.Error("install.sh must pin release 2.3.2")
	}
	hooksOK := false
	for _, line := range strings.Split(inst, "\n") {
		if val, ok := strings.CutPrefix(line, "HOOKS="); ok {
			got := map[string]bool{}
			for _, h := range strings.Fields(strings.Trim(val, `"`)) {
				got[h] = true
			}
			hooksOK = got["pre-commit"] && got["commit-msg"] &&
				got["post-commit"] && got["pre-push"]
		}
	}
	if !hooksOK {
		t.Error("install.sh HOOKS must include all four hooks")
	}
}

// standInInstallRepo sets up a repo with a stand-in Lefthook binary
// whose real SHA-256 is patched into scripts/hooks/install.sh.
func standInInstallRepo(t *testing.T) (string, string, string) {
	t.Helper()
	inst := readText(t, filepath.Join("..", "..", "scripts", "hooks",
		"install.sh"))
	stubs := readText(t, filepath.Join("..", "..", "scripts", "hooks",
		"stubs.sh"))
	fakeBody := "#!/usr/bin/env bash\necho \"STANDIN $*\"\n"
	sum := sha256.Sum256([]byte(fakeBody))
	want := hex.EncodeToString(sum[:])
	inst = strings.Replace(inst, "SHA_LINUX=\""+
		strings.TrimSpace(splitInstallPin(inst, "SHA_LINUX"))+"\"",
		"SHA_LINUX=\""+want+"\"", 1)
	inst = strings.Replace(inst, "SHA_WINDOWS=\""+
		strings.TrimSpace(splitInstallPin(inst, "SHA_WINDOWS"))+"\"",
		"SHA_WINDOWS=\""+want+"\"", 1)
	dir := filepath.Join(t.TempDir(), "repo")
	writeAt(t, dir, "scripts/hooks/install.sh", inst)
	writeAt(t, dir, "scripts/hooks/stubs.sh", stubs)
	rel := ".cache/tools/lefthook-2.3.2/lefthook_2.3.2_Linux_x86_64"
	if os.PathSeparator == '\\' {
		rel = ".cache/tools/lefthook-2.3.2/lefthook_2.3.2_Windows_x86_64.exe"
	}
	p := writeAt(t, dir, rel, fakeBody)
	if err := os.Chmod(p, 0o755); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "init", "-q")
	return dir, rel, want
}

func splitInstallPin(inst, key string) string {
	for _, line := range strings.Split(inst, "\n") {
		if val, ok := strings.CutPrefix(line, key+"="); ok {
			return strings.Trim(val, `"`)
		}
	}
	return ""
}

func runInstallEnv(t *testing.T, dir string, env ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(gitBash(t), "scripts/hooks/install.sh")
	cmd.Dir = dir
	cmd.Env = cleanEnv(env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TC-195, E-121, E-124, E-125: install.sh rejects unpinned PATH
// binaries and persistent/explicit-empty global hook-folder settings,
// and cleanly installs all four fail-closed hook stubs end-to-end.
func TestLefthookInstallStandIn(t *testing.T) {
	dir, rel, want := standInInstallRepo(t)
	t.Cleanup(func() {
		_ = os.Chmod(filepath.Join(dir, filepath.FromSlash(rel)), 0o755)
	})
	emptyCfg := writeAt(t, t.TempDir(), "empty.gitconfig", "")
	other := t.TempDir()
	decoy := writeAt(t, other, "lefthook", "#!/usr/bin/env bash\nexit 0\n")
	if err := os.Chmod(decoy, 0o755); err != nil {
		t.Fatal(err)
	}
	badPath := other + string(os.PathListSeparator) + os.Getenv("PATH")
	if out, err := runInstallEnv(t, dir, "PATH="+badPath,
		"GIT_CONFIG_GLOBAL="+emptyCfg, "GIT_CONFIG_NOSYSTEM=1"); err == nil ||
		!strings.Contains(out, "unpinned lefthook is on PATH") {
		t.Fatalf("unpinned PATH must fail: err=%v %s", err, out)
	}
	hpKey := cat("hooks", "Path")
	for name, val := range map[string]string{
		"empty": `""`, "custom": "/dev/null",
	} {
		gcfg := writeAt(t, t.TempDir(), name+".gitconfig",
			"[core]\n\t"+hpKey+" = "+val+"\n")
		if out, err := runInstallEnv(t, dir, "GIT_CONFIG_GLOBAL="+gcfg,
			"GIT_CONFIG_NOSYSTEM=1"); err == nil ||
			!strings.Contains(out, "is still set") {
			t.Fatalf("%s setting must fail: err=%v %s", name, err, out)
		}
		if _, err := os.Stat(filepath.Join(dir, ".git", "hooks",
			"pre-commit")); err == nil {
			t.Fatalf("stub written after %s refusal", name)
		}
	}
	if out, err := runInstallEnv(t, dir, "GIT_CONFIG_GLOBAL="+emptyCfg,
		"GIT_CONFIG_NOSYSTEM=1"); err != nil {
		t.Fatalf("clean install must pass: %v\n%s", err, out)
	}
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil || info.Mode().Perm()&0o200 != 0 {
		t.Fatalf("installed binary must be read-only: err=%v mode=%v",
			err, info)
	}
	for _, h := range []string{"pre-commit", "commit-msg",
		"post-commit", "pre-push"} {
		out, ok := runHookFile(t, dir, h)
		if !ok || !strings.Contains(out, "STANDIN run "+h) {
			t.Errorf("%s stub failed: %s", h, out)
		}
		stub := readText(t, filepath.Join(dir, ".git", "hooks", h))
		if !strings.Contains(stub, want) {
			t.Errorf("%s stub missing pin %s", h, want)
		}
	}
}
