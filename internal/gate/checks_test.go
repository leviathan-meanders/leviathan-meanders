// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestCheckCacheCap(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".cache/big", "abc")
	r := &Report{}
	checkCache(dir, r, 2, 100)
	if r.OK() {
		t.Fatal("cache over a 2-byte cap should fail")
	}
}

func TestCheckCachePrune(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := writeAt(t, dir, ".cache/old.txt", "x")
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckCache(dir, r)
	if !r.OK() {
		t.Fatalf("prune should pass: %v", r.Findings)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("old cache file was not pruned")
	}
}

func TestCheckAttributes(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{{
		Path: ".gitattributes", Content: []byte("* -text\n"),
	}}}
	r := &Report{}
	CheckAttributes(t.TempDir(), idx, r)
	if r.OK() {
		t.Fatal("missing eol=lf should fail")
	}
	idx.Entries[0].Content = []byte("* text=auto eol=lf\n")
	r = &Report{}
	CheckAttributes(t.TempDir(), idx, r)
	if !r.OK() {
		t.Fatalf("good attributes should pass: %v", r.Findings)
	}
}

func TestCheckAllFixture(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAll(dir, idx, r)
	if !r.OK() {
		t.Fatalf("clean fixture failed: %v", r.Findings)
	}
	writeAt(t, dir, "bad"+"."+"ps1", "x\n")
	runGit(t, dir, "add", "-A")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckAll(dir, idx, r)
	if r.OK() {
		t.Fatal("staged ps1 should fail")
	}
}

func TestCheckAllMissingDenyList(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	if err := os.Remove(filepath.Join(vaultPath(dir),
		"policy", "denylist.txt")); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAll(dir, idx, r)
	if r.OK() {
		t.Fatal("missing deny-list should fail closed")
	}
}

func TestGateFilesDrift(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/policy.go", "package gate\n")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("worktree drift should fail")
	}
}

func TestGateFilesUntracked(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/new.go", "package gate\n")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("an untracked gate file should fail")
	}
}

func TestGateFilesHiddenFlag(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "update-index", "--assume-unchanged",
		"internal/gate/policy.go")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("assume-unchanged should fail")
	}
}

func TestGatePins(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if !r.OK() {
		t.Fatalf("matching pins should pass: %v", r.Findings)
	}
	idx.SHAs["internal/gate/policy.go"] = "deadbeef"
	r = &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("a changed gate source should fail")
	}
	useVault(t, t.TempDir())
	r = &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("missing pins should fail closed")
	}
}

func TestCheckCopies(t *testing.T) {
	t.Parallel()
	idx := &Index{SHAs: map[string]string{
		"AGENTS.md": "a", "CLAUDE.md": "a", "GEMINI.md": "b",
	}}
	r := &Report{}
	CheckCopies("", idx, r)
	if r.OK() {
		t.Fatal("different rulebooks should fail")
	}
	idx.SHAs["GEMINI.md"] = "a"
	r = &Report{}
	CheckCopies("", idx, r)
	if !r.OK() {
		t.Fatalf("copies should pass: %v", r.Findings)
	}
}

func buildFixture(t *testing.T) string {
	t.Helper()
	tplRepo, tplVlt := fixtureTemplate(t)
	base := t.TempDir()
	dir := filepath.Join(base, "repo")
	vault := filepath.Join(base, "leviathan-meanders-vault")
	if err := copyTree(tplRepo, dir); err != nil {
		t.Fatal(err)
	}
	if err := copyTree(tplVlt, vault); err != nil {
		t.Fatal(err)
	}
	secureKey(t, filepath.Join(vault, "policy", "gate.key"))
	return dir
}

func fixtureFiles(spdx, sh string) map[string]string {
	files := map[string]string{
		"LICENSE":                      "Apache License\nVersion 2.0\n",
		".gitattributes":               "* text=auto eol=lf\n",
		"lefthook.yml":                 goodLefthook,
		"AGENTS.md":                    "# Rules\n",
		"CLAUDE.md":                    "# Rules\n",
		"GEMINI.md":                    "# Rules\n",
		"go.mod":                       "module x\n\ngo 1.27.0\n",
		"specs/00-gates.md":            goodSpec,
		"docs/build-plan.md":           "REQ-00-001\n",
		"scripts/hooks/pre-commit.sh":  sh + "exit 0\n",
		"scripts/hooks/commit-msg.sh":  sh + "exit 0\n",
		"scripts/hooks/post-commit.sh": sh + "exit 0\n",
		"scripts/hooks/pre-push.sh":    sh + "exit 0\n",
		"scripts/hooks/install.sh":     sh + "exit 0\n",
		"scripts/hooks/stubs.sh":       sh + "exit 0\n",
		"scripts/gate.sh":              sh + "exit 0\n",
		"cmd/lm-gate/main.go":          spdx + "package main\n\n// REQ-00-001\n",
		"modules/mod_x/a.go":           spdx + "package x\n",
	}
	for _, p := range requiredFiles {
		if strings.HasPrefix(p, "internal/gate/") {
			files[p] = spdx + "package gate\n"
		}
	}
	files["specs/00-gates.md"] = withCodeMap(goodSpec, files)
	return files
}

// fixtureSpec returns spec with the code map of the fixture files, so
// a test that stages its own spec keeps every fixture file mapped.
func fixtureSpec(spec string) string {
	spdx := "// SPDX-License-Identifier: Apache-2.0\n"
	return withCodeMap(spec, fixtureFiles(spdx, "#!/usr/bin/env bash\n"+spdx))
}

