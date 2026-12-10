// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"strings"
	"testing"
)

// TestMutationGotestStreamAtCap checks a stream of exactly the cap is
// read, not refused as too large (TC-18).
func TestMutationGotestStreamAtCap(t *testing.T) {
	const chunk = 1_000_000
	line := append(bytes.Repeat([]byte(" "), chunk-1), '\n')
	parts := make([]io.Reader, 0, maxGoTestJSON/chunk)
	for i := 0; i < maxGoTestJSON/chunk; i++ {
		parts = append(parts, bytes.NewReader(line))
	}
	run, err := ReadGoTestJSON(io.MultiReader(parts...))
	if err != nil {
		t.Fatalf("stream at the cap: %v", err)
	}
	if run.Packages != 0 {
		t.Fatalf("packages = %d, want 0", run.Packages)
	}
}

// TestMutationGotestBadLineNumber checks the error names line 2 for a
// bad second line (TC-18).
func TestMutationGotestBadLineNumber(t *testing.T) {
	in := "{\"Action\":\"start\",\"Package\":\"p\"}\nnot json\n"
	_, err := ReadGoTestJSON(strings.NewReader(in))
	if err == nil {
		t.Fatal("bad line read without error")
	}
	if got := err.Error(); got != "cannot read go test -json line 2" {
		t.Fatalf("error = %q", got)
	}
}

// TestMutationGotestPackageAtZero checks an ImportPath whose bracket
// starts at offset zero still names the package (TC-18).
func TestMutationGotestPackageAtZero(t *testing.T) {
	got := goEventPackage(goTestEvent{ImportPath: " [p.test]"})
	if got != "p" {
		t.Fatalf("package = %q, want p", got)
	}
}

// TestMutationGotestBuildOnly checks a build-output event with no
// Package is not counted as a package of its own (TC-18).
func TestMutationGotestBuildOnly(t *testing.T) {
	in := `{"Action":"build-output","ImportPath":"x [x.test]",` +
		`"Output":"hi\n"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if run.Packages != 0 || len(run.Unfinished) != 0 {
		t.Fatalf("packages = %d, unfinished = %v",
			run.Packages, run.Unfinished)
	}
	if run.Output != "hi\n" {
		t.Fatalf("output = %q", run.Output)
	}
}

// TestMutationGotestOnlyRunCounts checks only a run event counts as a
// test run; an output event for a test does not (TC-18).
func TestMutationGotestOnlyRunCounts(t *testing.T) {
	in := `{"Action":"output","Package":"p","Test":"TestA",` +
		`"Output":"x\n"}` + "\n" +
		`{"Action":"pass","Package":"p"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Ran) != 0 {
		t.Fatalf("ran = %v, want none", run.Ran)
	}
	if len(run.NoTests) != 1 || run.NoTests[0] != "p" {
		t.Fatalf("no tests = %v, want [p]", run.NoTests)
	}
}

// TestMutationGotestForgedAtStart checks forged text at offset zero is
// found, both directly and by the file rule (TC-18).
func TestMutationGotestForgedAtStart(t *testing.T) {
	if got := goForgedAt([]byte(mutGotestRun + " x")); got != 0 {
		t.Fatalf("offset = %d, want 0", got)
	}
	src := []byte(mutGotestPass + "\npackage p\n")
	n, msg, _ := goTestFileFinding("a_test.go", src)
	if n != 1 || msg != goForgedMsg {
		t.Fatalf("finding = %d %q", n, msg)
	}
}

// TestMutationGotestForgedFirst checks the earliest forged text wins,
// whatever the word order (TC-18).
func TestMutationGotestForgedFirst(t *testing.T) {
	if got := goForgedAt([]byte(mutGotestSyn + " x " + mutGotestRun)); got != 0 {
		t.Fatalf("offset = %d, want 0", got)
	}
	if got := goForgedAt([]byte(mutGotestPass + " x" + mutGotestRun)); got != 0 {
		t.Fatalf("offset = %d, want 0", got)
	}
	if got := goForgedAt([]byte("ab" + mutGotestRun)); got != 2 {
		t.Fatalf("offset = %d, want 2", got)
	}
	if got := goForgedAt([]byte("clean")); got != -1 {
		t.Fatalf("offset = %d, want -1", got)
	}
}

// TestMutationGotestPlatformNames checks the platform name rule at the
// edges: a leading "_", one word, and an OS and arch pair (TC-18).
func TestMutationGotestPlatformNames(t *testing.T) {
	cases := map[string]bool{
		"_darwin.go":          true,
		"_darwin_test.go":     true,
		"a_darwin.go":         true,
		"a_darwin_arm64.go":   true,
		"a_linux_arm64.go":    true,
		"a_linux_amd64.go":    false,
		"a_test.go":           false,
		"_test.go":            false,
		"a_windows_test.go":   false,
		"x_darwin.b_test.go":  true,
		"plain.go":            false,
		"a_plan9_386_test.go": true,
	}
	for name, want := range cases {
		if got := goBadPlatformName(name); got != want {
			t.Errorf("%s: bad = %v, want %v", name, got, want)
		}
	}
}

// TestMutationGotestTestMainM checks only TestMain(m *testing.M) is
// the package entry point (TC-18).
func TestMutationGotestTestMainM(t *testing.T) {
	src := "package p\n" +
		"import \"testing\"\n" +
		"func TestMain(m *testing.M) {}\n"
	if !goIsTestMainM(mutGotestFunc(t, src)) {
		t.Fatal("TestMain(m *testing.M) not seen")
	}
	src = "package p\n" +
		"import \"testing\"\n" +
		"func TestMain(t *testing.T) {}\n"
	if goIsTestMainM(mutGotestFunc(t, src)) {
		t.Fatal("TestMain(t *testing.T) taken as the entry point")
	}
}

// mutGotestFunc parses src and returns its first function.
func mutGotestFunc(t *testing.T, src string) *ast.FuncDecl {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "a_test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			return fn
		}
	}
	t.Fatal("no function")
	return nil
}

// The forged words are built at run time so this file passes the
// forged-text rule it tests.
var (
	mutGotestRun  = "===" + " RUN"
	mutGotestPass = "---" + " PASS"
	mutGotestSyn  = string(rune(0x16))
)
