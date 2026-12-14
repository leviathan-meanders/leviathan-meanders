// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestBadgeSlugBlocksNonReadme(t *testing.T) {
	t.Parallel()
	readme := "[![CI](https://github.com/acme/widget/actions/" +
		"workflows/ci.yml/badge.svg)](https://github.com/" +
		"acme/widget)\n"
	idx := &Index{Entries: []Entry{
		{Path: "README.md", Content: []byte(readme)},
		{Path: "docs/guide.md", Content: []byte("See acme/widget.\n")},
		{Path: "cmd/main.go", Content: []byte("// Acme/Widget\n")},
		{Path: "docs/acme/widget/note.md", Content: []byte("ok\n")},
		{Path: "docs/other.md", Content: []byte("x-acme/widget2\n")},
	}}
	r := &Report{}
	CheckBadgeSlug("", idx, r)
	if len(r.Findings) != 3 {
		t.Fatalf("want 3 findings, got %d: %+v",
			len(r.Findings), r.Findings)
	}
	wantPaths := map[string]bool{
		"docs/guide.md":            true,
		"cmd/main.go":              true,
		"docs/acme/widget/note.md": true,
	}
	for _, f := range r.Findings {
		if !wantPaths[f.Path] {
			t.Errorf("unexpected finding path %q: %+v", f.Path, f)
		}
	}
}

func TestBadgeSlugBlocksFromOriginAndBlob(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "remote", "add", "origin",
		"https://github.com/acme/widget.git")
	writeFile(t, filepath.Join(dir, "README.md"),
		"[![Rel](https://img.shields.io/github/v/release/"+
			"acme/widget)](https://github.com/acme/widget)\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "init")
	writeAt(t, dir, "docs/guide.md", "Clone acme/widget now.\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckBadgeSlug(dir, idx, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != "docs/guide.md" {
		t.Fatalf("want docs/guide.md failure, got %+v", r.Findings)
	}
}

func TestBadgeSlugOriginOnly(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "remote", "add", "origin",
		"git@github.com:acme/widget.git")
	writeAt(t, dir, "docs/guide.md", "Visit acme/widget today.\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckBadgeSlug(dir, idx, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != "docs/guide.md" {
		t.Fatalf("want origin slug failure, got %+v", r.Findings)
	}
}

func TestBadgeSlugReadmeRules(t *testing.T) {
	t.Parallel()
	good := strings.Join([]string{
		"[![CI](https://github.com/acme/widget/actions/workflows/" +
			"ci.yml/badge.svg?branch=main)](https://github.com/" +
			"acme/widget/actions/workflows/ci.yml)",
		"[![Score](https://api.securityscorecards.dev/projects/" +
			"github.com/acme/widget/badge)](https://securityscorecards." +
			"dev/viewer/?uri=github.com/acme/widget)",
		"[![Issues](https://img.shields.io/github/issues/" +
			"acme/widget/ci-failure)](https://github.com/acme/widget/" +
			"issues)",
		"[![Rel](https://img.shields.io/github/v/release/" +
			"acme/widget)](https://github.com/acme/widget/releases)",
		"[![Last](https://img.shields.io/github/last-commit/" +
			"acme/widget/main)](https://github.com/acme/widget/commits)",
		"[![Go](https://img.shields.io/github/go-mod/go-version/" +
			"acme/widget)](go.mod)",
		"[![Lic](https://img.shields.io/github/license/" +
			"acme/widget)](LICENSE)",
		"Placeholder {OWNER}/{REPO} and example/widget are fine.",
	}, "\n") + "\n"
	idx := &Index{Entries: []Entry{
		{Path: "README.md", Content: []byte(good)},
		{Path: "docs/guide.md", Content: []byte("Use {OWNER}/{REPO}.\n")},
	}}
	r := &Report{}
	CheckBadgeSlug("", idx, r)
	if !r.OK() {
		t.Fatalf("valid README badges should pass: %+v", r.Findings)
	}
	bad := good + "Welcome to acme/widget!\n" +
		"[acme/widget](https://github.com/acme/widget)\n" +
		"http://github.com/acme/widget\n"
	idx.Entries[0].Content = []byte(bad)
	r = &Report{}
	CheckBadgeSlug("", idx, r)
	if len(r.Findings) != 3 {
		t.Fatalf("want 3 README prose failures, got %d: %+v",
			len(r.Findings), r.Findings)
	}
}

func TestBadgeSlugRealRepoPasses(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	idx, err := LoadIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	full, err := FullIndex(root, idx)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckBadgeSlug(root, full, r)
	if !r.OK() {
		t.Fatalf("real repo should pass CheckBadgeSlug: %+v",
			r.Findings)
	}
}

func TestBadgeSlugLowercaseExpansionLine(t *testing.T) {
	t.Parallel()
	readme := "[![CI](https://img.shields.io/github/v/tag/" +
		"acme/widget)](https://github.com/acme/widget)\n"
	prefix := strings.Repeat("İ", 25)
	single := prefix + " acme/widget\n"
	multi := "ok\n" + prefix + "\n" + prefix + " acme/widget\n"
	idx := &Index{Entries: []Entry{
		{Path: "README.md", Content: []byte(readme)},
		{Path: "docs/single.md", Content: []byte(single)},
		{Path: "docs/multi.md", Content: []byte(multi)},
	}}
	r := &Report{}
	CheckBadgeSlug("", idx, r)
	if len(r.Findings) != 2 {
		t.Fatalf("want 2 findings, got %d: %+v",
			len(r.Findings), r.Findings)
	}
	want := map[string]int{
		"docs/single.md": 1,
		"docs/multi.md":  3,
	}
	for _, f := range r.Findings {
		if f.Line != want[f.Path] {
			t.Errorf("%s: want line %d, got %+v",
				f.Path, want[f.Path], f)
		}
	}
}

func TestBadgeSlugShieldsAndGenericLinks(t *testing.T) {
	t.Parallel()
	readme := strings.Join([]string{
		"[![CI](https://img.shields.io/github/actions/workflow/" +
			"status/acme/widget/ci.yml)](https://github.com/" +
			"acme/widget/actions/workflows/ci.yml)",
		"See [Other](https://github.com/other/lib) and",
		"[Wiki](https://github.com/other/lib/wiki) and",
		"[Blob](https://github.com/acme/widget/blob/main/go.mod)",
		"and [Tree](https://github.com/acme/widget/tree/main/docs).",
	}, "\n") + "\n"
	idx := &Index{Entries: []Entry{
		{Path: "README.md", Content: []byte(readme)},
		{Path: "docs/ok.md", Content: []byte(
			"workflow/status and other/lib are fine.\n")},
		{Path: "docs/bad.md", Content: []byte("acme/widget\n")},
	}}
	r := &Report{}
	CheckBadgeSlug("", idx, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != "docs/bad.md" {
		t.Fatalf("want only docs/bad.md failure, got %+v", r.Findings)
	}
}
