// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadBatchBinaryTruncate(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GIT_MODE", "bigbin")
	idx := &Index{Entries: []Entry{{Path: "x.png", Binary: true}}}
	if err := readBatch(t.TempDir(), []string{"deadbeef"},
		[]int{0}, 0, idx); err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries[0].Content) != maxCodeBytes {
		t.Fatalf("binary scan cap: %d", len(idx.Entries[0].Content))
	}
}

func TestTagOnBaseline(t *testing.T) {
	dir, _ := attackRepo(t)
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("a baseline tag must pass: %v", err)
	}
}

func TestCachePrunesOldFile(t *testing.T) {
	dir := t.TempDir()
	p := writeAt(t, dir, ".cache/old", "x")
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(p, old, old); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	checkCache(dir, r, maxCacheBytes, maxCacheEntries)
	if !r.OK() {
		t.Fatalf("pruning failed: %v", r.Findings)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Fatal("the old file was not pruned")
	}
}

func TestUsesValueEdges(t *testing.T) {
	if _, ok := usesValue(`"uses": a@b`); !ok {
		t.Fatal("a quoted uses key must be detected")
	}
	if _, ok := usesValue("name: x"); ok {
		t.Fatal("a normal key is not uses")
	}
	if _, ok := usesValue("uses only"); ok {
		t.Fatal("a missing colon is not uses")
	}
	if got := stripYAMLComment("'# not a comment'"); got != "'# not a comment'" {
		t.Fatalf("single quote: %q", got)
	}
	if got := stripYAMLComment("no comment"); got != "no comment" {
		t.Fatalf("plain: %q", got)
	}
}

func TestFakeReadBatchOrderAndSize(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	for _, mode := range []string{"badorder", "hugeblob"} {
		t.Setenv("FAKE_GIT_MODE", mode)
		idx := &Index{Entries: []Entry{{Path: "x"}}}
		if err := readBatch(t.TempDir(), []string{"deadbeef"},
			[]int{0}, 0, idx); err == nil {
			t.Errorf("%s must fail", mode)
		}
	}
}

func TestFullIndexBadSize(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GIT_MODE", "badcheck")
	idx := &Index{
		Paths: map[string]bool{"x": true},
		SHAs:  map[string]string{"x": "deadbeef"},
		Modes: map[string]string{"x": "100644"},
	}
	if _, err := FullIndex(t.TempDir(), idx); err == nil {
		t.Fatal("a bad blob size must fail")
	}
}

func TestLoadIndexBadRaw(t *testing.T) {
	bin := buildFakeGit(t)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_GIT_MODE", "good")
	if _, err := LoadIndex(t.TempDir()); err == nil {
		t.Fatal("bad raw output must fail")
	}
}

func TestCheckGateFilesUntracked(t *testing.T) {
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/new.go",
		"// SPDX-License-Identifier: Apache-2.0\npackage gate\n")
	r := &Report{}
	CheckGateFiles(dir, r)
	if r.OK() {
		t.Fatal("an untracked gate file must fail")
	}
}

func TestBadPathLong(t *testing.T) {
	if !badPath(strings.Repeat("a", 241)) {
		t.Fatal("a long path must fail")
	}
	if badPath("a/b.md") {
		t.Fatal("a normal path must pass")
	}
}

func TestScanTextMissingVault(t *testing.T) {
	vaultOverride = t.TempDir()
	t.Cleanup(func() { vaultOverride = "" })
	if err := ScanText(t.TempDir(), "clean"); err == nil {
		t.Fatal("a missing deny-list must fail")
	}
}

func TestScanTagChainBad(t *testing.T) {
	dir, _ := attackRepo(t)
	m, err := loadDeny(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := scanTagChain(dir, "deadbeef", m); err == nil {
		t.Fatal("a bad tag object must fail")
	}
}

func TestTagNoMain(t *testing.T) {
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "-d", "refs/remotes/origin/main")
	runGit(t, dir, "update-ref", "-d", "refs/heads/main")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a tag without main must fail")
	}
}

func TestTagChainNested(t *testing.T) {
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "refs/heads/main", "HEAD")
	runGit(t, dir, "tag", "-a", "v1", "-m", "inner")
	runGit(t, dir, "tag", "-a", "v2", "-m", "outer", "v1")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v2"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v2 " + tag + " refs/tags/v2 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("a nested tag failed: %v", err)
	}
}

