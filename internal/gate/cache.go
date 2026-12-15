// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// cacheMaxAge is 7 days (168 hours).
const cacheMaxAge time.Duration = 604_800_000_000_000

// cacheLockAge is 2 hours (7,200 s in nanoseconds); a fresh
// .prune.lock skips deletion.
const cacheLockAge time.Duration = 7_200_000_000_000

// cacheWarnBytes is 80% of the 4 GB cap (3,200,000,000 bytes).
const cacheWarnBytes int64 = 3_200_000_000

// cacheFix is safe for a beginner: the cache holds nothing permanent,
// and deleting part of Go's module cache by hand would break it.
var cacheFix = cat("delete the whole ./.cache folder (safe; ",
	"the next build is slower)")

// cacheWalkFactor bounds the walk: it stops after visiting this many
// times the entry cap, so a huge cache cannot stall the gate.
const cacheWalkFactor = 2

var (
	errCacheWalkLimit = errors.New("cache walk limit reached")
	errCacheLink      = errors.New("cache link found")
)

// CheckCache prunes old files and enforces the 4 GB cap.
func CheckCache(root string, r *Report) {
	checkCacheWithWarn(root, r, maxCacheBytes, cacheWarnBytes,
		maxCacheEntries)
}

func checkCache(root string, r *Report, maxBytes int64,
	maxEntries int) {
	warnBytes := (maxBytes * 4) / 5
	checkCacheWithWarn(root, r, maxBytes, warnBytes, maxEntries)
}

func checkCacheWithWarn(root string, r *Report, maxBytes,
	warnBytes int64, maxEntries int) {
	p, ok := cacheDir(root, r)
	if !ok {
		return
	}
	now := time.Now()
	scan := newCacheScan(r, p, maxEntries, now)
	err := filepath.WalkDir(p, scan.visit)
	if err != nil && !errors.Is(err, errCacheWalkLimit) &&
		!errors.Is(err, errCacheLink) {
		r.Fail("./.cache", 0, "cannot measure the cache",
			"check the folder permissions")
	}
	if !scan.skipPrune {
		// Old empty folders go first, so they are not counted as kept.
		scan.entries -= scan.pruneDirs()
	}
	if err == nil {
		scan.walkSiblings(root)
	}
	scan.checkCaps(maxBytes, warnBytes, maxEntries)
}

func newCacheScan(r *Report, p string, maxEntries int,
	now time.Time) *cacheScan {
	sep := string(filepath.Separator)
	g0 := filepath.Join(p, "go-build")
	g1 := filepath.Join(p, "go-mod")
	return &cacheScan{
		r:          r,
		root:       p,
		maxEntries: maxEntries,
		cutoff:     now.Add(-cacheMaxAge),
		skipPrune:  hasPruneLock(p, now),
		goDirs:     []string{g0, g1},
		goPrefixes: []string{g0 + sep, g1 + sep},
	}
}

func hasPruneLock(cacheRoot string, now time.Time) bool {
	st, err := os.Lstat(filepath.Join(cacheRoot, ".prune.lock"))
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	age := now.Sub(st.ModTime())
	if age < 0 {
		age = -age
	}
	return age <= cacheLockAge
}

type cacheScan struct {
	r          *Report
	root       string
	maxEntries int
	cutoff     time.Time
	skipPrune  bool
	total      int64
	entries    int
	visited    int
	goDirs     []string
	goPrefixes []string
	dirs       []string
}

func (c *cacheScan) checkCaps(maxBytes, warnBytes int64,
	maxEntries int) {
	if c.entries > maxEntries {
		c.r.Fail("./.cache", 0,
			fmt.Sprintf("cache has %d entries; limit is %d",
				c.entries, maxEntries), cacheFix)
	}
	if c.total > maxBytes {
		c.r.Fail("./.cache", 0,
			fmt.Sprintf("cache is %d bytes; limit is %d",
				c.total, maxBytes), cacheFix)
		return
	}
	if warnBytes > 0 && c.total > warnBytes {
		c.r.Warn("./.cache", 0,
			fmt.Sprintf(
				"cache is %d bytes; 80%% warning threshold is %d",
				c.total, warnBytes), cacheFix)
	}
}

