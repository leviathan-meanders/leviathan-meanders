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
