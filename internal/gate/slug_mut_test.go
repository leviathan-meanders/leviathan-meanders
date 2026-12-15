// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path/filepath"
	"slices"
	"testing"
)

// mutation: discoverSlugs
func TestSlugMutDiscoverAllMatches(t *testing.T) {
	t.Parallel()
	readme := "[a](https://img.shields.io/github/issues/aaa/one) " +
		"[b](https://img.shields.io/github/issues/bbb/two)\n"
	idx := &Index{Entries: []Entry{
		{Path: "README.md", Content: []byte(readme)},
	}}
	got := discoverSlugs("", idx)
	want := []string{"aaa/one", "bbb/two"}
	if !slices.Equal(got, want) {
		t.Fatalf("want %v, got %v", want, got)
	}
}

// mutation: readmeBytes
func TestSlugMutReadmeFromBlob(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	body := "README body\n"
	writeFile(t, filepath.Join(dir, "README.md"), body)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "init")
	writeAt(t, dir, "docs/x.md", "x\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range idx.Entries {
		if e.Path == "README.md" {
			t.Fatalf("README.md must not be a staged entry")
		}
	}
	if got := string(readmeBytes(dir, idx)); got != body {
		t.Fatalf("want blob %q, got %q", body, got)
	}
}

// mutation: validSlugPart
func TestSlugMutValidSlugPart(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"a!b": false,
		"a.b": true,
		"abc": true,
		"a b": false,
	}
	for in, want := range cases {
		if got := validSlugPart(in); got != want {
			t.Errorf("validSlugPart(%q) = %v, want %v", in, got, want)
		}
	}
}

// mutation: isSlugChar
func TestSlugMutIsSlugCharBounds(t *testing.T) {
	t.Parallel()
	for _, c := range []byte("az09_-") {
		if !isSlugChar(c) {
			t.Errorf("isSlugChar(%q) = false, want true", c)
		}
	}
	for _, c := range []byte("`{/:A.") {
		if isSlugChar(c) {
			t.Errorf("isSlugChar(%q) = true, want false", c)
		}
	}
}

// mutation: checkEntrySlug
func TestSlugMutPathStartsWithSlug(t *testing.T) {
	t.Parallel()
	r := &Report{}
	e := Entry{Path: "acme/widget/x.md", Content: []byte("ok\n")}
	checkEntrySlug(e, []string{"acme/widget"}, r)
	if len(r.Findings) != 1 || r.Findings[0].Line != 0 ||
		r.Findings[0].Rule != slugOtherRule {
		t.Fatalf("want one path finding, got %+v", r.Findings)
	}
}

// mutation: findSlugAt
func TestSlugMutFindSlugAtBounds(t *testing.T) {
	t.Parallel()
	slug := []byte("acme/widget")
	if got := findSlugAt([]byte("acme/widget"), slug, 0); got != 0 {
		t.Fatalf("exact-length match: want 0, got %d", got)
	}
	if got := findSlugAt([]byte("ab"), []byte("abc"), 3); got != -1 {
		t.Fatalf("start past end: want -1, got %d", got)
	}
}

// mutation: checkReadmeSlugs
func TestSlugMutReadmeLineNumber(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkReadmeSlugs([]byte("see acme/widget\nok\n"),
		[]string{"acme/widget"}, r)
	if len(r.Findings) != 1 || r.Findings[0].Line != 1 {
		t.Fatalf("want one finding on line 1, got %+v", r.Findings)
	}
}

// mutation: lineHasBadSlug
func TestSlugMutBadSlugAtLineStart(t *testing.T) {
	t.Parallel()
	line := []byte("acme/widget is here")
	if !lineHasBadSlug(line, []string{"acme/widget"}) {
		t.Fatal("slug at offset 0 outside a URL must be bad")
	}
}

// mutation: inHTTPSURL
func TestSlugMutInHTTPSURLStart(t *testing.T) {
	t.Parallel()
	if !inHTTPSURL([]byte("https://acme/widget"), 8) {
		t.Fatal("URL at line start must count as https")
	}
	if !inHTTPSURL([]byte("https://a b"), 8) {
		t.Fatal("one-char token before a break must count as https")
	}
	if inHTTPSURL([]byte("x acme/widget"), 2) {
		t.Fatal("bare slug must not count as https")
	}
}
