// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// mutIdxZero yields zero bytes forever, so large blob bodies need no
// input buffer.
type mutIdxZero struct{}

func (mutIdxZero) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// mutIdxBatch builds a fake cat-file --batch stream: one blob per size.
func mutIdxBatch(sizes []int64) (*bufio.Reader, []string) {
	var rs []io.Reader
	var shas []string
	for i, s := range sizes {
		sha := fmt.Sprintf("s%d", i)
		shas = append(shas, sha)
		rs = append(rs,
			strings.NewReader(fmt.Sprintf("%s blob %d\n", sha, s)),
			io.LimitReader(mutIdxZero{}, s),
			strings.NewReader("\n"))
	}
	return bufio.NewReader(io.MultiReader(rs...)), shas
}

func mutIdxBodies(paths []string, sizes []int64) (*Index, error) {
	r, shas := mutIdxBatch(sizes)
	idx := &Index{}
	pos := make([]int, len(paths))
	for i, p := range paths {
		idx.Entries = append(idx.Entries, Entry{Path: p})
		pos[i] = i
	}
	return idx, readBatchBodies(r, shas, pos, idx)
}

// mutIdxRepo makes a repository with one blob and returns its SHA.
func mutIdxRepo(t *testing.T, body string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	writeFile(t, filepath.Join(dir, "blob.txt"), body)
	out, err := git(dir, "hash-object", "-w", "--no-filters",
		"blob.txt")
	if err != nil {
		t.Fatal(err)
	}
	return dir, strings.TrimSpace(out)
}

// TC-57: a blob of zero bytes or exactly at the size cap is read.
func TestMutationIndexBodiesSizeEdges(t *testing.T) {
	idx, err := mutIdxBodies([]string{"a.go", "b.go"},
		[]int64{0, maxCodeBytes})
	if err != nil {
		t.Fatalf("edge sizes must pass: %v", err)
	}
	if len(idx.Entries[0].Content) != 0 ||
		len(idx.Entries[1].Content) != maxCodeBytes {
		t.Fatal("bad body lengths")
	}
	if _, err := mutIdxBodies([]string{"a.go"},
		[]int64{maxCodeBytes + 1}); err == nil {
		t.Fatal("a blob over the cap must fail")
	}
}

// TC-71: a batch of exactly the memory cap passes; one byte more fails.
func TestMutationIndexBodiesMemoryCap(t *testing.T) {
	p := []string{"a.md", "b.md", "c.md"}
	_, err := mutIdxBodies(p, []int64{maxDocBytes, maxDocBytes,
		maxLoadBytes - 2*maxDocBytes})
	if err != nil {
		t.Fatalf("a batch at the cap must pass: %v", err)
	}
	_, err = mutIdxBodies(p, []int64{maxDocBytes, maxDocBytes,
		maxLoadBytes - 2*maxDocBytes + 1})
	if err == nil || err.Error() != "blob batch is over the memory cap" {
		t.Fatalf("want memory cap error, got %v", err)
	}
}

