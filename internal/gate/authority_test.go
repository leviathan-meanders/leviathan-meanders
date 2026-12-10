// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TC-115, E-41: the flag-name rule refuses a line that names a Rust or Go
// flag variable, unless the line only clears it. It runs on .sh,
// .bash, Git hooks, .yml, and .yaml files.
func TestFlagNameRule(t *testing.T) {
	runRound9(t, []round9Case{
		{"a.sh", "export GOFLAGS=\n", ""},
		{"a.sh", "GOFLAGS=-skip=x go test ./...\n", r9Name},
		{"a.sh", "# RUSTFLAGS are set by the pinned run\n", r9Name},
		{"a.bash", "#!/usr/bin/env bash\nexport RUSTFLAGS=-Aw\n",
			r9Name},
		{"a.bash", "unset RUSTFLAGS\n", ""},
		{".githooks/pre-push", "RUSTC_BOOTSTRAP=1 cargo b\n", r9Name},
		{".github/actions/x/action.yaml", "env:\n  GOFLAGS: x\n",
			r9Name},
		{"ci.yml", "steps:\n  - run: go vet ./...\n", ""},
		{"a.sh", "cargo clippy -- -D warnings\n", ""},
		{"notes.txt", "RUSTFLAGS=-Aw\n", ""},
	})
	r := checkSup("x.sh", "echo\nexport GOFLAGS=x\n")
	if r.OK() || r.Findings[0].Line != 2 ||
		r.Findings[0].Fix != flagNameFix {
		t.Fatalf("want line 2 with the clear fix, got %+v", r.Findings)
	}
}

// TC-58: .bash files are scanned source, never silently skipped.
func TestBashIsScannedSource(t *testing.T) {
	for _, p := range []string{"a.bash", "a.sh", ".githooks/x"} {
		if !IsShell(p) || !IsSource(p) {
			t.Errorf("%s must be a scanned shell source", p)
		}
	}
	if IsShell("a.bashrc") || IsShell(".githooks/a.b") {
		t.Error("only .sh, .bash, and hooks are shell")
	}
	if !allowedExt["bash"] {
		t.Error(".bash must be an allowed extension")
	}
	r := &Report{}
	CheckShebang(Entry{Path: "a.bash", Content: []byte("echo\n")}, r)
	if r.OK() {
		t.Error("a .bash file needs a Bash shebang")
	}
}

// TC-118, E-43, E-44: a tracked script or workflow the owner never pinned is
// refused, and a pinned one that changed is refused too.
func TestUnpinnedScriptRefused(t *testing.T) {
	dir := buildFixture(t)
	pins := filepath.Join(vaultOverride, "policy", "gate-pins.txt")
	for _, rel := range []string{"tools/run.sh", "x/y.bash",
		"scripts/notes.txt", ".github/workflows/a.yml",
		".github/actions/a/action.yml"} {
		writeAt(t, dir, rel, "#!/usr/bin/env bash\n")
		runGit(t, dir, "add", "-A")
		idx, err := LoadIndex(dir)
		if err != nil {
			t.Fatal(err)
		}
		r := &Report{}
		CheckGatePins(dir, idx, r)
		if r.OK() || r.Findings[0].Rule != unpinnedMsg ||
			r.Findings[0].Fix != unpinnedFix {
			t.Fatalf("%s: want the unpinned finding, got %+v", rel,
				r.Findings)
		}
		appendPin(t, pins, idx.SHAs[rel]+"  "+rel+"\n")
		r = &Report{}
		CheckGatePins(dir, idx, r)
		if !r.OK() {
			t.Fatalf("%s: a pinned file must pass: %+v", rel,
				r.Findings)
		}
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	idx.SHAs["tools/run.sh"] = strings.Repeat("0", 64)
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() || r.Findings[0].Rule != "a pinned CI file changed" {
		t.Fatalf("a changed pinned script must fail: %+v", r.Findings)
	}
}

// appendPin adds one line to the vault pin list.
func appendPin(t *testing.T, pins, line string) {
	t.Helper()
	f, err := os.OpenFile(pins, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(line); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// TC-118: pinFinding covers each kind of path.
func TestPinFinding(t *testing.T) {
	pins := map[string]string{"internal/gate/a.go": "1",
		"scripts/a.sh": "2"}
	cases := []struct {
		path, sha, want string
	}{
		{"internal/gate/a.go", "1", ""},
		{"internal/gate/a.go", "9", "gate source changed"},
		{"internal/gate/b.go", "1", "an unlisted gate file"},
		{"scripts/a.sh", "2", ""},
		{"scripts/a.sh", "9", "a pinned CI file changed"},
		{"scripts/b.sh", "2", unpinnedMsg},
		{"README.md", "2", ""},
	}
	for _, c := range cases {
		got, _ := pinFinding(c.path, c.sha, "100644", pins)
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s %s: got %q, want %q", c.path, c.sha, got, c.want)
		}
	}
}

// TC-119: the TOML reader, the flag-name rule, and the Rust reader
// are linear: 600 KB inputs that were quadratic before finish fast.
// Each case builds a 100 KB and a 600 KB input from the same pattern,
// both of which pass, and compares their times, so a slow machine does
// not fail it: linear work grows about 6 times, quadratic about 36.
func TestReadersAreLinear(t *testing.T) {
	cases := []struct {
		path string
		make func(n int) string
	}{
		{"Cargo.toml", linearTOML}, {"x.sh", linearShell},
		{"x.yml", linearLongLine}, {"x.rs", linearRust},
	}
	for _, c := range cases {
		small, big := c.make(100000), c.make(600000)
		for _, body := range []string{small, big} {
			if r := checkSup(c.path, body); !r.OK() {
				t.Fatalf("%s must pass: %+v", c.path, r.Findings)
			}
		}
		little := max(fastestRun(c.path, small), time.Millisecond)
		if large := fastestRun(c.path, big); large > 18*little {
			t.Errorf("%s: 600 KB took %v, 100 KB took %v; not linear",
				c.path, large, little)
		}
	}
}

// linearTOML is a dotted header one sixth of n long, then key lines.
func linearTOML(n int) string {
	var b strings.Builder
	b.WriteString("[" + strings.Repeat("a.", n/12) + "a]\n")
	for b.Len() < n {
		b.WriteString("k = { x = { y = 1 } }\nm = { a + 1 }\n")
	}
	return b.String()
}

func linearShell(n int) string {
	var b strings.Builder
	for b.Len() < n {
		b.WriteString("export GOFLAGS=\necho rustc_x my_rustc\n")
	}
	return b.String()
}

func linearLongLine(n int) string {
	return strings.Repeat("xrustc", n/6) + "\n"
}

func linearRust(n int) string {
	var b strings.Builder
	for b.Len() < n {
		b.WriteString("#[cfg(test)]\n#[cfg_attr(test, derive(D))]\n")
	}
	return b.String()
}

// fastestRun times the check three times and keeps the fastest, so
// one slow moment on a shared machine does not decide the result.
func fastestRun(path, body string) time.Duration {
	best := time.Duration(1<<63 - 1)
	for i := 0; i < 3; i++ {
		start := time.Now()
		checkSup(path, body)
		if d := time.Since(start); d < best {
			best = d
		}
	}
	return best
}
