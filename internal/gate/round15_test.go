// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TC-121, E-65, REQ-00-084: tests hidden by a go.mod ignore line and
// by a package documentation file leave no event in a real go test
// -json run; the expected-test list names both as never run.
func TestRound15HiddenTestsNamed(t *testing.T) {
	t.Parallel()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go tool is needed: %v", err)
	}
	dir := t.TempDir()
	for _, d := range []string{"top", "sub"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	tst := "import \"testing\"\n\n"
	writeFile(t, filepath.Join(dir, "go.mod"),
		"module demo\n\ngo 1.27\n\nignore ./sub\n")
	writeFile(t, filepath.Join(dir, "top", "top_test.go"),
		"package top\n\n"+tst+"func TestTop(t *testing.T) {}\n")
	writeFile(t, filepath.Join(dir, "top", "doc_test.go"),
		"package documentation\n\n"+tst+
			"func TestDoc(t *testing.T) { t.Fatal(\"hidden\") }\n")
	writeFile(t, filepath.Join(dir, "sub", "sub_test.go"),
		"package sub\n\n"+tst+
			"func TestSub(t *testing.T) { t.Fatal(\"hidden\") }\n"+
			"func Testlower(t *testing.T) {}\n")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", "-A")
	cmd := exec.Command(goBin, "test", "-json", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off",
		"GOPROXY=off", "GO111MODULE=on", "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("go test: %v\n%s", err, out.String())
	}
	run, err := ReadGoTestJSON(&out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := ExpectedGoTests(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGoTestsRan(run, want, r)
	var got []string
	for _, f := range r.Findings {
		got = append(got, f.Path)
	}
	if strings.Join(got, ",") != "demo/sub TestSub,demo/top TestDoc" {
		t.Fatalf("never ran = %v (want %v)", got, want)
	}
}

// TC-121: a file go test would not build here, such as a test file
// for the other platform or an integration file without the tag, is
// not expected; with the tag it is.
func TestRound15ExpectedFollowsBuild(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module m\n\ngo 1.27\n")
	writeFile(t, filepath.Join(dir, "i_test.go"),
		"//go:build integration\n\npackage m\n\n"+
			"import \"testing\"\n\nfunc TestI(t *testing.T) {}\n"+
			"func FuzzF(f *testing.F) {}\n")
	other := "x_linux_test.go"
	if filepath.Separator == '/' {
		other = "x_windows_test.go"
	}
	writeFile(t, filepath.Join(dir, other), "package m\n\n"+
		"import \"testing\"\n\nfunc TestOther(t *testing.T) {}\n")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", "-A")
	plain, err := ExpectedGoTests(dir, nil)
	if err != nil || len(plain) != 0 {
		t.Fatalf("plain = %v, %v", plain, err)
	}
	tagged, err := ExpectedGoTests(dir, []string{"integration"})
	if err != nil || strings.Join(tagged, ",") != "m TestI,m FuzzF" {
		t.Fatalf("tagged = %v, %v", tagged, err)
	}
	if _, err := ExpectedGoTests(t.TempDir(), nil); err == nil {
		t.Fatal("a folder with no go.mod must fail closed")
	}
}

// TC-121, E-65: go.mod ignore lines and package documentation test
// files are refused at commit as an early warning.
func TestRound15TextRules(t *testing.T) {
	t.Parallel()
	for _, body := range []string{"module m\n\nignore ./x\n",
		"module m\n\nignore (\n\t./x\n)\n", "module m\nignore\t./x\n"} {
		r := &Report{}
		CheckGoLayout(Entry{Path: "go.mod", Content: []byte(body)}, r)
		if r.OK() || r.Findings[0].Rule != goIgnoreMsg {
			t.Errorf("%q: %+v", body, r.Findings)
		}
	}
	r := &Report{}
	CheckGoLayout(Entry{Path: "go.mod",
		Content: []byte("module m\n\n// ignore nothing\ngo 1.27\n")}, r)
	if !r.OK() {
		t.Errorf("a comment was refused: %+v", r.Findings)
	}
	src := []byte("// doc\npackage documentation\n")
	if _, m, _ := goTestFileFinding("a_test.go", src); m != goDocPkgMsg {
		t.Errorf("package documentation: got %q", m)
	}
}

// TC-56, E-01: Make and CMake build files are refused; Buck2 is the
// one build graph (ADR-0002).
func TestRound15NoMakeOrCMake(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"Makefile", "engine_cuda/CMakeLists.txt",
		"GNUmakefile", "tools/build.ninja"} {
		r := &Report{}
		CheckName(Entry{Path: p}, r)
		if r.OK() {
			t.Errorf("%s passed", p)
		}
	}
}

// TC-121, E-65: a TestMain(t *testing.T) is an ordinary test and is
// expected; TestMain(m *testing.M) is not; a cgo test file is expected
// even though the official run turns cgo off; a commented module line
// is read.
func TestRound15ExpectedForms(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"),
		"module m // note\n\ngo 1.27\n")
	writeFile(t, filepath.Join(dir, "a_test.go"), "package m\n\n"+
		"import \"testing\"\n\nfunc TestMain(t *testing.T) {}\n")
	writeFile(t, filepath.Join(dir, "b_test.go"), "package m\n\n"+
		"import \"testing\"\n\nfunc TestMain(m *testing.M) {}\n")
	writeFile(t, filepath.Join(dir, "c_test.go"), "package m\n\n"+
		"import \"C\"\nimport \"testing\"\n\n"+
		"func TestC(t *testing.T) {}\n")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", "-A")
	got, err := ExpectedGoTests(dir, nil)
	if err != nil || strings.Join(got, ",") != "m TestMain,m TestC" {
		t.Fatalf("expected = %v, %v", got, err)
	}
}
