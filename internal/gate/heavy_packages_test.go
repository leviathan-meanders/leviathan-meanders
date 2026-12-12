// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"go/build"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// E-107: a changed link or submodule runs everything.
func TestScopePathLinks(t *testing.T) {
	dirs := []string{"./a"}
	for _, e := range []Entry{
		{Path: "docs/l", OldMode: "000000", NewMode: "120000"},
		{Path: "docs/l", OldMode: "120000", NewMode: "100644"},
		{Path: "sub", OldMode: "160000", NewMode: "160000"},
		{Path: "sub", OldMode: "160000", NewMode: "100644"},
		{Path: "sub", OldMode: "100644", NewMode: "160000"},
	} {
		if why, _ := scopePath(e, dirs); why == "" {
			t.Errorf("%+v must run everything", e)
		}
	}
	// A Markdown link would be scoped without the link rule, so this
	// case proves the rule and the reason it shows.
	link := Entry{Path: "docs/x.md", OldMode: "100644",
		NewMode: "120000"}
	if why, _ := scopePath(link, dirs); why != "is a link or a submodule" {
		t.Fatalf("a Markdown link must name itself: %q", why)
	}
	plain := Entry{Path: "a/x.md", OldMode: "100644", NewMode: "100644"}
	if why, d := scopePath(plain, dirs); why != "" || d != "./a" {
		t.Fatalf("a file in a package changes it: %q %q", why, d)
	}
}

// The root package is "." and its importers follow it.
func TestScopeHeavyRootPackage(t *testing.T) {
	dir, base := scopeRepo(t)
	writeAt(t, dir, "r.go", "package m\n")
	writeAt(t, dir, "e/e.go", "package e\n\nimport _ \"example.com/m\"\n")
	commitAll(t, dir, "root")
	base = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "r.go", "package m\n\n// x\n")
	commitAll(t, dir, "edit")
	s, err := ScopeHeavy(dir, "push", base, "HEAD")
	if err != nil || s.Full ||
		!slices.Equal(s.Dirs, []string{".", "./e", "./h"}) {
		t.Fatalf("the root package and its importers: %+v %v", s, err)
	}
	base = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "README.md", "r\n")
	commitAll(t, dir, "readme")
	s, err = ScopeHeavy(dir, "push", base, "HEAD")
	if err != nil || s.Full ||
		!slices.Equal(s.Dirs, []string{".", "./e", "./h"}) {
		t.Fatalf("a root Markdown file changes the root package: %+v %v",
			s, err)
	}
	got, err := GoTestsIn(dir, []string{"example.com/m TestA",
		"example.com/m/e TestB", "example.com/m/a TestC"},
		[]string{".", "./e"})
	if err != nil || !slices.Equal(got, []string{"example.com/m TestA",
		"example.com/m/e TestB"}) {
		t.Fatalf("GoTestsIn keeps only the scoped packages: %v %v", got,
			err)
	}
}

// A package folder the workflow cannot pass as one word is refused,
// and so is a Go file whose imports cannot be read.
func TestGoPackagesRefusals(t *testing.T) {
	dir, _ := scopeRepo(t)
	writeAt(t, dir, "x y/z.go", "package z\n")
	runGit(t, dir, "add", "-A")
	if _, _, err := goPackages(dir); err == nil ||
		!strings.Contains(err.Error(), "cannot pass safely") {
		t.Fatalf("a space in a package folder must be refused: %v", err)
	}
	dir, _ = scopeRepo(t)
	writeAt(t, dir, "h/h.go", "package h\n\nimport (\n")
	runGit(t, dir, "add", "-A")
	if _, _, err := goPackages(dir); err == nil ||
		!strings.Contains(err.Error(), "cannot read the imports") {
		t.Fatalf("a broken import list must be refused: %v", err)
	}
	// A folder named like an option is passed as "./-x", never "-x".
	dir, _ = scopeRepo(t)
	writeAt(t, dir, "-x/a.go", "package x\n")
	runGit(t, dir, "add", "-A")
	if dirs, _, err := goPackages(dir); err != nil ||
		!slices.Contains(dirs, "./-x") {
		t.Fatalf("a folder starting with '-': %v %v", dirs, err)
	}
	// Each allowed range is tested at both ends and one step outside.
	for d, want := range map[string]bool{".": true, "./a-b/c_d.e": true,
		"./Az/Z09": true, "./a@": false, "./a[": false, "./a`": false,
		"./a{": false, "./a:": false, "./a/": true,
		"": false, "./a b": false, "./a$b": false,
		"./a;b": false, "./ä": false} {
		if safePackageDir(d) != want {
			t.Errorf("safePackageDir(%q) != %v", d, want)
		}
	}
}

