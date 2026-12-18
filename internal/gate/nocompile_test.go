// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// noCompileRoot is a temp root that is not a Git repository but does
// hold LICENSE and .gitattributes on disk, so a working-tree fallback
// would find them.
func noCompileRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, f := range []string{"LICENSE", ".gitattributes"} {
		p := filepath.Join(root, f)
		if err := os.WriteFile(p, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func reportText(r *Report) string {
	var b strings.Builder
	r.Print(&b)
	r.PrintWarnings(&b)
	return b.String()
}

// TC-208: a LICENSE or .gitattributes missing from the candidate tree
// fails even when the file is on disk; nothing falls back to the
// working tree.
func TestNoCompileNoWorktreeFallback(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	root := noCompileRoot(t)
	idx := &Index{Paths: map[string]bool{}, Modes: map[string]string{},
		SHAs: map[string]string{}, Changed: []string{}}
	r := &Report{}
	CheckNoCompile(root, idx, r)
	out := reportText(r)
	for _, f := range []string{"LICENSE", ".gitattributes"} {
		if !strings.Contains(out, f) ||
			!strings.Contains(out, "missing from the candidate tree") {
			t.Fatalf("no failure for missing %s:\n%s", f, out)
		}
	}
	if r.OK() {
		t.Fatal("no-compile passed with required files missing")
	}
}

// TC-209: every skipped check is printed as SKIPPED, the build checks
// as DEFERRED, and the checks that read the trusted checkout never run
// (the root is not a Git repository, yet no gate-files failure shows).
func TestNoCompileSkipsAndDefers(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	root := noCompileRoot(t)
	idx := &Index{Paths: map[string]bool{}, Modes: map[string]string{},
		SHAs: map[string]string{}, Changed: []string{}}
	r := &Report{}
	CheckNoCompile(root, idx, r)
	out := reportText(r)
	for _, s := range noCompileSkips {
		if !strings.Contains(out, "SKIPPED (no-compile): "+s) {
			t.Errorf("missing SKIPPED line %q", s)
		}
	}
	if !strings.Contains(out, noCompileDeferred) {
		t.Errorf("missing DEFERRED line:\n%s", out)
	}
	if strings.Contains(out, "hidden") ||
		strings.Contains(out, "unstaged") ||
		strings.Contains(out, "untracked") {
		t.Errorf("a trusted-checkout check ran:\n%s", out)
	}
}

// TC-209: --ci and --no-compile together fail, and a nil index fails.
func TestNoCompileRefusesCIAndNil(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	root := noCompileRoot(t)
	idx := &Index{Paths: map[string]bool{}, Modes: map[string]string{},
		SHAs: map[string]string{}, Changed: []string{}}
	r := &Report{}
	Check(root, idx, r, Options{CI: true, NoCompile: true})
	if r.OK() || !strings.Contains(reportText(r), "--ci cannot") {
		t.Fatalf("--ci with --no-compile passed:\n%s", reportText(r))
	}
	r = &Report{}
	CheckNoCompile(root, nil, r)
	if r.OK() || !strings.Contains(reportText(r), "index is missing") {
		t.Fatalf("nil index passed:\n%s", reportText(r))
	}
}

// REQ-00-165, REQ-00-168: CheckNoCompile refuses a 0-byte tracked code
// or spec file and refuses a tracked code file with no spec code map.
func TestNoCompileEmptyAndUnmappedCode(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	root := noCompileRoot(t)
	const emptySHA = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
	const nonEmptySHA = "1111111111111111111111111111111111111111"
	idx := &Index{
		Paths: map[string]bool{
			"modules/mod_x/empty.go": true,
			"specs/01-empty.md":      true,
			"modules/mod_x/plain.go": true,
		},
		Modes: map[string]string{
			"modules/mod_x/empty.go": "100644",
			"specs/01-empty.md":      "100644",
			"modules/mod_x/plain.go": "100644",
		},
		SHAs: map[string]string{
			"modules/mod_x/empty.go": emptySHA,
			"specs/01-empty.md":      emptySHA,
			"modules/mod_x/plain.go": nonEmptySHA,
		},
		Changed: []string{},
	}
	r := &Report{}
	CheckNoCompile(root, idx, r)
	wantEmpty := map[string]bool{
		"modules/mod_x/empty.go": false,
		"specs/01-empty.md":      false,
	}
	gotUnmapped := false
	for _, f := range r.Findings {
		if _, ok := wantEmpty[f.Path]; ok &&
			strings.Contains(f.Rule, "empty (0 bytes)") {
			wantEmpty[f.Path] = true
		}
		if f.Path == "modules/mod_x/plain.go" &&
			strings.Contains(f.Rule, "empty (0 bytes)") {
			t.Errorf("non-empty code flagged empty: %+v", f)
		}
		if f.Path == "modules/mod_x/plain.go" &&
			strings.Contains(f.Rule, "no spec code map row names it") {
			gotUnmapped = true
		}
	}
	for p, ok := range wantEmpty {
		if !ok {
			t.Errorf("CheckNoCompile did not refuse empty %s:\n%s",
				p, reportText(r))
		}
	}
	if !gotUnmapped {
		t.Errorf("CheckNoCompile did not refuse unmapped code:\n%s",
			reportText(r))
	}
}

// REQ-00-143, REQ-00-160, REQ-00-161: CheckNoCompile refuses a repeated
// 40-line Markdown block, a docs suppression comment, and a deleted
// docs checker config.
func TestNoCompileMarkdownDupAndDocsSuppress(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	root := noCompileRoot(t)
	block := mdNumbered(1, 40)
	dup := block + block
	sup := cat("<!-- ", "vale off -->\n")
	const nonEmptySHA = "1111111111111111111111111111111111111111"
	idx := &Index{
		Paths: map[string]bool{
			"docs/dup.md": true,
			"docs/sup.md": true,
		},
		Modes: map[string]string{
			"docs/dup.md": "100644",
			"docs/sup.md": "100644",
		},
		SHAs: map[string]string{
			"docs/dup.md": nonEmptySHA,
			"docs/sup.md": nonEmptySHA,
		},
		Entries: []Entry{
			{Path: "docs/dup.md", Status: "M", Content: []byte(dup)},
			{Path: "docs/sup.md", Status: "M", Content: []byte(sup)},
			{Path: ".rumdl.toml", Status: "D", Deleted: true},
		},
		Changed: []string{"docs/dup.md", "docs/sup.md", ".rumdl.toml"},
	}
	r := &Report{}
	CheckNoCompile(root, idx, r)
	want := map[string]string{
		"docs/dup.md": "lines 41 to 80 repeat lines 1 to 40 " +
			"(a 40-line duplicate block)",
		"docs/sup.md": "a comment switches a docs checker off",
		".rumdl.toml": "the docs checker config is deleted",
	}
	got := map[string]bool{}
	for _, f := range r.Findings {
		if rule, ok := want[f.Path]; ok && f.Rule == rule {
			got[f.Path] = true
		}
	}
	for p, rule := range want {
		if !got[p] {
			t.Errorf("CheckNoCompile missing %q for %s:\n%s",
				rule, p, reportText(r))
		}
	}
}