// withCodeMap adds one code-map row per code file in files to the
// design section of spec, so the fixture passes REQ-00-165.
func withCodeMap(spec string, files map[string]string) string {
	var code []string
	for p := range files {
		if IsCodePath(p) {
			code = append(code, p)
		}
	}
	sort.Strings(code)
	var b strings.Builder
	for i, p := range code {
		fmt.Fprintf(&b, "| CODE-00-%03d | `%s` | REQ-00-001 | "+
			"A stand-in file for the gate tests |\n", i+1, p)
	}
	return strings.Replace(spec, "\n## 4. Test cases",
		"\n"+b.String()+"\n## 4. Test cases", 1)
}

// writeAt writes body at dir/rel. A file under a top bin/ folder is a
// stand-in program found through PATH, so writeExec makes it runnable:
// Linux skips a PATH entry without the execute bit and runs the real
// tool instead (Windows Git Bash does not check it, which hid this).
func writeAt(t *testing.T, dir, rel, body string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(rel, "bin/") {
		writeExec(t, p, body)
		return p
	}
	writeFile(t, p, body)
	if filepath.Base(rel) == "gate.key" {
		secureKey(t, p)
	}
	return p
}

// TestWriteAtBinIsExecutable checks that writeAt makes a bin/ stand-in
// executable and leaves other files plain, so a fake go, git, or nproc
// shadows the real tool on Linux too.
func TestWriteAtBinIsExecutable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cases := map[string]bool{"bin/go": true, "notes/bin.txt": false}
	for rel, want := range cases {
		fi, err := os.Stat(writeAt(t, dir, rel, "#!/bin/bash\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm()&0o100 != 0; runtime.GOOS != "windows" &&
			got != want {
			t.Errorf("%s: owner execute bit %v, want %v", rel, got, want)
		}
	}
}

// useVault points the gate at a test vault and puts the old value
// back when the test ends, so no test leaks its vault into the next.
func useVault(t *testing.T, dir string) {
	t.Helper()
	vaultDefaultMu.Lock()
	old := vaultDefault
	vaultDefault = dir
	vaultDefaultMu.Unlock()
	t.Cleanup(func() {
		vaultDefaultMu.Lock()
		vaultDefault = old
		vaultDefaultMu.Unlock()
	})
}

// useVaultFor points root's gate checks at dir and restores any prior
// per-root override when the test ends.
func useVaultFor(t *testing.T, root, dir string) {
	t.Helper()
	key := filepath.Clean(root)
	prev, had := vaultOverrides.Load(key)
	vaultOverrides.Store(key, dir)
	t.Cleanup(func() {
		if had {
			vaultOverrides.Store(key, prev)
			return
		}
		vaultOverrides.Delete(key)
	})
}

func TestUseVaultForPerRootIsolation(t *testing.T) {
	t.Parallel()
	rootA := t.TempDir()
	rootB := t.TempDir()
	rootC := t.TempDir()
	vA := t.TempDir()
	vA2 := t.TempDir()
	vC := t.TempDir()
	useVaultFor(t, rootA, vA)
	if got := vaultPath(rootA); got != vA {
		t.Fatalf("rootA vault = %q, want %q", got, vA)
	}
	wantB := filepath.Join(rootB, "..", "leviathan-meanders-vault")
	if got := vaultPath(rootB); got != wantB {
		t.Fatalf("rootB vault = %q, want %q", got, wantB)
	}
	t.Run("nested", func(t *testing.T) {
		useVaultFor(t, rootA, vA2)
		if got := vaultPath(rootA); got != vA2 {
			t.Fatalf("nested rootA = %q, want %q", got, vA2)
		}
	})
	if got := vaultPath(rootA); got != vA {
		t.Fatalf("restored rootA = %q, want %q", got, vA)
	}
	t.Run("fresh-root", func(t *testing.T) {
		useVaultFor(t, rootC, vC)
		if got := vaultPath(rootC); got != vC {
			t.Fatalf("fresh rootC = %q, want %q", got, vC)
		}
	})
	wantC := filepath.Join(rootC, "..", "leviathan-meanders-vault")
	if got := vaultPath(rootC); got != wantC {
		t.Fatalf("cleaned rootC = %q, want %q", got, wantC)
	}
}

func TestGatePinsGitHub(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	dep, extra := ".github/dependabot.yml", ".github/extra.yml"
	var idx *Index
	run := func() (r Report) {
		runGit(t, dir, "add", "-A")
		var err error
		if idx, err = LoadIndex(dir); err != nil {
			t.Fatal(err)
		}
		CheckGatePins(dir, idx, &r)
		return r
	}
	writeAt(t, dir, dep, "version: 2\n")
	run()
	pf := filepath.Join(vaultPath(dir), "policy", "gate-pins.txt")
	raw, err := os.ReadFile(pf)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, pf, string(raw)+"\n"+idx.SHAs[dep]+"  "+dep+"\n")
	if r := run(); !r.OK() {
		t.Fatalf("pinned dependabot should pass: %v", r.Findings)
	}
	writeAt(t, dir, dep, "version: 2\nupdates: []\n")
	if r := run(); r.OK() || r.Findings[0].Path != dep {
		t.Fatalf("edited %s must fail: %v", dep, r.Findings)
	}
	writeAt(t, dir, dep, "version: 2\n")
	writeAt(t, dir, extra, "k: v\n")
	if r := run(); r.OK() || r.Findings[0].Path != extra {
		t.Fatalf("unpinned %s must fail: %v", extra, r.Findings)
	}
	if rule, fix := pinFinding("a.txt", "b", "",
		map[string]string{"a.txt": "a"}); rule == "" || fix == "" {
		t.Fatal("drift on any pinned file must fail")
	}
}
