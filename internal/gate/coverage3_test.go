// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReceiptError(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, vaultPath(dir), "receipts", "not a folder")
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err == nil {
		t.Fatal("a receipts file must fail")
	}
}

func TestPeeledError(t *testing.T) {
	t.Parallel()
	if _, err := peeled(t.TempDir(), "nope"); err == nil {
		t.Fatal("a bad ref must fail")
	}
}

func TestScanCommitError(t *testing.T) {
	t.Parallel()
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	if err := scanCommit(t.TempDir(), "nope", m); err == nil {
		t.Fatal("a bad commit must fail")
	}
}

func TestScanTagError(t *testing.T) {
	t.Parallel()
	m, err := newDenyMatcher([]string{"private.example"})
	if err != nil {
		t.Fatal(err)
	}
	if err := scanTag(t.TempDir(), "nope", m); err == nil {
		t.Fatal("a bad tag must fail")
	}
}

func TestBlobHashMissing(t *testing.T) {
	t.Parallel()
	if _, err := blobHash(t.TempDir(), &Index{}, "x"); err == nil {
		t.Fatal("a missing blob must fail")
	}
}

func TestCheckGateFilesNotRepo(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckGateFiles(t.TempDir(), r)
	if r.OK() {
		t.Fatal("a non-repository must fail")
	}
}

func TestVerifyInvalidJSON(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := receiptPath(dir, TreeHash(idx))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("invalid JSON must fail")
	}
}

func TestAllZero(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"": true, "000": true, "001": false, "abc": false,
	}
	for s, want := range cases {
		if got := allZero(s); got != want {
			t.Errorf("%q: got %v", s, got)
		}
	}
}

func TestCheckAttributesDeleted(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".gitattributes", "* text=auto eol=lf\n")
	idx := &Index{Entries: []Entry{{
		Path: ".gitattributes", Deleted: true,
	}}}
	r := &Report{}
	CheckAttributes(dir, idx, r)
	if !r.OK() {
		t.Fatalf("a deleted entry should use disk: %v", r.Findings)
	}
}

func TestVerifyPushDenyMessage(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "private.example")
	tree, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", 40)
	input := "refs/heads/main " + head +
		" refs/heads/main " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a deny-list name in a message must fail")
	}
}

func TestLoadIndexNoHead(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "x.txt", "x\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 1 || idx.Entries[0].Status != "A" {
		t.Fatalf("bad add entry: %+v", idx.Entries)
	}
}

func TestCheckAttributesBadJSON(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	idx := &Index{Entries: []Entry{{
		Path:    ".gitattributes",
		Content: []byte("* text=auto eol=lf\n* -text\n"),
	}}}
	r := &Report{}
	CheckAttributes(dir, idx, r)
	if r.OK() {
		t.Fatal("a later -text must fail")
	}
}

func TestReviewJSONRoundTrip(t *testing.T) {
	t.Parallel()
	rev := Reviews{Author: "a", Waves: []string{"w"},
		Issues: []int{1}, Skills: fakeSkills()}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	var got Reviews
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Waves[0] != "w" || got.Issues[0] != 1 ||
		len(got.Skills) != len(allSkills()) {
		t.Fatalf("bad round trip: %+v", got)
	}
}
