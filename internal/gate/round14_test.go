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

// frame is the test2json framing byte, built so this file never holds
// it as text.
var frame = string(rune(0x16))

// TC-18, E-63, REQ-00-084: a TestMain that prints forged result lines
// and never runs its tests leaves no package-level result in a real
// go test -json run; the reader refuses the package.
func TestRound14ForgedResults(t *testing.T) {
	t.Parallel()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go tool is needed: %v", err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "forge"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "go.mod"), "module demo\n\ngo 1.27\n")
	run := "=== R" + "UN   TestFake\\n"
	pass := "--- PA" + "SS: TestFake (0.00s)\\n"
	src := "package forge\n\nimport (\n\t\"fmt\"\n\t\"os\"\n" +
		"\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n" +
		"\tfmt.Print(\"\\x" + "16" + run + "\\x" + "16" + pass + "\")\n" +
		"\tif len(os.Args) < 0 {\n\t\tos.Exit(m.Run())\n\t}\n" +
		"\tos.Exit(0)\n}\n\n" +
		"func TestA(t *testing.T) { t.Fatal(\"hidden\") }\n"
	writeFile(t, filepath.Join(dir, "forge", "forge_test.go"), src)
	cmd := exec.Command(goBin, "test", "-json", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off",
		"GOPROXY=off", "GO111MODULE=on", "GOTOOLCHAIN=local")
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()
	got, err := ReadGoTestJSON(&out)
	if err != nil {
		t.Fatal(err)
	}
	if got.Packages == 0 {
		t.Fatalf("the probe run wrote no package:\n%s", out.String())
	}
	r := &Report{}
	GoTestVerdict(got, r)
	if r.OK() {
		t.Fatalf("forged results passed:\n%s", out.String())
	}
}

// TC-18, E-63: a package with events but no final package result is
// unfinished; a normal stream is not.
func TestRound14Unfinished(t *testing.T) {
	t.Parallel()
	forged := `{"Action":"start","Package":"p"}` + "\n" +
		`{"Action":"run","Package":"p","Test":"TestFake"}` + "\n" +
		`{"Action":"pass","Package":"p","Test":"TestFake"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(forged))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(run.Unfinished, ",") != "p" {
		t.Fatalf("unfinished = %v", run.Unfinished)
	}
	r := &Report{}
	GoTestVerdict(run, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule,
		"no final result") {
		t.Fatalf("findings = %+v", r.Findings)
	}
	normal := forged + `{"Action":"pass","Package":"p"}` + "\n"
	run, err = ReadGoTestJSON(strings.NewReader(normal))
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Unfinished) != 0 || len(run.NoTests) != 0 {
		t.Fatalf("normal stream flagged: %+v", run)
	}
}

// TC-18, E-63: a test file that holds result lines or the framing
// byte, raw or escaped, is refused.
func TestRound14ForgedText(t *testing.T) {
	t.Parallel()
	for _, body := range []string{
		"=== R" + "UN", "--- PA" + "SS", "--- FA" + "IL",
		"--- SK" + "IP", frame, `\x` + "16", `\0` + "26",
		`\u` + "0016",
	} {
		src := "package x\n\nvar s = \"" + body + "\"\n"
		if _, m, _ := goTestFileFinding("a_test.go",
			[]byte(src)); m != goForgedMsg {
			t.Errorf("%q: got %q", body, m)
		}
	}
}

// TC-18, E-63: an integration test file named for Windows runs in no
// official run, so it is refused; a Linux or plain name passes.
func TestRound14IntegrationOS(t *testing.T) {
	t.Parallel()
	src := []byte("//go:build integration\n\npackage x\n")
	for _, p := range []string{"x_windows_test.go",
		"x_windows_amd64_test.go"} {
		if _, m, _ := goTestFileFinding(p, src); m != goIntegOSMsg {
			t.Errorf("%s: got %q", p, m)
		}
	}
	for _, p := range []string{"x_test.go", "x_linux_test.go",
		"windows_test.go"} {
		if _, m, _ := goTestFileFinding(p, src); m != "" {
			t.Errorf("%s refused: %q", p, m)
		}
	}
}

// TC-18, E-64: a nested go.mod in any letter case is refused, and so
// is a root module file spelt in another case.
func TestRound14GoModCase(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"sub/GO.MOD", "sub/Go.Mod", "GO.MOD",
		"Go.mod"} {
		r := &Report{}
		CheckGoLayout(Entry{Path: p}, r)
		if r.OK() {
			t.Errorf("%s passed", p)
		}
	}
	r := &Report{}
	CheckGoLayout(Entry{Path: "go.mod"}, r)
	if !r.OK() {
		t.Error("root go.mod refused")
	}
}

// TC-18, E-64: a test file name in the wrong letter case is refused.
func TestRound14TestFileCase(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"a/helpers_Test.go", "x_TEST.go",
		"y_test.GO"} {
		r := &Report{}
		CheckGoLayout(Entry{Path: p}, r)
		if r.OK() || r.Findings[0].Rule != goTestCaseMsg {
			t.Errorf("%s: %+v", p, r.Findings)
		}
	}
	r := &Report{}
	CheckGoLayout(Entry{Path: "a/helpers_test.go"}, r)
	if !r.OK() {
		t.Errorf("lower-case test file refused: %+v", r.Findings)
	}
}

// TC-18, E-63: a build failure in an external test package is named
// after the package under test, so it is not left unfinished.
func TestRound14ExternalTestBuildName(t *testing.T) {
	t.Parallel()
	stream := `{"ImportPath":"demo/p_test [demo/p.test]",` +
		`"Action":"build-fail"}` + "\n" +
		`{"Action":"start","Package":"demo/p"}` + "\n" +
		`{"Action":"fail","Package":"demo/p",` +
		`"FailedBuild":"demo/p_test [demo/p.test]"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Unfinished) != 0 ||
		strings.Join(run.Failed, ",") != "demo/p,demo/p" {
		t.Fatalf("run = %+v", run)
	}
}

// TC-18, E-63: a dependency that fails to build is a failure, not an
// unfinished package and not a package with no tests.
func TestRound14DependencyBuildFail(t *testing.T) {
	t.Parallel()
	stream := `{"ImportPath":"p/q","Action":"build-output",` +
		`"Output":"q.go:1: bad\n"}` + "\n" +
		`{"ImportPath":"p/q","Action":"build-fail"}` + "\n" +
		`{"Action":"start","Package":"p"}` + "\n" +
		`{"Action":"fail","Package":"p","FailedBuild":"p/q"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	if len(run.Unfinished) != 0 || len(run.NoTests) != 0 ||
		strings.Join(run.Failed, ",") != "p/q,p" {
		t.Fatalf("run = %+v", run)
	}
}

// TC-18, E-62: a build line with odd white space, which Go still
// honours, is refused.
func TestRound14OddSpaceBuildLine(t *testing.T) {
	t.Parallel()
	for _, line := range []string{"//\f+build ignore",
		"//\v+build ignore", "// +build ignore",
		"// +build ignore", "//go:build ignore"} {
		src := []byte(line + "\n\npackage x\n")
		if _, m, _ := goTestFileFinding("a_test.go", src); m == "" {
			t.Errorf("passed: %q", line)
		}
	}
}
