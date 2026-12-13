// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckCICleanCheckout(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "commit", "-q", "-m", "fixture")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 0 {
		t.Fatalf("the fixture index is not clean: %d entries",
			len(idx.Entries))
	}
	r := &Report{}
	CheckCI(dir, idx, r)
	if !r.OK() {
		t.Fatalf("clean CI checkout failed: %v", r.Findings)
	}
}

func TestSignFull(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"wave1"},
		Issues: []int{1},
		Skills: skillRecords(t, dir, idx),
	}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	path := writeAt(t, dir, "reviews.json", string(data))
	if err := Sign(dir, idx, path); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err != nil {
		t.Fatal(err)
	}
}

func TestSignNeedsWaves(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author",
		Skills: skillRecords(t, dir, idx)}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	path := writeAt(t, dir, "reviews.json", string(data))
	if err := Sign(dir, idx, path); err == nil {
		t.Fatal("a receipt without waves must fail")
	}
}

func TestCheckWorkflows(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	sha := strings.Repeat("a", 40)
	good := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: actions/checkout@" + sha + "\n"
	writeAt(t, dir, ".github/workflows/good.yml", good)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckWorkflows(dir, idx, r)
	if !r.OK() {
		t.Fatalf("good workflow failed: %v", r.Findings)
	}
	bad := strings.Replace(good, "on: push", "on: pull_request_target", 1)
	writeAt(t, dir, ".github/workflows/bad.yml", bad)
	runGit(t, dir, "add", "-A")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckWorkflows(dir, idx, r)
	if r.OK() {
		t.Fatal("pull_request_target must fail")
	}
}

func TestReplaceRef(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	writeAt(t, dir, "bad.txt", token)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "bad")
	bad := strings.TrimSpace(gitOrFail(t, dir, "rev-parse",
		"HEAD:bad.txt"))
	writeAt(t, dir, "clean.txt", "clean\n")
	clean := strings.TrimSpace(gitOrFail(t, dir, "hash-object",
		"-w", "clean.txt"))
	runGit(t, dir, "replace", bad, clean)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	full, err := FullIndex(dir, idx)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range full.Entries {
		if e.Path == "bad.txt" &&
			strings.Contains(string(e.Content), token) {
			return
		}
	}
	t.Fatal("a replace ref hid the real blob")
}

func TestCommitMessageToken(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "token "+token)
	tree, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"wave1"},
		Skills: skillRecords(t, dir, tree),
	}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", 40)
	input := "refs/heads/main " + head +
		" refs/heads/main " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a token in a commit message must fail")
	}
}

func TestRemoteRefMismatch(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", 40)
	input := "refs/heads/main " + head +
		" refs/heads/evil " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a remote ref mismatch must fail")
	}
}

func TestSignRefusesBadTree(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "commit", "-q", "-m", "fixture")
	writeAt(t, dir, "bad.go",
		"// SPDX-License-Identifier: Apache-2.0\n"+
			"package gate\n"+strings.Repeat("x", 100)+"\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "bad")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 0 {
		t.Fatal("the index should be clean")
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"wave1"},
		Skills: skillRecords(t, dir, idx),
	}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	path := writeAt(t, dir, "reviews.json", string(data))
	if err := Sign(dir, idx, path); err == nil {
		t.Fatal("a clean index with a bad committed tree must fail")
	}
}

func TestForcePushRejected(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse",
		"HEAD~1"))
	input := "refs/heads/main " + base +
		" refs/heads/main " + head + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a backward force-push must fail")
	}
}

func TestTagMoveRejected(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse",
		"HEAD~1"))
	input := "refs/tags/v1 " + tag +
		" refs/tags/v1 " + base + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a tag move must fail")
	}
}

func TestBaselineMissing(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	if err := os.Remove(filepath.Join(vaultPath(dir), "policy",
		"receipt-baseline.txt")); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", 40)
	input := "refs/heads/main " + head +
		" refs/heads/main " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a missing baseline must fail")
	}
}

func TestFullTwoSpecs(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "commit", "-q", "-m", "fixture")
	writeAt(t, dir, "specs/01-arch.md", goodSpec)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckCI(dir, idx, r)
	if !r.OK() {
		t.Fatalf("a full tree with two specs failed: %v",
			r.Findings)
	}
}
