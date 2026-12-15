// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
)

// mainCheckout is the folder name of the main checkout. An agent clone
// sits next to it as mainCheckout + "-<agent>" (scripts/coord-clone.sh).
const mainCheckout = "leviathan-meanders"

// linkedCacheDir handles a .cache that is a link or an irregular entry
// (a Windows junction). Only an agent clone may link its .cache, and
// only to the main checkout's real .cache folder, so the machine keeps
// one cache root and one 4 GB cap (hard law 8). It returns the target,
// so the walk measures the real folder. Every other link is refused.
// Example: leviathan-meanders-codex/.cache -> leviathan-meanders/.cache
// passes; the same link from a folder named other-repo fails.
func linkedCacheDir(root string, r *Report) (string, bool) {
	if target, ok := cloneCacheTarget(root); ok {
		return target, true
	}
	r.Fail("./.cache", 0, "the cache path is not a folder",
		cat("remove the file or link; only an agent clone ",
			"(leviathan-meanders-<agent>) may link .cache, and only ",
			"to ../leviathan-meanders/.cache"))
	return "", false
}

// cloneCacheTarget returns the main checkout's .cache when root is an
// agent clone and its .cache resolves to that folder, which must be a
// real folder, not a link. os.Stat follows symlinks and junctions
// alike (filepath.EvalSymlinks does not resolve a junction), so the
// two are compared by file identity.
func cloneCacheTarget(root string) (string, bool) {
	abs, err := filepath.Abs(root)
	if err != nil ||
		!strings.HasPrefix(filepath.Base(abs), mainCheckout+"-") {
		return "", false
	}
	want := filepath.Join(filepath.Dir(abs), mainCheckout, ".cache")
	wst, err := os.Lstat(want)
	if err != nil || !wst.Mode().IsDir() {
		return "", false
	}
	got, err := os.Stat(filepath.Join(abs, ".cache"))
	return want, err == nil && os.SameFile(got, wst)
}
