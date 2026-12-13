// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TC-18, REQ-00-084: the official go test -json run is the skip
// authority. A skip with any receiver name, or through a method
// value, is one skip event with a test name, so it is refused by
// name; a package with no test files is refused with "ran no tests"
// (E-63).
func TestGoTestJSONSkips(t *testing.T) {
	t.Parallel()
	stream := strings.Join([]string{
		`{"Action":"start","Package":"a"}`,
		`{"Action":"run","Package":"a","Test":"TestX"}`,
		`{"Action":"output","Package":"a","Test":"TestX",` +
			`"Output":"x.Skip called\n"}`,
		`{"Action":"skip","Package":"a","Test":"TestX"}`,
		`{"Action":"skip","Package":"a","Test":"TestY/sub"}`,
		`{"Action":"output","Package":"b",` +
			`"Output":"? b [no test files]\n"}`,
		`{"Action":"skip","Package":"b"}`,
		``,
		`{"Action":"pass","Package":"a"}`,
	}, "\n")
	run, err := ReadGoTestJSON(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a TestX", "a TestY/sub"}
	if strings.Join(run.Skipped, ",") != strings.Join(want, ",") {
		t.Fatalf("skipped = %v, want %v", run.Skipped, want)
	}
	r := &Report{}
	GoTestVerdict(run, r)
	if len(r.Findings) != 3 || r.Findings[0].Path != "a TestX" ||
		!strings.Contains(r.Findings[0].Rule, "skipped") ||
		r.Findings[2].Path != "b" ||
		!strings.Contains(r.Findings[2].Rule, "ran no tests") {
		t.Fatalf("want two skips and package b with no tests, got %+v",
			r.Findings)
	}
}

// TC-18: failures keep their output; build output is always kept.
func TestGoTestJSONFailures(t *testing.T) {
	t.Parallel()
	stream := `{"Action":"output","Package":"a","Test":"TestF",` +
		`"Output":"boom\n"}` + "\n" +
		`{"Action":"output","Package":"a","Test":"TestP",` +
		`"Output":"quiet\n"}` + "\n" +
		`{"Action":"pass","Package":"a","Test":"TestP"}` + "\n" +
		`{"Action":"fail","Package":"a","Test":"TestF"}` + "\n" +
		`{"Action":"build-output","Output":"x.go:1: bad\n"}` + "\n" +
		`{"ImportPath":"c [c.test]","Action":"build-fail"}` + "\n" +
		`{"Action":"fail","Package":"c","FailedBuild":"c [c.test]"}` +
		"\n" +
		`{"Action":"fail","Package":"a"}` + "\n"
	run, err := ReadGoTestJSON(strings.NewReader(stream))
	if err != nil {
		t.Fatal(err)
	}
	if run.Output != "boom\nx.go:1: bad\n" {
		t.Fatalf("output = %q", run.Output)
	}
	if strings.Join(run.Failed, ",") != "a TestF,c,c,a" {
		t.Fatalf("failed = %v", run.Failed)
	}
	r := &Report{}
	GoTestVerdict(run, r)
	if len(r.Findings) != 4 || !strings.Contains(r.Findings[0].Rule,
		"failed in the official run") {
		t.Fatalf("want four failures, got %+v", r.Findings)
	}
}

// repeatReader yields one line forever.
type repeatReader struct{ line []byte }

func (r repeatReader) Read(p []byte) (int, error) {
	n := 0
	for n+len(r.line) <= len(p) {
		n += copy(p[n:], r.line)
	}
	if n == 0 {
		return copy(p, r.line), nil
	}
	return n, nil
}

// TC-18: the reader fails closed on a bad line, a line past its cap,
// a stream past its cap, and a read error.
func TestGoTestJSONFailsClosed(t *testing.T) {
	t.Parallel()
	bad := []io.Reader{
		strings.NewReader("{\"Action\":\"pass\"}\nnot json\n"),
		strings.NewReader(`{"Action":1}`),
		io.MultiReader(strings.NewReader(`{"Output":"`),
			io.LimitReader(repeatReader{[]byte("x")},
				maxGoTestLine+1)),
		repeatReader{[]byte(strings.Repeat(" ", 4095) + "\n")},
		io.MultiReader(strings.NewReader("{}\n"), errReader{}),
	}
	for i, r := range bad {
		if _, err := ReadGoTestJSON(r); err == nil {
			t.Errorf("case %d must fail closed", i)
		}
	}
}

// TC-18, REQ-00-084: a real go test -json run reports a skip through
// another receiver name and through a method value, which no text
// rule can see, and the reader refuses both by name.
func TestGoTestJSONRealRun(t *testing.T) {
	t.Parallel()
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("the go tool is needed: %v", err)
	}
	dir := t.TempDir()
	src := "package demo\n\nimport \"testing\"\n\n" +
		"func TestReceiver(x *testing.T) { x.Sk" + "ip(\"r\") }\n\n" +
		"func TestMethodValue(t *testing.T) {\n" +
		"\ts := t.Sk" + "ipNow\n\ts()\n}\n\n" +
		"func TestRuns(t *testing.T) {}\n"
	writeFile(t, filepath.Join(dir, "go.mod"), "module demo\n\ngo 1.27\n")
	writeFile(t, filepath.Join(dir, "demo_test.go"), src)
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
	got := strings.Join(run.Skipped, ",")
	if got != "demo TestReceiver,demo TestMethodValue" {
		t.Fatalf("skipped = %q", got)
	}
}
