// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadIndexUnmerged(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "checkout", "-q", "-b", "main")
	writeAt(t, dir, "a.txt", "base\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "base")
	runGit(t, dir, "checkout", "-q", "-b", "other")
	writeAt(t, dir, "a.txt", "other\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "other")
	runGit(t, dir, "checkout", "-q", "main")
	writeAt(t, dir, "a.txt", "main\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "main")
	_ = exec.Command("git", "-C", dir, "merge", "other").Run()
	if _, err := LoadIndex(dir); err == nil {
		t.Fatal("an unmerged index must fail")
	}
}

func TestContentBatchCap(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{
		{Path: "a.md", Size: 50000000, NewSHA: "a"},
		{Path: "b.md", Size: 50000000, NewSHA: "b"},
		{Path: "c.md", Size: 50000000, NewSHA: "c"},
	}}
	if _, err := contentBatch(idx, false); err == nil {
		t.Fatal("the total cap must fail")
	}
	if err := loadContents(t.TempDir(), idx, false); err == nil {
		t.Fatal("loadContents must fail at the cap")
	}
}

func TestVerifyPushBadTag(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 deadbeef refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a bad tag must fail")
	}
}

func TestVerifyMissingSkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	copyIdx := &Index{
		Paths: idx.Paths,
		Modes: idx.Modes,
		SHAs:  map[string]string{},
	}
	for k, v := range idx.SHAs {
		copyIdx.SHAs[k] = v
	}
	delete(copyIdx.SHAs, skillFile("code-review"))
	if err := Verify(dir, copyIdx); err == nil {
		t.Fatal("a missing skill file must fail")
	}
}

func TestCheckDenyListEmptyBinary(t *testing.T) {
	t.Parallel()
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckDenyList(Entry{Path: "x.png"}, m, r)
	if !r.OK() {
		t.Fatal("an empty binary path should pass")
	}
}

func TestCheckLicenseLateHeader(t *testing.T) {
	t.Parallel()
	body := "package x\n\n\n\n\n" +
		"// SPDX-License-Identifier: Apache-2.0\n"
	r := &Report{}
	CheckLicense(Entry{Path: "x.go", Content: []byte(body)}, r)
	if r.OK() {
		t.Fatal("a header after line 5 must fail")
	}
}

func TestFakeGitErrors(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := LoadIndex(t.TempDir()); err == nil {
		t.Fatal("a fake diff must fail")
	}
	if _, err := LoadTree(t.TempDir(), "HEAD"); err == nil {
		t.Fatal("a fake tree must fail")
	}
	t.Setenv("FAKE_GIT_MODE", "badcheck")
	idx := &Index{Entries: []Entry{{Path: "x", NewSHA: "deadbeef"}}}
	if err := loadSizes(t.TempDir(), idx); err == nil {
		t.Fatal("a non-blob size must fail")
	}
}

func TestReadKeyMissing(t *testing.T) {
	useVault(t, t.TempDir())
	if _, err := readKey("/repo"); err == nil {
		t.Fatal("a missing key must fail")
	}
	writeAt(t, vaultPath("/repo"), "policy/gate.key", "k")
	if _, err := readKey("/repo"); err == nil {
		t.Fatal("a short key must fail")
	}
}

func TestWriteReceiptFileError(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, vaultPath(dir), "receipts", "file")
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err == nil {
		t.Fatal("a receipts file must fail")
	}
}

func TestCheckGateFilesFake(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	r := &Report{}
	CheckGateFiles(t.TempDir(), r)
	if r.OK() {
		t.Fatal("a fake gate listing must fail")
	}
}

func TestBlobAtFake(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	idx := &Index{SHAs: map[string]string{"x": "deadbeef"}}
	if _, err := blobAt(dir, idx, "x"); err == nil {
		t.Fatal("a bad blob must fail")
	}
}

func TestCheckAttributesFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gitattributes"),
		[]byte("* text=auto eol=lf\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAttributes(dir, &Index{}, r)
	if !r.OK() {
		t.Fatalf("disk attributes failed: %v", r.Findings)
	}
}