func TestContentBatchFullChunks(t *testing.T) {
	idx := &Index{Entries: []Entry{
		{Path: "a.md", Size: 50_000_000, NewSHA: "a"},
		{Path: "b.md", Size: 50_000_000, NewSHA: "b"},
		{Path: "c.md", Size: 50_000_000, NewSHA: "c"},
	}}
	chunks, err := contentBatch(idx, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 2 || len(chunks[0].shas) != 2 {
		t.Fatalf("full chunks: %+v", chunks)
	}
}

func TestSignTwoSpecs(t *testing.T) {
	dir := buildFixture(t)
	writeAt(t, dir, "specs/01-arch.md", goodSpec)
	writeAt(t, dir, "specs/02-more.md", goodSpec)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	p := writeAt(t, t.TempDir(), "reviews.json", string(data))
	if err := Sign(dir, idx, p); err == nil {
		t.Fatal("two new specs must fail signing")
	}
}

func TestVerifyPushMissingDeny(t *testing.T) {
	dir, _ := attackRepo(t)
	if err := os.Remove(filepath.Join(vaultOverride, "policy",
		"denylist.txt")); err != nil {
		t.Fatal(err)
	}
	if err := VerifyPush(dir, strings.NewReader("")); err == nil {
		t.Fatal("a missing deny-list must fail")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, os.ErrClosed
}

func TestVerifyPushReadError(t *testing.T) {
	dir, _ := attackRepo(t)
	if err := VerifyPush(dir, errReader{}); err == nil {
		t.Fatal("a read error must fail")
	}
}

func TestCheckNameNoExt(t *testing.T) {
	r := &Report{}
	CheckName(Entry{Path: "no-extension"}, r)
	if r.OK() {
		t.Fatal("an extensionless file must fail")
	}
}

func TestLicenseBlobError(t *testing.T) {
	idx := &Index{SHAs: map[string]string{"LICENSE": "deadbeef"}}
	r := &Report{}
	CheckLicenseFile(idx, t.TempDir(), r)
	if r.OK() {
		t.Fatal("an unreadable LICENSE blob must fail")
	}
}

func TestTagToBlob(t *testing.T) {
	dir, _ := attackRepo(t)
	blob := strings.TrimSpace(gitOrFail(t, dir, "hash-object",
		"-w", "--stdin"))
	runGit(t, dir, "update-ref", "refs/tags/v1", blob)
	input := "refs/tags/v1 " + blob +
		" refs/tags/v1 " + strings.Repeat("0", 40) + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a tag to a blob must fail")
	}
}
func TestWorkflowYAMLHardening(t *testing.T) {
	sha := strings.Repeat("a", 40)
	head := "name: x\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	bad := []string{
		"name: x\non: >-\n  pull_request_target\n" + head,
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: >-\n      self-hosted\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"name: x\non: pull_request\n" +
			"permissions:\n  contents: read\n" +
			"  issues: \"wr\\u0069te\"\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"name: x\non: \"pull\\u005frequest\"\n" +
			"permissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"name: x\non: pull_request\n" +
			"permissions:\n  contents: read\n  issues:\n    write\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"name: x\non: pull_request\n" +
			"jobs:\n  x:\n    &a permissions:\n      contents: write\n" +
			"    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - &a uses: actions/checkout@v4\n",
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - !!str uses: actions/checkout@v4\n",
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("hardened workflow passed: %q", body)
		}
	}
}

func TestBlockHeaderStrict(t *testing.T) {
	for _, bad := range []string{
		"run: >--", "run: >-2-", "run: |23", "run: |2+2",
	} {
		if blockHeader(bad) {
			t.Errorf("%q must not be a block header", bad)
		}
	}
	for _, good := range []string{
		"run: |", "run: |-", "run: |+", "run: |2", "run: |2-",
		"run: >", "run: >-", "run: >+",
	} {
		if !blockHeader(good) {
			t.Errorf("%q must be a block header", good)
		}
	}
}

func TestBlockSecretSpacing(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - run: |\n          echo ${{ secrets . TOKEN }}\n" +
		"      - uses: a@" + sha + "\n"
	if workflowOK(body) {
		t.Fatal("a spaced secrets expression in a block must fail")
	}
}

type zeroReader struct{ left int64 }

func (z *zeroReader) Read(p []byte) (int, error) {
	if z.left <= 0 {
		return 0, io.EOF
	}
	if int64(len(p)) > z.left {
		p = p[:z.left]
	}
	for i := range p {
		p[i] = 'a'
	}
	z.left -= int64(len(p))
	return len(p), nil
}

func TestReadBatchBodiesCap(t *testing.T) {
	const size = 50_000_000
	stream := io.MultiReader(
		strings.NewReader("a blob 50000000\n"),
		io.LimitReader(&zeroReader{left: size}, size),
		strings.NewReader("\nb blob 50000000\n"),
		io.LimitReader(&zeroReader{left: size}, size),
		strings.NewReader("\nc blob 50000000\n"),
	)
	idx := &Index{Entries: []Entry{
		{Path: "a.md"}, {Path: "b.md"}, {Path: "c.md"},
	}}
	err := readBatchBodies(bufio.NewReader(stream),
		[]string{"a", "b", "c"}, []int{0, 1, 2}, idx)
	if err == nil {
		t.Fatal("the 128 MB cap must fail")
	}
}
