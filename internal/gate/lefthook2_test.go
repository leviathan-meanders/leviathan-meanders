// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// lhName is the Lefthook switch name, built in two parts so this file
// never holds a bypass token itself.
const lhName = "LEFT" + "HOOK"

// TC-99, TC-188: a Lefthook local or second config is refused at any
// depth and in any letter case; the root lefthook.yml is not.
func TestLefthookExtraConfigPaths(t *testing.T) {
	bad := []string{
		"lefthook-local.yml", "LEFTHOOK-LOCAL.YML", "docs/lefthook-local.yml",
		".lefthook-local.yaml", ".config/lefthook-local.toml",
		"a/b/Lefthook-Local.json", ".lefthook.yml", "LEFTHOOK.yml",
		".config/lefthook.yml", "x/lefthook.yaml", "lefthook.jsonc",
		".lefthook/pre-commit/x.sh", "a/.LEFTHOOK-LOCAL/pre-push/y.sh",
	}
	for _, p := range bad {
		if msg, fix := hookPathFinding(p); msg != lefthookExtraMsg ||
			fix != lefthookExtraFix {
			t.Errorf("%s must be refused as a second config: %q", p, msg)
		}
	}
	good := []string{
		lefthookPath, "docs/lefthook.md", "lefthook-local.md",
		"scripts/hooks/pre-commit.sh", "lefthook.yml.txt",
		"docs/adr/0005-lefthook-replaces-githooks.md", "lefthook",
	}
	for _, p := range good {
		if msg, _ := hookPathFinding(p); msg != "" {
			t.Errorf("%s must pass: %q", p, msg)
		}
	}
}

// TC-187: any file under .githooks, in any letter case, is retired.
func TestLefthookRetiredFolder(t *testing.T) {
	for _, p := range []string{".githooks/pre-commit", ".GitHooks/x.sh",
		".githooks/a/b"} {
		if msg, fix := hookPathFinding(p); msg != lefthookRetiredMsg ||
			fix != lefthookRetiredFix {
			t.Errorf("%s must be refused: %q", p, msg)
		}
	}
	if msg, _ := hookPathFinding("docs/.githooks.md"); msg != "" {
		t.Errorf("a doc that names the folder must pass: %q", msg)
	}
}

// lhIndexFixture stages lefthook.yml with body in a fixture repository
// and returns the repository and its index.
func lhIndexFixture(t *testing.T, body string) (string, *Index) {
	t.Helper()
	dir := buildFixture(t)
	writeAt(t, dir, lefthookPath, body)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, idx
}

