// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCheckCacheCap(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache/big", "abc")
	r := &Report{}
	checkCache(dir, r, 2, 100)
	if r.OK() {
		t.Fatal("cache over a 2-byte cap should fail")
	}
}

func TestCheckCachePrune(t *testing.T) {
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
	dir := buildFixture(t)
	if err := os.Remove(filepath.Join(vaultOverride,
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
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/policy.go", "package gate\n")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("worktree drift should fail")
	}
}

func TestGateFilesUntracked(t *testing.T) {
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/new.go", "package gate\n")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("an untracked gate file should fail")
	}
}

func TestGateFilesHiddenFlag(t *testing.T) {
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
	dir := t.TempDir()
	vault := t.TempDir()
	useVault(t, vault)
	writeAt(t, vault, "policy/gate.key", strings.Repeat("k", 32))
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	spdx := "// SPDX-License-Identifier: Apache-2.0\n"
	sh := "#!/usr/bin/env bash\n" +
		"# SPDX-License-Identifier: Apache-2.0\n"
	files := fixtureFiles(spdx, sh)
	for rel, body := range files {
		p := writeAt(t, dir, rel, body)
		if strings.HasPrefix(rel, ".githooks/") ||
			rel == "scripts/gate.sh" {
			if err := os.Chmod(p, 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	addSkills(t, dir)
	runGit(t, dir, "add", "-A")
	for _, p := range []string{
		".githooks/pre-commit", ".githooks/post-commit",
		".githooks/pre-push", ".githooks/commit-msg",
		"scripts/gate.sh",
	} {
		runGit(t, dir, "update-index", "--chmod=+x", p)
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	pins := ""
	for _, p := range requiredFiles {
		pins += idx.SHAs[p] + "  " + p + "\n"
	}
	writeAt(t, vault, "policy/gate-pins.txt", pins)
	writeAt(t, vault, "policy/denylist.txt", "private.example\n")
	writeSkillPins(t, vault, dir)
	return dir
}

func fixtureFiles(spdx, sh string) map[string]string {
	files := map[string]string{
		"LICENSE":               "Apache License\nVersion 2.0\n",
		".gitattributes":        "* text=auto eol=lf\n",
		"AGENTS.md":             "# Rules\n",
		"CLAUDE.md":             "# Rules\n",
		"GEMINI.md":             "# Rules\n",
		"go.mod":                "module x\n\ngo 1.27.0\n",
		"specs/00-gates.md":     goodSpec,
		".githooks/pre-commit":  sh + "exit 0\n",
		".githooks/post-commit": sh + "exit 0\n",
		".githooks/pre-push":    sh + "exit 0\n",
		".githooks/commit-msg":  sh + "exit 0\n",
		"scripts/gate.sh":       sh + "exit 0\n",
		"cmd/lm-gate/main.go":   spdx + "package main\n",
	}
	for _, p := range requiredFiles {
		if strings.HasPrefix(p, "internal/gate/") {
			files[p] = spdx + "package gate\n"
		}
	}
	return files
}

func writeAt(t *testing.T, dir, rel, body string) string {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, p, body)
	if filepath.Base(rel) == "gate.key" {
		secureKey(t, p)
	}
	return p
}

// useVault points the gate at a test vault and puts the old value
// back when the test ends, so no test leaks its vault into the next.
func useVault(t *testing.T, dir string) {
	t.Helper()
	old := vaultOverride
	vaultOverride = dir
	t.Cleanup(func() { vaultOverride = old })
}
