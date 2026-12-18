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
// cmd/lm-gate, the Tier evidence files, and two default specs.
func reviewPackRepo(t *testing.T) (string, string) {
	t.Helper()
	return reviewPackRepoWithSpecs(t, map[string]string{
		"specs/00-gates.md": "# Spec 00\n",
		"specs/01-other.md": "# Spec 01\n",
	})
}

// reviewPackRepoWithSpecs builds a staged repo with custom specs.
func reviewPackRepoWithSpecs(t *testing.T,
	specs map[string]string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "go.mod", "module a\n\ngo 1.27\n")
	writeAt(t, dir, "a.go", "package a\n")
	for rel, body := range specs {
		writeAt(t, dir, rel, body)
	}
	writeAt(t, dir, ".gitignore", ".cache/\n")
	writeAt(t, dir, "tier1.txt", "Mechanical checks passed.\n")
	writeAt(t, dir, "tier2.txt", "Tier 2 passed.\n")
	writeAt(t, dir, "cmd/lm-gate/main.go", stubGateMain)
	runGit(t, dir, "add", "-A")
	return dir, strings.TrimSpace(gitOut(t, dir, "write-tree"))
}

// runPack builds the pack in dir and fails the test if it cannot.
func runPack(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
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

// checkPackFiles asserts that every expected pack file exists.
func checkPackFiles(t *testing.T, pack string) {
	t.Helper()
	for _, p := range []string{"tree.txt", "review-tree.txt",
		"needed-skills.txt", "needed-paths.txt", "diff.patch",
		"index.txt", "specs-files.txt", "tier1.txt", "tier2.txt",
		"findings.md", "files/go.mod", "files/a.go",
		"files/specs/00-gates.md", "files/specs/01-other.md"} {
		if _, err := os.Stat(filepath.Join(pack, p)); err != nil {
			t.Errorf("the pack lacks %s: %v", p, err)
		}
	}
}

// packRead returns one pack file as text, or fails the test.
func packRead(t *testing.T, pack, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(pack, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(data)
}

// checkPackIndexSpecs checks the index, the specs list, and the
// extracted spec files.
func checkPackIndexSpecs(t *testing.T, pack string) {
	t.Helper()
	index := packRead(t, pack, "index.txt")
	for _, want := range []string{"100644", "a.go", "specs/00-gates.md",
		"specs/01-other.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("index.txt lacks %s", want)
		}
	}
	if got := packRead(t, pack, "specs-files.txt"); got !=
		"specs/00-gates.md\nspecs/01-other.md\n" {
		t.Errorf("specs-files.txt = %q", got)
	}
	if got := strings.TrimSpace(packRead(t, pack, "files/a.go")); got !=
		"package a" {
		t.Errorf("files/a.go = %q", got)
	}
	if got := strings.TrimSpace(packRead(t, pack,
		"files/specs/00-gates.md")); got != "# Spec 00" {
		t.Errorf("files/specs/00-gates.md = %q", got)
	}
	if got := strings.TrimSpace(packRead(t, pack,
		"files/specs/01-other.md")); got != "# Spec 01" {
		t.Errorf("files/specs/01-other.md = %q", got)
	}
}

// TC-268, REQ-00-164: the review pack holds the tree, the receipt
// tree, the files, the diff, the index, every spec, both Tier evidence
// files, and the findings table.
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
	checkPackFiles(t, pack)
	if got := packRead(t, pack, "tree.txt"); strings.TrimSpace(got) != tree {
		t.Fatalf("tree.txt = %q, want %q", got, tree)
	}
	receipt := packRead(t, pack, "review-tree.txt")
	if strings.TrimSpace(receipt) != stubToken {
		t.Fatalf("review-tree.txt = %q", receipt)
	}
	if strings.TrimSpace(receipt) == tree {
		t.Fatal("the receipt tree must differ from the Git tree")
	}
	if got := packRead(t, pack, "needed-skills.txt"); strings.TrimSpace(got) !=
		"stub-needed-skills" {
		t.Fatalf("needed-skills.txt = %q", got)
	}
	if got := packRead(t, pack, "needed-paths.txt"); strings.TrimSpace(got) !=
		"stub-needed-paths" {
		t.Fatalf("needed-paths.txt = %q", got)
	}
	if got := packRead(t, pack, "findings.md"); got != body {
		t.Fatalf("findings.md = %q", got)
	}
	if diff := packRead(t, pack, "diff.patch"); !strings.Contains(diff, "a.go") {
		t.Fatal("diff.patch misses the staged file")
	}
	checkPackIndexSpecs(t, pack)
}

// A second run on the same tree is refused, so one tree has one pack.
func TestReviewPackRefusesExisting(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	runPack(t, dir)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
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
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"))
	if err := cmd.Run(); err == nil {
		t.Fatal("a missing argument must fail")
	}
	cmd = exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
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
		cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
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

// assertNoPackDirs checks that .cache holds neither a published nor a
// staged review-pack folder.
func assertNoPackDirs(t *testing.T, label, dir string) {
	t.Helper()
	cacheDir := filepath.Join(dir, ".cache")
	assertNoGlobMatches(t, label+" pack", cacheDir, "review-pack-*")
	assertNoGlobMatches(t, label+" stage", cacheDir, ".review-pack-*")
}

func testReviewPackMissingTier(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, t1, t2 string
	}{
		{"missing-tier1", "no-tier1.txt", "tier2.txt"},
		{"missing-tier2", "tier1.txt", "no-tier2.txt"},
	}
	script := repoScript(t, "review-pack.sh")
	for _, tc := range cases {
		dir, _ := reviewPackRepo(t)
		cacheDir := filepath.Join(dir, ".cache")
		if err := os.MkdirAll(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(gitBash(t), script, tc.t1, tc.t2)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Fatalf("%s must fail, got ok: %s", tc.name, out)
		}
		assertNoPackDirs(t, tc.name, dir)
	}
}

