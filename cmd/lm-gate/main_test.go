// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"leviathan-meanders/internal/gate"
)

func TestResultCode(t *testing.T) {
	cases := []struct {
		name     string
		fail     bool
		verified bool
		want     int
	}{
		{"clean and signed", false, true, 0},
		{"clean but unsigned", false, false, 2},
		{"failed checks", true, false, 1},
		{"failed checks and signed", true, true, 1},
	}
	for _, c := range cases {
		r := &gate.Report{}
		if c.fail {
			r.Fail("x", 0, "rule", "fix")
		}
		if got := resultCode(r, c.verified); got != c.want {
			t.Errorf("%s: got %d want %d",
				c.name, got, c.want)
		}
	}
}

// The scan command refuses text past the document cap instead of
// reading it all into memory.
func TestScanRefusesHugeInput(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "big")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.Truncate(int64(gate.MaxScanBytes) + 1); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()
	if got := scan(t.TempDir()); got != 1 {
		t.Fatalf("got %d want 1", got)
	}
}

// TC-18, REQ-00-084: lm-gate gotest refuses a skipped test from the
// official run's -json file, passes a clean run, and fails closed on
// a bad call, a missing file, and an unreadable stream.
func TestGoTestCommand(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	skip := write("skip.json",
		`{"Action":"skip","Package":"a","Test":"TestX"}`+"\n")
	clean := write("clean.json",
		`{"Action":"run","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a","Test":"TestX"}`+"\n"+
			`{"Action":"pass","Package":"a"}`+"\n")
	nofiles := write("nofiles.json",
		`{"Action":"skip","Package":"b"}`+"\n")
	empty := write("empty.json", "")
	bad := write("bad.json", "not json\n")
	missing := write("missing.json",
		`{"Action":"run","Package":"a","Test":"TestY"}`+"\n"+
			`{"Action":"pass","Package":"a"}`+"\n")
	write("go.mod", "module a\n\ngo 1.27\n")
	write("a_test.go", "package a\n\nimport \"testing\"\n\n"+
		"func TestX(t *testing.T) {}\n")
	for _, g := range [][]string{{"init", "-q"},
		{"add", "go.mod", "a_test.go"}} {
		cmd := exec.Command("git", append([]string{"-C", dir}, g...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", g, err, out)
		}
	}
	cases := []struct {
		args []string
		want int
	}{
		{[]string{skip}, 1},
		{[]string{clean}, 0},
		{[]string{"--tags", "integration", clean}, 0},
		{[]string{missing}, 1},
		{[]string{bad}, 1},
		{[]string{nofiles}, 1},
		{[]string{empty}, 1},
		{[]string{filepath.Join(dir, "none.json")}, 1},
		{nil, 64},
		{[]string{clean, skip}, 64},
	}
	for _, c := range cases {
		if got := goTest(dir, c.args); got != c.want {
			t.Errorf("goTest(%v) = %d, want %d", c.args, got, c.want)
		}
	}
	if got := run([]string{"--root", dir, "gotest", clean}); got != 0 {
		t.Errorf("run gotest = %d, want 0", got)
	}
}
