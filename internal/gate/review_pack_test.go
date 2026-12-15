// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// stubToken is what the stub lm-gate prints, so a test can prove the
// pack's review-tree.txt came from lm-gate and not from Git.
const stubToken = "stub-receipt-tree"

// reviewPackRepo builds a small staged repository with a stub
// cmd/lm-gate, the Tier evidence files, and one tracked file.
func reviewPackRepo(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "go.mod", "module a\n\ngo 1.27\n")
	writeAt(t, dir, "a.go", "package a\n")
	writeAt(t, dir, ".gitignore", ".cache/\n")
	writeAt(t, dir, "tier1.txt", "Mechanical checks passed.\n")
	writeAt(t, dir, "tier2.txt", "Tier 2 passed.\n")
	writeAt(t, dir, "cmd/lm-gate/main.go", "package main\n\n"+
		"import (\n\t\"fmt\"\n\t\"os\"\n)\n\nfunc main() {\n"+
		"\tif len(os.Args) > 1 && os.Args[len(os.Args)-1] == "+
		"\"needed\" {\n\t\tfmt.Println(\"stub-needed-skills\")\n"+
		"\t\treturn\n\t}\n"+
		"\tif len(os.Args) > 1 && os.Args[len(os.Args)-1] == "+
		"\"--paths\" {\n\t\tfmt.Println(\"stub-needed-paths\")\n"+
		"\t\treturn\n\t}\n\tfmt.Println(\""+
		stubToken+"\")\n}\n")
	runGit(t, dir, "add", "-A")
	return dir, strings.TrimSpace(gitOut(t, dir, "write-tree"))
}

// packScript is the absolute path of scripts/review-pack.sh.
func packScript(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "scripts",
		"review-pack.sh"))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// runPack builds the pack in dir and fails the test if it cannot.
func runPack(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command(gitBash(t), packScript(t), "tier1.txt",
		"tier2.txt")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("review-pack: %v: %s", err, out)
	}
}

// packDirs lists the pack folders in a repository.
func packDirs(t *testing.T, dir string) []string {
	t.Helper()
	packs, err := filepath.Glob(filepath.Join(dir, ".cache",
		"review-pack-*"))
	if err != nil || len(packs) != 1 {
		t.Fatalf("packs: %v %v", packs, err)
	}
	return packs
}

// The review pack holds the tree, the receipt tree, the files, the
// diff, the index, both Tier evidence files, and the findings table.
func TestReviewPack(t *testing.T) {
	t.Parallel()
	dir, tree := reviewPackRepo(t)
	body := "| ID | root |\n"
	writeAt(t, filepath.Join(dir, ".cache"),
		"review-findings-"+tree[:8]+".md", body)
	runPack(t, dir)
	pack := packDirs(t, dir)[0]
	if filepath.Base(pack) != "review-pack-"+tree[:8] {
		t.Fatalf("folder %q, want review-pack-%s", pack, tree[:8])
	}
	for _, p := range []string{"tree.txt", "review-tree.txt",
		"needed-skills.txt", "needed-paths.txt", "diff.patch",
		"index.txt", "tier1.txt",
		"tier2.txt", "findings.md", "files/go.mod", "files/a.go"} {
		if _, err := os.Stat(filepath.Join(pack, p)); err != nil {
			t.Errorf("the pack lacks %s: %v", p, err)
		}
	}
	got, err := os.ReadFile(filepath.Join(pack, "tree.txt"))
	if err != nil || strings.TrimSpace(string(got)) != tree {
		t.Fatalf("tree.txt = %q, want %q", got, tree)
	}
	receipt, err := os.ReadFile(filepath.Join(pack,
		"review-tree.txt"))
	if err != nil || strings.TrimSpace(string(receipt)) != stubToken {
		t.Fatalf("review-tree.txt = %q, %v", receipt, err)
	}
	needed, err := os.ReadFile(filepath.Join(pack,
		"needed-skills.txt"))
	if err != nil ||
		strings.TrimSpace(string(needed)) != "stub-needed-skills" {
		t.Fatalf("needed-skills.txt = %q, %v", needed, err)
	}
	scoped, err := os.ReadFile(filepath.Join(pack, "needed-paths.txt"))
	if err != nil ||
		strings.TrimSpace(string(scoped)) != "stub-needed-paths" {
		t.Fatalf("needed-paths.txt = %q, %v", scoped, err)
	}
	if strings.TrimSpace(string(receipt)) == tree {
		t.Fatal("the receipt tree must differ from the Git tree")
	}
	found, err := os.ReadFile(filepath.Join(pack, "findings.md"))
	if err != nil || string(found) != body {
		t.Fatalf("findings.md = %q, %v", found, err)
	}
	diff, err := os.ReadFile(filepath.Join(pack, "diff.patch"))
	if err != nil || !strings.Contains(string(diff), "a.go") {
		t.Fatalf("diff.patch misses the staged file: %v", err)
	}
	index, err := os.ReadFile(filepath.Join(pack, "index.txt"))
	if err != nil || !strings.Contains(string(index), "100644") ||
		!strings.Contains(string(index), "a.go") {
		t.Fatalf("index.txt misses the staged mode or path: %v", err)
	}
	file, err := os.ReadFile(filepath.Join(pack, "files", "a.go"))
	if err != nil || strings.TrimSpace(string(file)) != "package a" {
		t.Fatalf("files/a.go = %q, %v", file, err)
	}
}

// A second run on the same tree is refused, so one tree has one pack.
func TestReviewPackRefusesExisting(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	runPack(t, dir)
	cmd := exec.Command(gitBash(t), packScript(t), "tier1.txt",
		"tier2.txt")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "already exists") {
		t.Fatalf("a second run must be refused: %v: %s", err, out)
	}
}

// The pack refuses a bad call and a folder that is not a repository.
func TestReviewPackRefuses(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, "tier1.txt", "t1\n")
	writeAt(t, dir, "tier2.txt", "t2\n")
	cmd := exec.Command(gitBash(t), packScript(t))
	if err := cmd.Run(); err == nil {
		t.Fatal("a missing argument must fail")
	}
	cmd = exec.Command(gitBash(t), packScript(t),
		filepath.Join(dir, "tier1.txt"),
		filepath.Join(dir, "tier2.txt"))
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		t.Fatal("a non-repository must fail")
	}
}

// The pack refuses an unstaged edit and an untracked file.
func TestReviewPackRefusesDirty(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, dir string) error {
		t.Helper()
		cmd := exec.Command(gitBash(t), packScript(t),
			filepath.Join(dir, "tier1.txt"),
			filepath.Join(dir, "tier2.txt"))
		cmd.Dir = dir
		return cmd.Run()
	}
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "a.go", "package a\n")
	writeAt(t, dir, ".gitignore", ".cache/\n")
	writeAt(t, dir, "tier1.txt", "t1\n")
	writeAt(t, dir, "tier2.txt", "t2\n")
	runGit(t, dir, "add", "-A")
	writeAt(t, dir, "a.go", "package a\n\n// edit\n")
	if err := run(t, dir); err == nil {
		t.Fatal("an unstaged edit must be refused")
	}
	runGit(t, dir, "add", "a.go")
	writeAt(t, dir, "z.go", "package z\n")
	if err := run(t, dir); err == nil {
		t.Fatal("an untracked file must be refused")
	}
}
