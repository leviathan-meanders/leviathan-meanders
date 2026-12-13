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

// TC-18, E-63, REQ-00-084: a real go test -json run of a package whose
// TestMain exits early, and of a test file with no Test function, ends
// in a package pass with no test run; the reader refuses both. A
// normal package passes; a package with no test files is refused.
func TestRound13ZeroTestPackages(t *testing.T) {
	t.Parallel()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go tool is needed: %v", err)
	}
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module demo\n\ngo 1.27\n")
	for _, d := range []string{"early", "empty", "good", "nofiles"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(dir, "early", "early_test.go"),
		"package early\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n"+
			"func TestMain(m *testing.M) {\n\tos.Exit(0) // m.Run(\n}\n\n"+
			"func TestA(t *testing.T) { t.Fatal(\"never runs\") }\n")
	writeFile(t, filepath.Join(dir, "empty", "empty_test.go"),
		"package empty\n\nfunc helper() int { return 1 }\n")
	writeFile(t, filepath.Join(dir, "good", "good_test.go"),
		"package good\n\nimport \"testing\"\n\n"+
			"func TestGood(t *testing.T) {}\n")
	writeFile(t, filepath.Join(dir, "nofiles", "x.go"),
		"package nofiles\n")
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
	got := map[string]bool{}
	for _, p := range run.NoTests {
		got[p] = true
	}
	if len(run.NoTests) != 3 || !got["demo/early"] ||
		!got["demo/empty"] || !got["demo/nofiles"] {
		t.Fatalf("no-test packages = %v", run.NoTests)
	}
	r := &Report{}
	GoTestVerdict(run, r)
	if len(r.Findings) != 3 ||
		!strings.Contains(r.Findings[0].Rule, "ran no tests") {
		t.Fatalf("want three no-test findings, got %+v", r.Findings)
	}
}

// TC-18, E-63: a real build-fail event carries only ImportPath; the
// failure is named after its package, never an empty name.
func TestRound13BuildFailName(t *testing.T) {
	t.Parallel()
	stream := `{"ImportPath":"q [q.test]","Action":"build-output",` +
		`"Output":"q.go:1: bad\n"}` + "\n" +
		`{"ImportPath":"q [q.test]","Action":"build-fail"}` + "\n" +
		`{"Action":"fail","Package":"q","FailedBuild":"q [q.test]"}` +
		"\n"
	run, err := ReadGoTestJSON(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(run.Failed, ",") != "q,q" {
		t.Fatalf("failed = %v", run.Failed)
	}
	for _, f := range run.Failed {
		if f == "" {
			t.Fatal("a failure has an empty name")
		}
	}
}

// TC-18, E-63: platform names are read the way go/build reads them.
func TestRound13PlatformNames(t *testing.T) {
	t.Parallel()
	bad := []string{"a_darwin.b_test.go", "x_plan9.y_test.go",
		"a_plan9_test.go", "a_linux_arm64_test.go",
		"a_darwin_amd64_test.go", "x_windows_386_test.go"}
	for _, p := range bad {
		if !goBadPlatformName(p) {
			t.Errorf("%s passed", p)
		}
	}
	good := []string{"a_test.go", "a_windows_test.go",
		"a_linux_amd64_test.go", "a_amd64_test.go", "plain.go",
		"bench_guard_linux_test.go", "keyacl_windows_test.go",
		"a_b_test.go", "a.darwin_test.go", "dir/A_Darwin_test.go",
		"x_Plan9_test.go"}
	for _, p := range good {
		if goBadPlatformName(p) {
			t.Errorf("%s refused", p)
		}
	}
}

// TC-18, E-64: Go files where go test ./... never looks, and a nested
// go.mod, are refused; the root go.mod and normal files pass.
func TestRound13GoLayout(t *testing.T) {
	t.Parallel()
	bad := []string{"internal/gate/testdata/x_test.go",
		"vendor/a/b.go", "internal/_old/x_test.go",
		"internal/.hidden/x.go", "internal/gate/_x_test.go",
		"internal/gate/.x_test.go", "tools/go.mod"}
	for _, p := range bad {
		r := &Report{}
		CheckGoLayout(Entry{Path: p}, r)
		if r.OK() {
			t.Errorf("%s passed", p)
		}
	}
	good := []string{"go.mod", "internal/gate/x_test.go",
		"cmd/lm-gate/main.go", "internal/gate/testdata.md",
		"docs/_notes.md"}
	for _, p := range good {
		r := &Report{}
		CheckGoLayout(Entry{Path: p}, r)
		if !r.OK() {
			t.Errorf("%s refused: %+v", p, r.Findings)
		}
	}
	r := &Report{}
	CheckGoLayout(Entry{Path: "vendor/a.go", Deleted: true}, r)
	if !r.OK() {
		t.Error("a deleted file was refused")
	}
}

// TC-18: only the exact line //go:build integration is allowed.
func TestRound13IntegrationExact(t *testing.T) {
	t.Parallel()
	for _, bad := range []string{
		" //go:build integration\npackage x\n",
		"//go:build integration \npackage x\n",
		"//go:build  integration\npackage x\n",
	} {
		if _, m, _ := goTestFileFinding("a_test.go",
			[]byte(bad)); m == "" {
			t.Errorf("passed: %q", bad)
		}
	}
}
