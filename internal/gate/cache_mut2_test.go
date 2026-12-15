// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// fakeInfo is a fixed fs.FileInfo for noteDir tests.
type fakeInfo struct {
	mode fs.FileMode
	mod  time.Time
}

func (f fakeInfo) Name() string       { return "d" }
func (f fakeInfo) Size() int64        { return 0 }
func (f fakeInfo) Mode() fs.FileMode  { return f.mode }
func (f fakeInfo) ModTime() time.Time { return f.mod }
func (f fakeInfo) IsDir() bool        { return true }
func (f fakeInfo) Sys() any           { return nil }

// fakeDir is a fs.DirEntry whose Info result is fixed.
type fakeDir struct {
	info fs.FileInfo
	err  error
}

func (f fakeDir) Name() string               { return "d" }
func (f fakeDir) IsDir() bool                { return true }
func (f fakeDir) Type() fs.FileMode          { return fs.ModeDir }
func (f fakeDir) Info() (fs.FileInfo, error) { return f.info, f.err }

func TestCacheMut2Values(t *testing.T) {
	if cacheLockAge != 2*time.Hour {
		t.Fatalf("cacheLockAge = %v", cacheLockAge)
	}
	want := "delete the whole ./.cache folder (safe; the next " +
		"build is slower)"
	if cacheFix != want {
		t.Fatalf("cacheFix = %q", cacheFix)
	}
}

func writeLock(t *testing.T, dir string, mod time.Time) {
	t.Helper()
	p := filepath.Join(dir, ".prune.lock")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
}

func TestCacheMut2LockExactAge(t *testing.T) {
	dir := t.TempDir()
	mod := time.Unix(1_700_000_000, 0)
	writeLock(t, dir, mod)
	if !hasPruneLock(dir, mod.Add(2*time.Hour)) {
		t.Fatal("a lock exactly 2 hours old must still count")
	}
	if hasPruneLock(dir, mod.Add(2*time.Hour+time.Second)) {
		t.Fatal("a lock 2 hours 1 second old must not count")
	}
}

func TestCacheMut2LockInFuture(t *testing.T) {
	dir := t.TempDir()
	mod := time.Unix(1_700_000_000, 0)
	writeLock(t, dir, mod)
	if hasPruneLock(dir, mod.Add(-3*time.Hour)) {
		t.Fatal("a lock 3 hours in the future must not count")
	}
	if !hasPruneLock(dir, mod.Add(-time.Hour)) {
		t.Fatal("a lock 1 hour in the future must count")
	}
}

func TestCacheMut2ZeroWarnNoWarning(t *testing.T) {
	r := &Report{}
	c := &cacheScan{r: r, total: 10}
	c.checkCaps(100, 0, 5)
	if len(r.Warnings) != 0 || len(r.Findings) != 0 {
		t.Fatalf("warn=%v fail=%v", r.Warnings, r.Findings)
	}
	c.checkCaps(100, 9, 5)
	if len(r.Warnings) != 1 {
		t.Fatalf("want 1 warning, got %v", r.Warnings)
	}
}

func TestCacheMut2OwnedByGoPrefixOnly(t *testing.T) {
	root := t.TempDir()
	c := newCacheScan(&Report{}, root, 10, time.Now())
	if !c.ownedByGo(c.goPrefixes[0]) {
		t.Fatalf("%q must count as Go-owned", c.goPrefixes[0])
	}
	if c.ownedByGo(filepath.Join(root, "go-buildx")) {
		t.Fatal("go-buildx must not count as Go-owned")
	}
}

func TestCacheMut2Siblings(t *testing.T) {
	root := t.TempDir()
	bo := filepath.Join(root, "buck-out")
	if err := os.MkdirAll(filepath.Join(bo, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(bo, "sub", "f.bin")
	if err := os.WriteFile(f, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	c := newCacheScan(r, filepath.Join(root, ".cache"), 100, time.Now())
	c.walkSiblings(root)
	if len(r.Findings) != 0 {
		t.Fatalf("unexpected findings %v", r.Findings)
	}
	// buck-out, buck-out/sub, and f.bin; ui/node_modules is absent.
	if c.entries != 3 || c.total != 5 {
		t.Fatalf("entries=%d total=%d", c.entries, c.total)
	}
}

func TestCacheMut2UnitEntriesCounted(t *testing.T) {
	root := t.TempDir()
	unit := filepath.Join(root, ".cache", "unit1")
	if err := os.MkdirAll(unit, 0o755); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(unit, "a.bin")
	if err := os.WriteFile(f, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(root, ".cache")
	r := &Report{}
	c := newCacheScan(r, p, 100, time.Now())
	if err := filepath.WalkDir(p, c.visit); err != nil {
		t.Fatal(err)
	}
	// .cache itself, then unit1 and a.bin (fresh, so the unit stays).
	if c.entries != 3 || c.total != 3 {
		t.Fatalf("entries=%d total=%d", c.entries, c.total)
	}
}

func TestCacheMut2NoteDir(t *testing.T) {
	root := t.TempDir()
	now := time.Unix(1_700_000_000, 0)
	c := newCacheScan(&Report{}, root, 10, now)
	old := fakeInfo{mode: fs.ModeDir | 0o755, mod: now.Add(-30 * 24 *
		time.Hour)}
	sub := filepath.Join(root, "tmp", "old")
	c.noteDir(root, fakeDir{info: old})
	c.noteDir(sub, fakeDir{info: old})
	ro := fakeInfo{mode: fs.ModeDir | 0o555, mod: old.mod}
	c.noteDir(filepath.Join(root, "tmp", "ro"), fakeDir{info: ro})
	fresh := fakeInfo{mode: fs.ModeDir | 0o755, mod: now}
	c.noteDir(filepath.Join(root, "tmp", "new"), fakeDir{info: fresh})
	bad := fakeDir{err: errors.New("stat failed")}
	c.noteDir(filepath.Join(root, "tmp", "bad"), bad)
	if len(c.dirs) != 1 || c.dirs[0] != sub {
		t.Fatalf("dirs = %v, want [%s]", c.dirs, sub)
	}
}

func TestCacheMut2PruneDirs(t *testing.T) {
	root := t.TempDir()
	// Two empty folders and one full one: the count of removed
	// folders (2) differs from the count of failed removals (1).
	empty := filepath.Join(root, "empty")
	empty2 := filepath.Join(root, "empty2")
	full := filepath.Join(root, "full")
	for _, d := range []string{empty, empty2, full} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	f := filepath.Join(full, "f")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := &cacheScan{dirs: []string{empty, full, empty2}}
	if n := c.pruneDirs(); n != 2 {
		t.Fatalf("removed %d, want 2", n)
	}
	for _, d := range []string{empty, empty2} {
		if _, err := os.Stat(d); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("empty folder %s still there: %v", d, err)
		}
	}
	if _, err := os.Stat(full); err != nil {
		t.Fatalf("full folder gone: %v", err)
	}
}
