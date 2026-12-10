// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestCachePrunesEmptyOldDirs covers TC-13 for folders: old files go,
// then the old folders they leave empty go, deepest first.
func TestCachePrunesEmptyOldDirs(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	old := time.Now().Add(-8 * 24 * time.Hour)
	deep := filepath.Join(cache, "a", "b")
	keep := filepath.Join(cache, "keep")
	fresh := filepath.Join(cache, "fresh")
	for _, d := range []string{deep, keep, fresh} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	oldFile := filepath.Join(deep, "old.bin")
	newFile := filepath.Join(keep, "new.bin")
	for _, f := range []string{oldFile, newFile} {
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{oldFile, deep,
		filepath.Join(cache, "a"), keep} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	checkCache(root, r, maxCacheBytes, maxCacheEntries)
	if !r.OK() {
		t.Fatalf("prune must pass: %+v", r.Findings)
	}
	if _, err := os.Stat(filepath.Join(cache, "a")); err == nil {
		t.Error("the empty old folders must be removed")
	}
	if _, err := os.Stat(newFile); err != nil {
		t.Error("an old folder with a new file must stay")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Error("a new empty folder must stay")
	}
	if _, err := os.Stat(cache); err != nil {
		t.Error("the cache root must stay")
	}
}

// TestCacheKeepsReadOnlyUnits covers E-38: an old read-only file (a Go
// module or toolchain file) is kept and counted, never half-pruned,
// and folders inside the Go caches are never removed.
func TestCacheKeepsReadOnlyUnits(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	mod := filepath.Join(cache, "go-mod", "x@v1")
	build := filepath.Join(cache, "go-build", "ab")
	for _, d := range []string{mod, build} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	ro := filepath.Join(mod, "a.go")
	if err := os.WriteFile(ro, []byte("package x\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(ro, 0o644) })
	old := time.Now().Add(-8 * 24 * time.Hour)
	for _, p := range []string{ro, mod, build} {
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	checkCache(root, r, maxCacheBytes, maxCacheEntries)
	if !r.OK() {
		t.Fatalf("prune must pass: %+v", r.Findings)
	}
	if _, err := os.Stat(ro); err != nil {
		t.Error("an old read-only file must be kept")
	}
	if _, err := os.Stat(build); err != nil {
		t.Error("an empty Go build-cache folder must be kept")
	}
}

func TestCacheCapMessage(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(cache, "big.bin")
	if err := os.WriteFile(f, make([]byte, 100), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	checkCache(root, r, 10, maxCacheEntries)
	if r.OK() || len(r.Findings) == 0 ||
		r.Findings[0].Rule != "cache is 100 bytes; limit is 10" {
		t.Fatalf("want the real cap in the message: %+v", r.Findings)
	}
}

// TestCacheKeepsGoModFiles: an old writable .ziphash in Go's module
// cache stays. Without it an offline (GOPROXY=off) build fails.
func TestCacheKeepsGoModFiles(t *testing.T) {
	root := t.TempDir()
	dl := filepath.Join(root, ".cache", "go-mod", "cache", "download",
		"x", "@v")
	if err := os.MkdirAll(dl, 0o755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dl, "v1.ziphash")
	if err := os.WriteFile(f, []byte("h1:x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(f, old, old); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	checkCache(root, r, maxCacheBytes, maxCacheEntries)
	if _, err := os.Stat(f); err != nil || !r.OK() {
		t.Fatalf("an old go-mod file must be kept: %v %+v", err,
			r.Findings)
	}
}

// TestCachePrunesPastTheCap: a new file over the cap sorts first; the
// walk still reaches and deletes the old file after it.
func TestCachePrunesPastTheCap(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	big := filepath.Join(cache, "a-new.bin")
	stale := filepath.Join(cache, "b-old.bin")
	if err := os.WriteFile(big, make([]byte, 100), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stale, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(stale, old, old); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	checkCache(root, r, 10, maxCacheEntries)
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("the old file must be pruned even past the cap")
	}
	if r.OK() {
		t.Error("the cap must still fail")
	}
}
