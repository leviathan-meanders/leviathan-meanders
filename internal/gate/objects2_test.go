// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TC-207, E-128, REQ-00-127: the diff and the head tree must describe
// the same commit; any disagreement is refused as moved objects.
func TestPairAgrees(t *testing.T) {
	t.Parallel()
	idx := &Index{
		Paths: map[string]bool{"a.go": true, "b.md": true},
		SHAs:  map[string]string{"a.go": "s1", "b.md": "s2"},
		Modes: map[string]string{"a.go": "100644", "b.md": "100644"},
	}
	cases := map[string]struct {
		e    Entry
		want error
	}{
		"agree": {Entry{Path: "a.go", NewSHA: "s1", NewMode: "100644"}, nil},
		"gone":  {Entry{Path: "c.go", Deleted: true}, nil},
		"sha": {Entry{Path: "a.go", NewSHA: "s9",
			NewMode: "100644"}, errObjectsMoved},
		"mode": {Entry{Path: "a.go", NewSHA: "s1",
			NewMode: "100755"}, errObjectsMoved},
		"not in tree": {Entry{Path: "z.go", NewSHA: "s1",
			NewMode: "100644"}, errObjectsMoved},
		"still there": {Entry{Path: "b.md", Deleted: true}, errObjectsMoved},
	}
	for name, c := range cases {
		if err := pairAgrees(idx, []Entry{c.e}); !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", name, err, c.want)
		}
	}
}

// TC-207, E-128: two reads that differ in any way are refused, and
// only a matching second read keeps the first.
func TestKeepIfSame(t *testing.T) {
	t.Parallel()
	one := []Entry{{Path: "a", Size: 2, Content: []byte("hi")}}
	diff := map[string][]Entry{
		"bytes":  {{Path: "a", Size: 2, Content: []byte("ho")}},
		"size":   {{Path: "a", Size: 3, Content: []byte("hi")}},
		"path":   {{Path: "b", Size: 2, Content: []byte("hi")}},
		"binary": {{Path: "a", Size: 2, Content: []byte("hi"), Binary: true}},
		"count":  nil,
	}
	for name, again := range diff {
		idx := &Index{}
		if err := keepIfSame(idx, one, again); !errors.Is(err,
			errObjectsMoved) || idx.Entries != nil {
			t.Errorf("%s: a changed second read was kept: %v", name, err)
		}
	}
	idx := &Index{}
	same := []Entry{{Path: "a", Size: 2, Content: []byte("hi")}}
	if err := keepIfSame(idx, one, same); err != nil ||
		len(idx.Entries) != 1 {
		t.Fatalf("a matching read was refused: %v", err)
	}
}

// TC-207, REQ-00-087: each of the two candidate reads stays under half
// the 512 MB cap, so both copies together never pass it.
func TestHeadBlobsReadCap(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	if err := SetObjectGitDir(c.root, c.bare); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadTreePair(c.root, c.base, c.head)
	if err != nil {
		t.Fatal(err)
	}
	if pairReadCap*2 != maxFullBytes {
		t.Fatalf("pairReadCap %d is not half of %d", pairReadCap,
			maxFullBytes)
	}
	if _, err := headBlobs(c.root, idx, 1); err == nil ||
		!strings.Contains(err.Error(), "read cap") {
		t.Fatalf("a tree over the read cap was loaded: %v", err)
	}
	if got, err := headBlobs(c.root, idx, pairReadCap); err != nil ||
		len(got) != len(idx.Paths) {
		t.Fatalf("a small tree was refused: %v", err)
	}
}

// TC-207, REQ-00-127: every forbidden file in the scratch repository,
// a missing HEAD, and a linked objects folder are each refused.
func TestCheckBareLayoutRefusesEach(t *testing.T) {
	t.Parallel()
	bad := []string{".git", "index", "commondir", "gitdir",
		filepath.Join("objects", "info", "alternates"),
		filepath.Join("objects", "info", "http-alternates")}
	for _, name := range bad {
		dir := t.TempDir()
		runBareGit(t, "", "init", "-q", "--bare", dir)
		writeAt(t, dir, filepath.ToSlash(name), "x\n")
		if err := checkBareLayout(dir); err == nil ||
			!strings.Contains(err.Error(), filepath.ToSlash(name)) {
			t.Errorf("%s: was accepted: %v", name, err)
		}
	}
	dir := t.TempDir()
	runBareGit(t, "", "init", "-q", "--bare", dir)
	if err := os.Remove(filepath.Join(dir, "HEAD")); err != nil {
		t.Fatal(err)
	}
	if err := checkBareLayout(dir); err == nil {
		t.Error("a repository with no HEAD was accepted")
	}
	dir = t.TempDir()
	runBareGit(t, "", "init", "-q", "--bare", dir)
	objs := filepath.Join(dir, "objects")
	if err := os.RemoveAll(objs); err != nil {
		t.Fatal(err)
	}
	makeDirLink(t, objs, t.TempDir())
	if err := checkBareLayout(dir); err == nil {
		t.Error("a linked objects folder was accepted")
	}
}

// TC-207: under --git-dir the badge-slug check uses the trusted origin
// read before the switch, never the scratch repository's config.
func TestBadgeSlugTrustedOriginUnderGitDir(t *testing.T) {
	resetObjectGitDir(t)
	c := newCandidate(t)
	runBareGit(t, "", "init", "-q", "--object-format=sha256", c.root)
	runBareGit(t, c.root, "remote", "add", "origin",
		"https://github.com/acme/widget.git")
	if err := SetObjectGitDir(c.root, c.bare); err != nil {
		t.Fatal(err)
	}
	if got := discoverSlugs(c.root, &Index{}); !slices.Contains(got,
		"acme/widget") {
		t.Fatalf("the trusted slug was lost under --git-dir: %v", got)
	}
	r := &Report{}
	CheckBadgeSlug(c.root, &Index{Entries: []Entry{{Path: "docs/x.md",
		Content: []byte("see acme/widget\n")}}}, r)
	if r.OK() {
		t.Fatal("a planted trusted slug passed under --git-dir")
	}
}
