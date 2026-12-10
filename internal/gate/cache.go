// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// cacheMaxAge is 7 days (168 hours).
const cacheMaxAge time.Duration = 604_800_000_000_000

// cacheFix is safe for a beginner: the cache holds nothing permanent,
// and deleting part of Go's module cache by hand would break it.
var cacheFix = cat("delete the whole ./.cache folder (safe; the next ",
	"build is slower)")

// cacheWalkFactor bounds the walk: it stops after visiting this many
// times the entry cap, so a huge cache cannot stall the gate.
const cacheWalkFactor = 2

var (
	errCacheWalkLimit = errors.New("cache walk limit reached")
	errCacheLink      = errors.New("cache link found")
)

func CheckCache(root string, r *Report) {
	checkCache(root, r, maxCacheBytes, maxCacheEntries)
}

func checkCache(root string, r *Report, maxBytes int64,
	maxEntries int) {
	p, ok := cacheDir(root, r)
	if !ok {
		return
	}
	sep := string(filepath.Separator)
	scan := &cacheScan{r: r, root: p, maxEntries: maxEntries,
		cutoff: time.Now().Add(-cacheMaxAge),
		goDirs: []string{filepath.Join(p, "go-build"),
			filepath.Join(p, "go-mod")}}
	scan.goPrefixes = []string{scan.goDirs[0] + sep, scan.goDirs[1] + sep}
	err := filepath.WalkDir(p, scan.visit)
	if err != nil && !errors.Is(err, errCacheWalkLimit) &&
		!errors.Is(err, errCacheLink) {
		r.Fail("./.cache", 0, "cannot measure the cache",
			"check the folder permissions")
	}
	// Old empty folders go first, so they are not counted as kept.
	scan.entries -= scan.pruneDirs()
	if scan.entries > maxEntries {
		r.Fail("./.cache", 0,
			fmt.Sprintf("cache has %d entries; limit is %d",
				scan.entries, maxEntries), cacheFix)
	}
	if scan.total > maxBytes {
		r.Fail("./.cache", 0,
			fmt.Sprintf("cache is %d bytes; limit is %d",
				scan.total, maxBytes), cacheFix)
	}
}

type cacheScan struct {
	r          *Report
	root       string
	maxEntries int
	cutoff     time.Time
	total      int64
	entries    int
	visited    int
	goDirs     []string
	goPrefixes []string
	dirs       []string
}

// pruneDirs removes folders that were older than the cutoff when the
// walk saw them and are now empty, deepest first, without recursion.
// A folder that is not empty stays; os.Remove refuses it. It returns
// how many folders it removed.
func (c *cacheScan) pruneDirs() int {
	// Reverse text order puts every folder before its parent, since a
	// child path starts with its parent's path.
	sort.Sort(sort.Reverse(sort.StringSlice(c.dirs)))
	n := 0
	for _, d := range c.dirs {
		if os.Remove(d) == nil {
			n++
		}
	}
	return n
}

func (c *cacheScan) visit(path string, d fs.DirEntry,
	werr error) error {
	if werr != nil {
		if errors.Is(werr, fs.ErrNotExist) {
			return nil
		}
		return werr
	}
	c.visited++
	if c.visited > cacheWalkFactor*c.maxEntries {
		c.r.Fail("./.cache", 0, "cache walk stopped: too many files",
			cacheFix)
		return errCacheWalkLimit
	}
	if d.IsDir() {
		c.entries++
		c.noteDir(path, d)
		return nil
	}
	if d.Type()&fs.ModeSymlink != 0 ||
		d.Type()&fs.ModeIrregular != 0 {
		c.r.Fail("./.cache", 0,
			"the cache contains a link or reparse point",
			"remove it")
		return errCacheLink
	}
	info, err := d.Info()
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	if c.prunable(path, info) {
		if err := os.Remove(path); err == nil {
			return nil
		}
	}
	// The walk goes on past both caps, so every old file gets its
	// chance to be pruned; the caps are checked after the walk.
	c.entries++
	c.total += info.Size()
	return nil
}

// prunable reports an old file the gate may delete. Go's caches are
// never touched (see ownedByGo). A read-only file belongs to a unit
// that must stay whole; on Windows os.Remove would clear the flag, so
// it is kept and counted.
func (c *cacheScan) prunable(path string, info fs.FileInfo) bool {
	return info.ModTime().Before(c.cutoff) &&
		info.Mode().Perm()&0o200 != 0 && !c.ownedByGo(path)
}

func cacheDir(root string, r *Report) (string, bool) {
	p := filepath.Join(root, ".cache")
	if st, err := os.Lstat(p); err == nil {
		if st.Mode()&fs.ModeSymlink != 0 || !st.IsDir() {
			r.Fail("./.cache", 0,
				"the cache path is not a folder",
				"remove the file or link")
			return "", false
		}
	} else if err := os.MkdirAll(p, 0o755); err != nil {
		r.Fail("./.cache", 0, "cannot create the cache folder",
			"check the folder permissions")
		return "", false
	}
	return p, true
}

// noteDir records a cache folder older than the cutoff. The cache
// root itself is never recorded.
func (c *cacheScan) noteDir(path string, d fs.DirEntry) {
	if path == c.root || c.ownedByGo(path) {
		return
	}
	info, err := d.Info()
	if err != nil || !info.ModTime().Before(c.cutoff) ||
		info.Mode().Perm()&0o200 == 0 {
		return
	}
	c.dirs = append(c.dirs, path)
}

// ownedByGo reports a path inside the Go build or module cache. Go
// trims its build cache itself. The module cache is cleaned only
// whole (go clean -modcache, Baby Step 4b) and counts in the cap until
// then, because a lost .ziphash or .mod file breaks an offline build.
// So the prune leaves both alone. The prefixes are computed once per
// walk.
func (c *cacheScan) ownedByGo(path string) bool {
	for i, d := range c.goDirs {
		if path == d || strings.HasPrefix(path, c.goPrefixes[i]) {
			return true
		}
	}
	return false
}