// E-108: a package folder the scope cannot pass, or a Go file whose
// imports cannot be read, fails ScopeHeavy itself, never a fallback.
func TestScopeHeavyRefusals(t *testing.T) {
	dir, _ := scopeRepo(t)
	writeAt(t, dir, "x y/z.go", "package z\n")
	runGit(t, dir, "add", "-A")
	if _, err := ScopeHeavy(dir, "push", "none", "HEAD"); err == nil ||
		!strings.Contains(err.Error(), "cannot pass safely") {
		t.Fatalf("a bad folder must fail the scope: %v", err)
	}
	dir, _ = scopeRepo(t)
	writeAt(t, dir, "z/z.go", "package z\n\nimport (\n")
	runGit(t, dir, "add", "-A")
	if _, err := ScopeHeavy(dir, "push", "none", "HEAD"); err == nil ||
		!strings.Contains(err.Error(), "cannot read the imports") {
		t.Fatalf("a broken import list must fail the scope: %v", err)
	}
	if _, err := ScopeHeavy(dir, "schedule", "none", "HEAD"); err == nil ||
		!strings.Contains(err.Error(), "cannot read the imports") {
		t.Fatalf("a bad package fails a schedule too: %v", err)
	}
	empty := t.TempDir()
	if _, _, err := goPackages(empty); err == nil ||
		!strings.Contains(err.Error(), "cannot read go.mod") {
		t.Fatalf("a folder with no go.mod must fail: %v", err)
	}
	if _, err := GoTestsIn(empty, nil, nil); err == nil {
		t.Fatal("GoTestsIn must fail without go.mod")
	}
	noGit := t.TempDir()
	writeAt(t, noGit, "go.mod", "module a\n\ngo 1.27\n")
	if _, _, err := goPackages(noGit); err == nil {
		t.Fatal("a folder with no Git repository must fail")
	}
	if _, err := ScopeHeavy(noGit, "push", "none", "HEAD"); err == nil {
		t.Fatal("ScopeHeavy must fail without Git")
	}
}

// E-108: --only refuses a folder that is not a tracked Go package.
func TestCheckPackageDirs(t *testing.T) {
	dir, _ := scopeRepo(t)
	for _, d := range []string{"./a", "./a/", "./h"} {
		if err := CheckPackageDirs(dir, []string{d}); err != nil {
			t.Errorf("%q must be known: %v", d, err)
		}
	}
	if err := CheckPackageDirs(dir, []string{"./nope"}); err == nil {
		t.Fatal("an unknown folder must be refused")
	}
	for _, d := range []string{"./a/testdata", "./vendor/x", "./.x",
		"./_x"} {
		if !skippedDir(d) {
			t.Errorf("%q must be skipped", d)
		}
	}
	for _, d := range []string{".", "./a"} {
		if skippedDir(d) {
			t.Errorf("%q must not be skipped", d)
		}
	}
}

// The output is one line per value, and the file list is cut at 30.
func TestHeavyScopeOutput(t *testing.T) {
	s := HeavyScope{Reason: "r", Dirs: []string{"./a", "./b"}}
	for i := 0; i < maxScopeFiles+2; i++ {
		s.Files = append(s.Files, `"f"`)
	}
	out := s.Output()
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != 5 || lines[0] != "mode=scoped" ||
		lines[1] != "reason=r" || lines[2] != "packages=./a ./b" ||
		lines[3] != "mutate=./a ./b" ||
		!strings.HasPrefix(lines[4], `files="f", "f"`) ||
		!strings.HasSuffix(lines[4], " and 2 more") {
		t.Fatalf("bad output: %q", out)
	}
	s.Files = s.Files[:maxScopeFiles]
	s.Full = true
	if out := s.Output(); !strings.HasPrefix(out, "mode=full\n") ||
		strings.Contains(out, "more") {
		t.Fatalf("30 files are listed whole: %q", out)
	}
}

