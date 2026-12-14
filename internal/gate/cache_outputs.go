// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

var bannedCacheSegments = map[string]bool{
	".cache2":      true,
	".gocache":     true,
	".cargo-cache": true,
	".buck-cache":  true,
	".pnpm-store":  true,
	"buck-out":     true,
	"node_modules": true,
}

var bannedTopOutputs = map[string]bool{
	"cache":  true,
	"target": true,
	"dist":   true,
}

// CheckCacheOutputs fails on tracked second caches or build outputs,
// and on stray worktree build outputs outside ./.cache.
func CheckCacheOutputs(root string, idx *Index, r *Report) {
	if idx != nil {
		checkTrackedCacheOutputs(idx, r)
	}
	checkStrayWorktreeOutputs(root, r)
}

func checkTrackedCacheOutputs(idx *Index, r *Report) {
	paths := make([]string, 0, len(idx.Paths))
	for p, ok := range idx.Paths {
		if ok {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	for _, p := range paths {
		if isBannedCachePath(p) {
			r.Fail(p, 0,
				"second cache root or build output in Git",
				"move caches under ./.cache and remove from Git")
		}
	}
}

func isBannedCachePath(p string) bool {
	norm := strings.ToLower(strings.ReplaceAll(p, "\\", "/"))
	segs := strings.Split(norm, "/")
	if len(segs) == 0 {
		return false
	}
	if len(segs) > 1 && bannedTopOutputs[segs[0]] {
		return true
	}
	if len(segs) > 2 && ((segs[0] == "engine_rust" &&
		segs[1] == "target") ||
		(segs[0] == "ui" && segs[1] == "dist")) {
		return true
	}
	for _, s := range segs {
		if bannedCacheSegments[s] {
			return true
		}
	}
	return false
}

func checkStrayWorktreeOutputs(root string, r *Report) {
	outputs := []string{
		"target",
		"dist",
		filepath.Join("engine_rust", "target"),
		filepath.Join("ui", "dist"),
	}
	caches := []string{
		".cache2",
		"cache",
		".gocache",
		".cargo-cache",
		".buck-cache",
		".pnpm-store",
	}
	checkStrayPaths(root, r, outputs,
		"stray build output outside ./.cache",
		"move build outputs under ./.cache and remove ")
	checkStrayPaths(root, r, caches,
		"second cache root outside ./.cache",
		"move caches under ./.cache and remove ")
}

func checkStrayPaths(root string, r *Report, rels []string,
	rule, fixPrefix string) {
	for _, rel := range rels {
		_, err := os.Lstat(filepath.Join(root, rel))
		disp := filepath.ToSlash(rel)
		if err == nil {
			r.Fail(disp, 0, rule, fixPrefix+disp)
		} else if !errors.Is(err, fs.ErrNotExist) &&
			!errors.Is(err, syscall.ENOTDIR) {
			r.Fail(disp, 0, "cannot stat "+disp,
				"check permissions on "+disp)
		}
	}
}