func testReviewPackFailingGo(t *testing.T) {
	t.Parallel()
	dir, _ := reviewPackRepo(t)
	cacheDir := filepath.Join(dir, ".cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	binDir := filepath.Join(t.TempDir(), "bin")
	writeExec(t, filepath.Join(binDir, "go"),
		"#!/bin/bash\nexit 1\n")
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("failing go must fail, got ok: %s", out)
	}
	assertNoPackDirs(t, "failing-go", dir)
	runPack(t, dir)
	_ = packDirs(t, dir)
}

func testReviewPackSignals(t *testing.T) {
	t.Parallel()
	script := repoScript(t, "review-pack.sh")
	args := []string{"tier1.txt", "tier2.txt"}
	for _, c := range signalExitCases {
		dir, _ := reviewPackRepo(t)
		cacheDir := filepath.Join(dir, ".cache")
		if err := os.MkdirAll(cacheDir, 0o755); err != nil {
			t.Fatal(err)
		}
		parent := t.TempDir()
		ready := filepath.Join(parent, "ready-"+c.sig)
		env := []string{
			fakeSleepBin(t, parent, "go"),
			"READY=" + filepath.ToSlash(ready),
		}
		out, code := runSignalDriver(
			t, dir, script, c.sig, ready, "", args, env,
		)
		if code != c.want {
			t.Fatalf("review-pack %s exit=%d, want %d; out=%s",
				c.sig, code, c.want, out)
		}
		assertNoPackDirs(t, "review-pack "+c.sig, dir)
	}
}

// TC-181, REQ-00-120: a missing Tier file, a failing lm-gate run, or an
// INT/TERM/HUP signal fails closed and leaves no review-pack folder.
func TestReviewPackPartialFailureAndSignalCleanup(t *testing.T) {
	t.Parallel()
	t.Run("missing-tier", testReviewPackMissingTier)
	t.Run("failing-go", testReviewPackFailingGo)
	t.Run("signals", testReviewPackSignals)
}

// Existing regular file at the target pack path is refused without
// overwriting it or leaving a staging folder behind.
func TestReviewPackRefusesExistingFile(t *testing.T) {
	t.Parallel()
	dir, tree := reviewPackRepo(t)
	cacheDir := filepath.Join(dir, ".cache")
	packName := "review-pack-" + tree[:8]
	sentinel := "existing-regular-file\n"
	writeAt(t, cacheDir, packName, sentinel)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("existing file must fail, got ok: %s", out)
	}
	assertNoGlobMatches(t, "existing-file stage", cacheDir, ".review-pack-*")
	got, err := os.ReadFile(filepath.Join(cacheDir, packName))
	if err != nil || string(got) != sentinel {
		t.Fatalf("existing file = %q (%v), want %q", got, err, sentinel)
	}
}

// TC-181, REQ-00-120: a dangling link at the target pack path is refused
// without removing it or leaving a staging folder behind.
func TestReviewPackRefusesDanglingLink(t *testing.T) {
	t.Parallel()
	dir, tree := reviewPackRepo(t)
	cacheDir := filepath.Join(dir, ".cache")
	target := filepath.Join(t.TempDir(), "gone")
	for _, p := range []string{cacheDir, target} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(cacheDir, "review-pack-"+tree[:8])
	makeDirLink(t, link, target)
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err == nil || !strings.Contains(string(out), "already exists") {
		t.Fatalf("dangling link must fail: %v: %s", err, out)
	}
	assertNoGlobMatches(t, "dangling-link stage", cacheDir, ".review-pack-*")
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("dangling link missing: %v", err)
	}
}

// Concurrent creation of the target pack directory during lm-gate
// fails closed without nesting the stage folder or clobbering files.
func TestReviewPackConcurrentCreateRace(t *testing.T) {
	t.Parallel()
	dir, tree := reviewPackRepo(t)
	cacheDir := filepath.Join(dir, ".cache")
	packName := "review-pack-" + tree[:8]
	packDir := filepath.Join(cacheDir, packName)
	sentinel := "keep-existing\n"
	binDir := filepath.Join(t.TempDir(), "bin")
	fakeGo := "#!/bin/bash\n" +
		"set -euo pipefail\n" +
		"mkdir -p .cache/" + packName + "\n" +
		"printf 'keep-existing\\n' > .cache/" + packName +
		"/existing.txt\n" +
		"printf 'stub\\n'\n"
	writeExec(t, filepath.Join(binDir, "go"), fakeGo)
	cmd := exec.Command(gitBash(t), repoScript(t, "review-pack.sh"),
		"tier1.txt", "tier2.txt")
	cmd.Dir = dir
	cmd.Env = append(heavyFreeEnv(),
		"PATH="+binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("concurrent race must fail, got ok: %s", out)
	}
	assertNoGlobMatches(t, "race stage", cacheDir, ".review-pack-*")
	assertNoGlobMatches(t, "race nested", packDir, ".review-pack-*")
	got, err := os.ReadFile(filepath.Join(packDir, "existing.txt"))
	if err != nil || string(got) != sentinel {
		t.Fatalf("existing.txt = %q (%v), want %q", got, err, sentinel)
	}
}