// TC-57: contentBatch keeps a blob at the size cap, skips an empty one,
// and returns no chunk for nothing.
func TestMutationIndexContentBatchEdges(t *testing.T) {
	chunks, err := contentBatch(&Index{}, false)
	if err != nil || len(chunks) != 0 {
		t.Fatalf("empty index: %v %d", err, len(chunks))
	}
	idx := &Index{Entries: []Entry{
		{Path: "z.go", NewSHA: "z", Size: 0},
		{Path: "a.go", NewSHA: "a", Size: maxCodeBytes},
	}}
	chunks, err = contentBatch(idx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(chunks) != 1 || len(chunks[0].shas) != 1 ||
		chunks[0].shas[0] != "a" || chunks[0].pos[0] != 1 ||
		chunks[0].total != maxCodeBytes {
		t.Fatalf("bad chunks: %+v", chunks)
	}
}

// TC-71: the staged-content error names the real total.
func TestMutationIndexContentBatchMessage(t *testing.T) {
	idx := &Index{Entries: []Entry{
		{Path: "a.md", NewSHA: "a", Size: maxDocBytes},
		{Path: "b.md", NewSHA: "b", Size: maxDocBytes},
		{Path: "c.md", NewSHA: "c", Size: maxDocBytes},
	}}
	_, err := contentBatch(idx, false)
	want := fmt.Sprintf("staged content is %d bytes; limit is %d; "+
		"commit in smaller batches", 3*maxDocBytes, maxLoadBytes)
	if err == nil || err.Error() != want {
		t.Fatalf("got %v want %s", err, want)
	}
}

// TC-46: a full-tree load reads every chunk, not only the first.
func TestMutationIndexLoadContentsChunks(t *testing.T) {
	dir, sha := mutIdxRepo(t, "body\n")
	idx := &Index{}
	for _, p := range []string{"a.md", "b.md", "c.md"} {
		idx.Entries = append(idx.Entries, Entry{Path: p,
			NewMode: "100644", NewSHA: sha, Size: maxDocBytes})
	}
	if err := loadContents(dir, idx, true); err != nil {
		t.Fatal(err)
	}
	for _, e := range idx.Entries {
		if string(e.Content) != "body\n" {
			t.Fatalf("%s was not loaded: %q", e.Path, e.Content)
		}
	}
}

// TC-46: a negative size hint never shortens the git deadline.
func TestMutationIndexReadBatchNegativeHint(t *testing.T) {
	dir, sha := mutIdxRepo(t, "hint\n")
	idx := &Index{Entries: []Entry{{Path: "a.txt", NewSHA: sha}}}
	err := readBatch(dir, []string{sha}, []int{0},
		-(2<<20)*1000, idx)
	if err != nil {
		t.Fatalf("a negative hint must not fail: %v", err)
	}
	if string(idx.Entries[0].Content) != "hint\n" {
		t.Fatalf("bad content %q", idx.Entries[0].Content)
	}
}

// TC-71: a full tree of exactly the 512 MB cap is accepted.
func TestMutationIndexFullIndexAtCap(t *testing.T) {
	const size = 8000000
	dir, sha := mutIdxRepo(t, strings.Repeat("a", size))
	idx := &Index{Paths: map[string]bool{},
		Modes: map[string]string{}, SHAs: map[string]string{}}
	for i := 0; i < maxFullBytes/size; i++ {
		p := fmt.Sprintf("p%02d.go", i)
		idx.Paths[p] = true
		idx.Modes[p] = "100644"
		idx.SHAs[p] = sha
	}
	full, err := FullIndex(dir, idx)
	if err != nil {
		t.Fatalf("a tree at the cap must pass: %v", err)
	}
	if len(full.Entries) != maxFullBytes/size {
		t.Fatalf("got %d entries", len(full.Entries))
	}
	idx.Paths["extra.go"] = true
	idx.Modes["extra.go"] = "100644"
	idx.SHAs["extra.go"] = sha
	if _, err := FullIndex(dir, idx); err == nil {
		t.Fatal("a tree over the cap must fail")
	}
}

// TC-66: a tree with exactly the path limit is accepted.
func TestMutationIndexFillPathsAtLimit(t *testing.T) {
	idx := &Index{}
	rec := "100644 abc 0\ta.go\x00"
	if err := fillPaths(idx, rec, 1, 1); err != nil {
		t.Fatalf("a tree at the limit must pass: %v", err)
	}
	if idx.SHAs["a.go"] != "abc" || idx.Modes["a.go"] != "100644" {
		t.Fatalf("bad maps: %+v", idx)
	}
	if err := fillPaths(idx, rec+"100644 d 0\tb.go\x00", 1, 1); err == nil {
		t.Fatal("a tree over the limit must fail")
	}
}

// TC-60: exactly the staged-path limit is accepted.
func TestMutationIndexLoadIndexAtLimit(t *testing.T) {
	dir, sha := mutIdxRepo(t, "x\n")
	var b strings.Builder
	for i := 0; i < maxIndexEntries; i++ {
		fmt.Fprintf(&b, "100644 %s\td/f%05d.txt\n", sha, i)
	}
	if _, err := gitInput(dir, b.String(), "update-index",
		"--index-info"); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatalf("the limit must pass: %v", err)
	}
	if len(idx.Entries) != maxIndexEntries {
		t.Fatalf("got %d entries", len(idx.Entries))
	}
}

// TC-60: safeEnv drops GIT_DIR so git reads the real repository.
func TestMutationIndexSafeEnvDropsGitDir(t *testing.T) {
	t.Setenv("GIT_DIR", "elsewhere")
	for _, kv := range safeEnv() {
		if strings.HasPrefix(strings.ToUpper(kv), "GIT_DIR=") {
			t.Fatalf("GIT_DIR was kept: %q", kv)
		}
	}
}

// TC-64: a pushed tag may not move to another object.
func TestMutationIndexVerifyTagMove(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	err := verifyTag(t.TempDir(), "refs/tags/v1", a, b, nil)
	if err == nil || err.Error() != "tag moves are not allowed" {
		t.Fatalf("want tag move error, got %v", err)
	}
}

// TC-64: a chain of 16 nested tags is refused as too deep.
func TestMutationIndexTagChainDepth(t *testing.T) {
	dir, _ := mutIdxRepo(t, "c\n")
	runGit(t, dir, "add", "blob.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	prev := "HEAD"
	for i := 1; i <= 16; i++ {
		name := fmt.Sprintf("t%02d", i)
		runGit(t, dir, "-c", "advice.nestedTag=false", "tag", "-a",
			name, "-m", "tag", prev)
		prev = name
	}
	sha, err := git(dir, "rev-parse", "t16")
	if err != nil {
		t.Fatal(err)
	}
	err = scanTagChain(dir, strings.TrimSpace(sha), nil)
	if err == nil || err.Error() != "the tag chain is too deep" {
		t.Fatalf("want depth error, got %v", err)
	}
	sha, err = git(dir, "rev-parse", "t15")
	if err != nil {
		t.Fatal(err)
	}
	if err := scanTagChain(dir, strings.TrimSpace(sha), nil); err != nil {
		t.Fatalf("15 nested tags must pass: %v", err)
	}
}

// TC-64: an update push with no baseline still checks each commit.
func TestMutationIndexVerifyRangeNoBaseline(t *testing.T) {
	old := vaultOverride
	vaultOverride = t.TempDir()
	t.Cleanup(func() { vaultOverride = old })
	dir, _ := mutIdxRepo(t, "c\n")
	runGit(t, dir, "add", "blob.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	first, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "two")
	second, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	err = verifyRange(dir, strings.TrimSpace(second),
		strings.TrimSpace(first), nil)
	if err == nil || !strings.HasPrefix(err.Error(), "commit ") {
		t.Fatalf("want a per-commit error, got %v", err)
	}
}