// Mutation skips the command-line programs under cmd/ only.
func TestHeavyScopeMutate(t *testing.T) {
	s := HeavyScope{Dirs: []string{".", "./cmd", "./cmd/lm-gate",
		"./cmdx", "./internal/gate", "./x/cmd"}}
	want := []string{".", "./cmdx", "./internal/gate", "./x/cmd"}
	if got := s.Mutate(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// A Go file over the size limit is refused before parsing, so a
// large or deeply nested file cannot exhaust memory.
func TestFileImportsSizeLimit(t *testing.T) {
	dir, _ := scopeRepo(t)
	big := strings.Repeat("a", int(maxCodeBytes)+1)
	writeAt(t, dir, "big/big.go", big)
	if _, err := fileImports(dir, "big/big.go",
		"example.com/m"); err == nil ||
		!strings.Contains(err.Error(), "limit is") {
		t.Fatalf("an over-limit Go file must be refused: %v", err)
	}
}

// A Go file at exactly the size limit still parses: the limit
// refuses past it, not at it (L-014).
func TestFileImportsSizeExact(t *testing.T) {
	dir, _ := scopeRepo(t)
	head := "package big2\n"
	padLen := int(maxCodeBytes) - len(head) - 3
	writeAt(t, dir, "big2/big.go", head+"//"+
		strings.Repeat("x", padLen)+"\n")
	deps, err := fileImports(dir, "big2/big.go", "example.com/m")
	if err != nil || len(deps) != 0 {
		t.Fatalf("a file at the limit must parse: %v %v", deps, err)
	}
}

// A test file over the size limit is refused before parsing, the
// same guard as the import reader (R56).
func TestGoFileTestsSizeLimit(t *testing.T) {
	dir, _ := scopeRepo(t)
	big := strings.Repeat("a", int(maxCodeBytes)+1)
	writeAt(t, dir, "big/big_test.go", big)
	ctx := build.Default
	ctx.CgoEnabled = true
	if _, err := goFileTests(&ctx, dir,
		"big/big_test.go"); err == nil ||
		!strings.Contains(err.Error(), "limit is") {
		t.Fatalf("an over-limit test file must be refused: %v", err)
	}
}

// A test file at exactly the size limit still parses (L-014).
func TestGoFileTestsSizeExact(t *testing.T) {
	dir, _ := scopeRepo(t)
	head := "package lim\nfunc TestExact(t *testing.T) {}\n"
	padLen := int(maxCodeBytes) - len(head) - 3
	writeAt(t, dir, "lim/lim_test.go", head+"//"+
		strings.Repeat("x", padLen)+"\n")
	ctx := build.Default
	ctx.CgoEnabled = true
	names, err := goFileTests(&ctx, dir, "lim/lim_test.go")
	if err != nil || !slices.Equal(names, []string{"TestExact"}) {
		t.Fatalf("a test file at the limit must parse: %v %v",
			names, err)
	}
}

// An over-limit file a build tag skips is still refused: the size
// guard runs before MatchFile, so a skipped file cannot dodge it.
func TestGoFileTestsSizeRefusedWhenSkipped(t *testing.T) {
	dir, _ := scopeRepo(t)
	ctx := build.Default
	ctx.CgoEnabled = true
	writeAt(t, dir, "x/x_windows_test.go", "package x\n")
	if names, err := goFileTests(&ctx, dir,
		"x/x_windows_test.go"); err != nil || names != nil {
		t.Fatalf("a skipped test file parses to nothing: %v %v",
			names, err)
	}
	big := strings.Repeat("a", int(maxCodeBytes)+1)
	writeAt(t, dir, "y/y_windows_test.go", big)
	if _, err := goFileTests(&ctx, dir,
		"y/y_windows_test.go"); err == nil ||
		!strings.Contains(err.Error(), "limit is") {
		t.Fatalf("an over-limit skipped file must be refused: %v",
			err)
	}
}

// A go.mod over the size limit is refused before it is read, and a
// go.mod at exactly the limit still parses (L-014).
func TestGoModulePathSizeLimits(t *testing.T) {
	dir := t.TempDir()
	head := "module example.com/m\n"
	padLen := int(sizeLimit("go.mod")) - len(head) - 3
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte(head+"//"+strings.Repeat("x", padLen)+"\n"),
		0600); err != nil {
		t.Fatal(err)
	}
	if mod, err := goModulePath(dir); err != nil ||
		mod != "example.com/m" {
		t.Fatalf("a go.mod at the limit must parse: %q %v", mod, err)
	}
	big := strings.Repeat("a", int(sizeLimit("go.mod"))+1)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"),
		[]byte(big), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := goModulePath(dir); err == nil ||
		!strings.Contains(err.Error(), "limit is") {
		t.Fatalf("an over-limit go.mod must be refused: %v", err)
	}
}
