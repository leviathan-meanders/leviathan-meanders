// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
)

// cloneLinkCase is one layout of a clone whose .cache is a link.
type cloneLinkCase struct {
	name  string
	clone string // folder name of the checkout under test
	to    string // link target, relative to the temp folder
	ok    bool
}

// cloneLinkCases lists the accepted clone link and the refusals: a root
// not named leviathan-meanders-*, a link to another folder, and a main
// .cache that is itself a link (made by cloneLinkLayout).
var cloneLinkCases = []cloneLinkCase{
	{"clone link", "leviathan-meanders-codex",
		"leviathan-meanders/.cache", true},
	{"root not a clone", "other-repo",
		"leviathan-meanders/.cache", false},
	{"other folder", "leviathan-meanders-codex", "elsewhere", false},
	{"target is a link", "leviathan-meanders-codex",
		"leviathan-meanders/.cache", false},
}

// cloneLinkLayout builds base/leviathan-meanders/.cache (a real folder,
// or a link to base/real when tc is the "target is a link" case),
// base/elsewhere, and base/<clone>/.cache linked to tc.to. It returns
// the clone root and the expected cache path.
func cloneLinkLayout(t *testing.T, tc cloneLinkCase) (string, string) {
	t.Helper()
	base := t.TempDir()
	writeAt(t, base, "elsewhere/keep", "x")
	main := filepath.Join(base, "leviathan-meanders", ".cache")
	if tc.name == "target is a link" {
		writeAt(t, base, "real/keep", "x")
		writeAt(t, base, "leviathan-meanders/keep", "x")
		makeCloneLink(t, main, filepath.Join(base, "real"))
	} else {
		writeAt(t, base, "leviathan-meanders/.cache/keep", "x")
	}
	root := filepath.Join(base, tc.clone)
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	makeCloneLink(t, filepath.Join(root, ".cache"),
		filepath.Join(base, filepath.FromSlash(tc.to)))
	return root, main
}

// A clone's .cache link to the main checkout's real .cache is accepted
// and measured at its target; every other link is refused.
func TestCacheDirCloneLink(t *testing.T) {
	for _, tc := range cloneLinkCases {
		t.Run(tc.name, func(t *testing.T) {
			root, main := cloneLinkLayout(t, tc)
			r := &Report{}
			p, ok := cacheDir(root, r)
			if ok != tc.ok || r.OK() != tc.ok {
				t.Fatalf("ok=%v report=%+v, want %v", ok,
					r.Findings, tc.ok)
			}
			if tc.ok && p != main {
				t.Errorf("cache path %q, want %q", p, main)
			}
			r = &Report{}
			CheckCache(root, r)
			if r.OK() != tc.ok {
				t.Errorf("CheckCache: %+v, want ok=%v", r.Findings,
					tc.ok)
			}
		})
	}
}

// A plain file named .cache in a clone is still refused.
func TestCacheDirCloneFile(t *testing.T) {
	base := t.TempDir()
	writeAt(t, base, "leviathan-meanders/.cache/keep", "x")
	root := filepath.Join(base, "leviathan-meanders-codex")
	writeAt(t, root, ".cache", "x")
	r := &Report{}
	if _, ok := cacheDir(root, r); ok || r.OK() {
		t.Error("a file named .cache in a clone must fail")
	}
}

// A cache folder that cannot be made (the root is a file) is refused.
func TestCacheDirCannotCreate(t *testing.T) {
	root := writeAt(t, t.TempDir(), "root", "x")
	r := &Report{}
	if _, ok := cacheDir(root, r); ok || r.OK() {
		t.Error("an unmakeable cache folder must fail")
	}
}