// TC-188, TC-190: CheckHooks reads the staged lefthook.yml and every
// staged path.
func TestCheckHooksStaged(t *testing.T) {
	dir, idx := lhIndexFixture(t, goodLefthook)
	r := &Report{}
	CheckHooks(dir, idx, r)
	if !r.OK() {
		t.Fatalf("the approved config must pass: %+v", r.Findings)
	}
	bad := strings.Replace(goodLefthook, "  parallel: false\n",
		"  skip: true\n", 1)
	dir, idx = lhIndexFixture(t, bad)
	r = &Report{}
	CheckHooks(dir, idx, r)
	if r.OK() || r.Findings[0].Rule != lefthookBypassMsg ||
		r.Findings[0].Path != lefthookPath || r.Findings[0].Line != 12 {
		t.Fatalf("a staged skip key must fail on line 12: %+v",
			r.Findings)
	}
	writeAt(t, dir, "sub/lefthook-local.yml", "pre-commit:\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckHooks(dir, idx, r)
	if len(r.Findings) != 1 || r.Findings[0].Rule != lefthookExtraMsg {
		t.Fatalf("a tracked local config must fail first: %+v",
			r.Findings)
	}
}

// TC-188: a missing or unreadable lefthook.yml blob.
func TestCheckHooksBlob(t *testing.T) {
	r := &Report{}
	CheckHooks(t.TempDir(), &Index{Paths: map[string]bool{},
		SHAs: map[string]string{}}, r)
	if !r.OK() {
		t.Fatalf("no lefthook.yml is CheckRequired's finding: %+v",
			r.Findings)
	}
	idx := &Index{Paths: map[string]bool{lefthookPath: true},
		SHAs: map[string]string{lefthookPath: strings.Repeat("0", 64)}}
	r = &Report{}
	CheckHooks(t.TempDir(), idx, r)
	if r.OK() || r.Findings[0].Rule != lefthookUnreadMsg {
		t.Fatalf("an unreadable blob must fail: %+v", r.Findings)
	}
}

// TC-193, E-115: a local or second config on disk, tracked or not,
// ignored or not, is refused where Lefthook reads it.
func TestCheckLefthookDisk(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, lefthookPath, goodLefthook)
	writeAt(t, dir, "docs/lefthook-local.yml", "x\n")
	r := &Report{}
	CheckLefthookDisk(dir, r)
	if !r.OK() {
		t.Fatalf("lefthook.yml and a nested file pass: %+v", r.Findings)
	}
	for _, rel := range []string{"lefthook-local.yml",
		".config/lefthook-local.toml", ".lefthook.yaml",
		".config/lefthook.yml", "lefthook.json"} {
		p := writeAt(t, dir, rel, "pre-commit:\n")
		r = &Report{}
		CheckLefthookDisk(dir, r)
		if len(r.Findings) != 1 || r.Findings[0].Path != rel ||
			r.Findings[0].Rule != lefthookDiskMsg {
			t.Errorf("%s must be refused: %+v", rel, r.Findings)
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, sub := range []string{".lefthook", ".lefthook-local"} {
		dp := filepath.Join(dir, sub)
		if err := os.MkdirAll(dp, 0o755); err != nil {
			t.Fatal(err)
		}
		r = &Report{}
		CheckLefthookDisk(dir, r)
		if len(r.Findings) != 1 || r.Findings[0].Path != sub ||
			r.Findings[0].Rule != lefthookDiskMsg {
			t.Errorf("%s folder must be refused: %+v", sub, r.Findings)
		}
		if err := os.Remove(dp); err != nil {
			t.Fatal(err)
		}
	}
}

// TC-192: the Lefthook switches that skip hooks are bypass tokens in
// scripts and configs, like the no-verify flag; a doc may name them.
func TestLefthookBypassTokens(t *testing.T) {
	bad := []Entry{
		{Path: "a.sh", Content: []byte(lhName + "=0 git commit\n")},
		{Path: "a.sh", Content: []byte("export " + lhName + "=false\n")},
		{Path: "a.sh", Content: []byte(`export "` + lhName + `"=0` + "\n")},
		{Path: "a.sh", Content: []byte("'" + lhName + "'=0\n")},
		{Path: "a.sh", Content: []byte("x=1 " + lhName + "='0' git push\n")},
		{Path: "ci.yml", Content: []byte("env:\n  " + lhName + ": \"0\"\n")},
		{Path: "ci.yml",
			Content: []byte("env:\n  \"" + lhName + "\": \"0\"\n")},
		{Path: "a.sh", Content: []byte(lhName + "_EXCLUDE=gate git x\n")},
		{Path: "a.sh", Content: []byte("export " +
			strings.ToLower(lhName) + "_config=a\n")},
		{Path: "a.sh", Content: []byte(lhName + "_BIN=true git x\n")},
		{Path: "x.go", Content: []byte("// " + lhName + " = FALSE\n")},
		// Any value: one read from a variable can still be 0.
		{Path: "a.sh", Content: []byte(lhName + "=1 git commit\n")},
		{Path: "a.sh", Content: []byte(lhName + "=00 x\n")},
		{Path: "a.sh", Content: []byte(lhName + "=\"${OFF:-0}\" git x\n")},
		{Path: "a.sh", Content: []byte("export " + lhName + "=$X\n")},
		{Path: "x.go", Content: []byte("os.Setenv(\"" + lhName +
			"\", v)\n")},
		{Path: "x.rs", Content: []byte("std::env::set_var(\"" +
			strings.ToLower(lhName) + "\", \"0\");\n")},
	}
	for _, e := range bad {
		r := &Report{}
		CheckSuppressions(e, r)
		if r.OK() || !strings.Contains(r.Findings[0].Rule, "banned") {
			t.Errorf("%s %q must be refused", e.Path, e.Content)
		}
	}
	good := []Entry{
		{Path: "a.sh", Content: []byte(lhName + "_VERBOSE=1 x\n")},
		{Path: "a.sh", Content: []byte("lefthook install\n")},
		{Path: "a.sh", Content: []byte("MY" + lhName + "=0 x\n")},
		{Path: "a.sh", Content: []byte("[ \"$" + lhName + "\" = 1 ]\n")},
		{Path: "x.go", Content: []byte("m := map[string]bool{\"" +
			strings.ToLower(lhName) + "\": true}\n")},
		{Path: "docs/user-manual.md",
			Content: []byte(lhName + "=0 is a bypass.\n")},
	}
	for _, e := range good {
		r := &Report{}
		CheckSuppressions(e, r)
		if !r.OK() {
			t.Errorf("%s %q must pass: %+v", e.Path, e.Content,
				r.Findings)
		}
	}
}

// TC-194: lefthook.yml is owner-pinned and required, and the hooks
// move with it.
func TestLefthookPinnedAndRequired(t *testing.T) {
	for _, p := range []string{lefthookPath, "LEFTHOOK.YML",
		"scripts/hooks/install.sh"} {
		if !isOwnerPinned(p) {
			t.Errorf("%s must be owner-pinned", p)
		}
	}
	if isOwnerPinned("docs/lefthook.yml") || isOwnerPinned(".githooks/x") {
		t.Error("only the root lefthook.yml is pinned by name")
	}
	need := map[string]bool{
		lefthookPath:                   true,
		"scripts/hooks/pre-commit.sh":  true,
		"scripts/hooks/commit-msg.sh":  true,
		"scripts/hooks/post-commit.sh": true,
		"scripts/hooks/pre-push.sh":    true,
		"scripts/hooks/install.sh":     true,
		"scripts/hooks/stubs.sh":       true,
	}
	for _, p := range requiredFiles {
		delete(need, p)
		if strings.HasPrefix(p, ".githooks/") {
			t.Errorf("%s is retired", p)
		}
	}
	if len(need) != 0 {
		t.Errorf("not required: %v", need)
	}
}

// lhRepo returns a fixture repository with lefthook.yml committed.
func lhRepo(t *testing.T) string {
	t.Helper()
	dir := buildFixture(t)
	runGit(t, dir, "commit", "-q", "-m", "x")
	return dir
}

// TC-194, E-119: Lefthook reads lefthook.yml and the hook scripts from
// the worktree, so CheckGateFiles refuses a hidden flag, an unstaged
// edit, and an untracked hook file there.
func TestLefthookGateFiles(t *testing.T) {
	dir := lhRepo(t)
	r := &Report{}
	CheckGateFiles(dir, r)
	if !r.OK() {
		t.Fatalf("a clean fixture must pass: %+v", r.Findings)
	}
	runGit(t, dir, "update-index", "--assume-unchanged", lefthookPath)
	r = &Report{}
	CheckGateFiles(dir, r)
	if r.OK() || r.Findings[0].Path != lefthookPath {
		t.Fatalf("a hidden flag must fail: %+v", r.Findings)
	}
	runGit(t, dir, "update-index", "--no-assume-unchanged", lefthookPath)
	writeAt(t, dir, lefthookPath, goodLefthook+"# edit\n")
	r = &Report{}
	CheckGateFiles(dir, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "worktree") {
		t.Fatalf("an unstaged lefthook.yml edit must fail: %+v",
			r.Findings)
	}
	runGit(t, dir, "checkout", "--", lefthookPath)
	writeAt(t, dir, "scripts/hooks/extra.sh", "#!/usr/bin/env bash\n")
	r = &Report{}
	CheckGateFiles(dir, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "untracked") {
		t.Fatalf("an untracked hook file must fail: %+v", r.Findings)
	}
}

// installRepo makes a repository with the real install script and,
// when body is not empty, a stand-in Lefthook binary.
func installRepo(t *testing.T, body string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "scripts",
		"hooks", "install.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "repo")
	writeAt(t, dir, "scripts/hooks/install.sh", string(src))
	asset := "lefthook_2.3.2_Linux_x86_64"
	if runtime.GOOS == "windows" {
		asset = "lefthook_2.3.2_Windows_x86_64.exe"
	}
	if body != "" {
		writeAt(t, dir, ".cache/tools/lefthook-2.3.2/"+asset, body)
	}
	runGit(t, dir, "init", "-q")
	return dir
}

// runInstall runs the install script and returns its output.
func runInstall(t *testing.T, dir string, extra ...string) string {
	t.Helper()
	cmd := exec.Command(gitBash(t), filepath.FromSlash(
		"scripts/hooks/install.sh"))
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		up := strings.ToUpper(k)
		if !strings.HasPrefix(up, "GIT_") &&
			!strings.HasPrefix(up, lhName) {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, extra...)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("install must fail here:\n%s", out)
	}
	return string(out)
}

// TC-195, E-118: install refuses a Lefthook switch, a missing binary,
// and one whose SHA-256 differs from the pin, and installs no hook.
func TestLefthookInstallRefuses(t *testing.T) {
	dir := installRepo(t, "")
	if out := runInstall(t, dir, "WSL_DISTRO_NAME=Ubuntu"); !strings.Contains(
		out, "WSL is banned") {
		t.Fatalf("WSL refusal: %s", out)
	}
	if out := runInstall(t, dir, lhName+"_CONFIG=bad.yml"); !strings.Contains(
		out, "a Lefthook switch is set") {
		t.Fatalf("switch bypass: %s", out)
	}
	if out := runInstall(t, dir); !strings.Contains(out,
		"the pinned Lefthook is missing") {
		t.Fatalf("missing binary: %s", out)
	}
	dir = installRepo(t, "#!/bin/sh\nexit 0\n")
	if out := runInstall(t, dir); !strings.Contains(out,
		"does not match its SHA-256 pin") {
		t.Fatalf("wrong binary: %s", out)
	}
	for _, h := range []string{"pre-commit", "commit-msg",
		"post-commit", "pre-push"} {
		hook := filepath.Join(dir, ".git", "hooks", h)
		if _, err := os.Stat(hook); err == nil {
			t.Fatalf("no %s hook may be installed after a refusal", h)
		}
	}
}

// TC-188, TC-193: the full commit check runs the hook rules: a staged
// skip key and a local config on disk are both reported.
func TestCheckAllRunsLefthookRules(t *testing.T) {
	bad := strings.Replace(goodLefthook, "  parallel: false\n",
		"  only: true\n", 1)
	dir, _ := lhIndexFixture(t, bad)
	if err := os.MkdirAll(filepath.Join(dir, ".lefthook-local"),
		0o755); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckLefthookDisk(dir, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != ".lefthook-local" ||
		r.Findings[0].Rule != lefthookDiskMsg {
		t.Fatalf(".lefthook-local folder must fail: %+v", r.Findings)
	}
	if err := os.Remove(filepath.Join(dir, ".lefthook-local")); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, ".config/lefthook-local.yml", "pre-commit:\n")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckAll(dir, idx, r)
	rules := map[string]bool{}
	for _, f := range r.Findings {
		rules[f.Rule] = true
	}
	if !rules[lefthookBypassMsg] || !rules[lefthookDiskMsg] {
		t.Fatalf("both hook rules must run: %+v", r.Findings)
	}
}
