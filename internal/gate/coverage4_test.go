// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCacheNotFolder(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache", "x")
	r := &Report{}
	checkCache(dir, r, maxCacheBytes, maxCacheEntries)
	if r.OK() {
		t.Fatal("a cache file must fail")
	}
}

func TestReadBatchStartError(t *testing.T) {
	t.Setenv("PATH", "")
	idx := &Index{}
	if err := readBatch(t.TempDir(), []string{"x"}, []int{0},
		1, idx); err == nil {
		t.Fatal("a missing git must fail")
	}
}

func TestIsRuleDocSpec(t *testing.T) {
	if !IsRuleDoc("specs/00-gates.md") ||
		IsRuleDoc("docs/notes.md") {
		t.Fatal("rule-doc detection is wrong")
	}
}

func TestLineAtMore(t *testing.T) {
	b := []byte("a\nb")
	if lineAt(b, 0) != 1 || lineAt(b, 3) != 2 {
		t.Fatal("line numbers are wrong")
	}
}

func TestCheckSecretsURL(t *testing.T) {
	for _, s := range []string{
		"file://" + "/" + "home/bob",
		"file:///" + "C:" + "/" + "Users/bob",
	} {
		r := &Report{}
		CheckSecrets(Entry{Path: "x.md",
			Content: []byte(s)}, r)
		if r.OK() {
			t.Errorf("%q should fail", s)
		}
	}
}

func TestPruneCacheCap(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache/x", "x")
	checkCache(dir, &Report{}, maxCacheBytes, 0)
}

func TestCheckIndexFile(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "x"), []byte("x"),
		0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadIndex(dir); err != nil {
		t.Fatal(err)
	}
}
