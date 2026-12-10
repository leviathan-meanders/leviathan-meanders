// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
)

// TC-122: a symlink inside the cache is refused, never followed.
func TestCheckCacheLink(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache/keep", "x")
	if err := os.Symlink(".", filepath.Join(dir, ".cache",
		"loop")); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	r := &Report{}
	CheckCache(dir, r)
	if r.OK() {
		t.Fatal("a cache link must fail")
	}
}
