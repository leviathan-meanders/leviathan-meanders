// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TC-122: a junction (reparse point) inside the cache is refused,
// never followed. A junction needs no special Windows privilege.
func TestCheckCacheJunction(t *testing.T) {
	dir := t.TempDir()
	writeAt(t, dir, ".cache/keep", "x")
	link := filepath.Join(dir, ".cache", "loop")
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link,
		dir).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink: %v: %s", err, out)
	}
	r := &Report{}
	CheckCache(dir, r)
	if r.OK() {
		t.Fatal("a cache junction must fail")
	}
}