func (c *cacheScan) walkSiblings(root string) {
	siblings := []string{"buck-out", filepath.Join("ui", "node_modules")}
	for _, rel := range siblings {
		sib := filepath.Join(root, rel)
		if _, err := os.Lstat(sib); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			c.r.Fail("./.cache", 0, "cannot measure the cache",
				"check the folder permissions")
			continue
		}
		err := filepath.WalkDir(sib, c.visitSibling)
		if errors.Is(err, errCacheWalkLimit) {
			break
		}
		if err != nil {
			c.r.Fail("./.cache", 0, "cannot measure the cache",
				"check the folder permissions")
		}
	}
}

func (c *cacheScan) visitSibling(path string, d fs.DirEntry,
	werr error) error {
	if werr != nil {
		if errors.Is(werr, fs.ErrNotExist) {
			return nil
		}
		return werr
	}
	if err := c.stepVisit(); err != nil {
		return err
	}
	if d.IsDir() {
		c.entries++
		return nil
	}
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	c.entries++
	c.total += info.Size()
	return nil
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

func (c *cacheScan) stepVisit() error {
	c.visited++
	if c.visited > cacheWalkFactor*c.maxEntries {
		c.r.Fail("./.cache", 0, "cache walk stopped: too many files",
			cacheFix)
		return errCacheWalkLimit
	}
	return nil
}

func (c *cacheScan) visit(path string, d fs.DirEntry,
	werr error) error {
	if werr != nil {
		if errors.Is(werr, fs.ErrNotExist) {
			return nil
		}
		return werr
	}
	if err := c.stepVisit(); err != nil {
		return err
	}
	if d.IsDir() {
		if c.isUnit(path) {
			return c.scanUnit(path)
		}
		c.entries++
		c.noteDir(path, d)
		return nil
	}
	return c.visitFile(path, d)
}

func (c *cacheScan) visitFile(path string, d fs.DirEntry) error {
	if isLinkOrIrregular(d.Type()) {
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
	if !c.skipPrune && c.prunable(path, info) {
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

func (c *cacheScan) isUnit(path string) bool {
	if path == c.root || filepath.Dir(path) != c.root {
		return false
	}
	base := filepath.Base(path)
	return !sameCacheName(base, "go-build") &&
		!sameCacheName(base, "go-mod") &&
		!sameCacheName(base, "tmp")
}

func (c *cacheScan) scanUnit(unitPath string) error {
	prunable := !c.skipPrune
	var unitEntries int
	var unitBytes int64
	err := filepath.WalkDir(unitPath,
		func(sub string, d fs.DirEntry, werr error) error {
			ok, err := c.visitUnitEntry(unitPath, sub, d, werr,
				&unitEntries, &unitBytes)
			if !ok {
				prunable = false
			}
			return err
		})
	if err != nil {
		return err
	}
	if prunable && os.RemoveAll(unitPath) == nil {
		return filepath.SkipDir
	}
	c.entries += unitEntries
	c.total += unitBytes
	return filepath.SkipDir
}

func (c *cacheScan) visitUnitEntry(unitPath, sub string, d fs.DirEntry,
	werr error, entries *int, total *int64) (bool, error) {
	if werr != nil {
		if errors.Is(werr, fs.ErrNotExist) {
			return true, nil
		}
		return false, werr
	}
	if sub != unitPath {
		if err := c.stepVisit(); err != nil {
			return false, err
		}
	}
	if isLinkOrIrregular(d.Type()) {
		c.r.Fail("./.cache", 0,
			"the cache contains a link or reparse point",
			"remove it")
		return false, errCacheLink
	}
	info, err := d.Info()
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return true, nil
		}
		return false, err
	}
	*entries++
	if !d.IsDir() {
		*total += info.Size()
	}
	keep := !info.ModTime().Before(c.cutoff) ||
		info.Mode().Perm()&0o200 == 0
	return !keep, nil
}

func isLinkOrIrregular(m fs.FileMode) bool {
	return m&fs.ModeSymlink != 0 || m&fs.ModeIrregular != 0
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
	if c.skipPrune || path == c.root || c.ownedByGo(path) {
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
func sameCacheName(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func (c *cacheScan) ownedByGo(path string) bool {
	for i, d := range c.goDirs {
		p := c.goPrefixes[i]
		if sameCacheName(path, d) || (len(path) >= len(p) &&
			sameCacheName(path[:len(p)], p)) {
			return true
		}
	}
	return false
}
