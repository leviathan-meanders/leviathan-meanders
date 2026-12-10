// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func checkSup(p, body string) *Report {
	r := &Report{}
	CheckSuppressions(Entry{Path: p, Content: []byte(body)}, r)
	return r
}

// TC-115 round 6: header comments, quoted keys, and multi-line values
// cannot hide a Cargo lint; unquoted RUSTFLAGS assignments are caught.
func TestSuppressionFormsRound6(t *testing.T) {
	bad := map[string]string{
		"a/Cargo.toml": "[lints] # note\nrust.dead_code = \"allow\"\n",
		"b/Cargo.toml": "[workspace.lints] #x\nrust.x = \"allow\"\n",
		"c/Cargo.toml": "[package]\n[lints.rust] # a = b\nx = \"allow\"\n",
		"d/Cargo.toml": "[\"lints\".rust]\nunused = \"allow\"\n",
		"e/Cargo.toml": "\"lints\".clippy.all = \"allow\"\n",
		"f/Cargo.toml": "[workspace.\"lints\"]\nrust.x = 'expect'\n",
		"g/Cargo.toml": "[ lints .\trust ]\nx = \"allow\"\n",
		"h/Cargo.toml": "[lints.rust]\ncfg = [\n  'a',\n]\nx = \"allow\"\n",
		"w.yml":        "run: RUSTFLAGS=-Awarnings cargo build\n",
		"s.sh":         "export CARGO_ENCODED_RUSTFLAGS=-Adead_code\n",
		"t.sh":         "RUSTDOCFLAGS=--cap-lints=warn cargo doc\n",
		"q.sh":         "RUSTFLAGS=-Dwarnings cargo build\n",
		// Multi-line strings are refused outright (fail closed).
		"m/Cargo.toml": "[package]\ndescription = \"\"\"\n[lints]\n" +
			"\"\"\"\nx = \"allow\"\n",
	}
	for p, body := range bad {
		if checkSup(p, body).OK() {
			t.Errorf("%s must fail: %q", p, body)
		}
	}
	good := map[string]string{
		"b/Cargo.toml": "[package]\nmeta = [\n  \"[lints]\",\n]\n" +
			"x = \"allow\"\n",
		"c/Cargo.toml": "[package] # [lints]\nname = \"allow\"\n",
		"d/Cargo.toml": "[lints.rust]\nunsafe_code = \"forbid\" # allow\n",
		"config.toml":  "[build]\nrustflags = [\"-C\", \"link-arg=-all\"]\n",
		"r.sh":         "export GOFLAGS=\n",
	}
	for p, body := range good {
		if r := checkSup(p, body); !r.OK() {
			t.Errorf("%s must pass: %+v", p, r.Findings)
		}
	}
}

// Every blocked form names its token, including Cargo lints and long
// command lines.
func TestSuppressionMessagesNameTheToken(t *testing.T) {
	cases := map[string][2]string{
		"Cargo.toml": {"[lints.rust]\ndead_code = \"allow\"\n",
			`"lints.rust.dead_code" is set to "allow"`},
		"a.rs": {"#[cfg_attr(feature = \"x\", allow(dead_code))]\n",
			`"#[cfg_attr(feature`},
		"w.yml": {"env:\n  RUSTFLAGS: -A clippy::all\n",
			"may only be cleared"},
	}
	for p, c := range cases {
		r := checkSup(p, c[0])
		if r.OK() || !strings.Contains(r.Findings[0].Rule, c[1]) {
			t.Errorf("%s: want %s in %+v", p, c[1], r.Findings)
		}
	}
}

// TC-116 round 6: a path staged and restored between the reads
// changes ls-files even when the two diffs match.
func TestSameReads(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	writeFile(t, filepath.Join(dir, "a"), "a\n")
	writeFile(t, filepath.Join(dir, "b"), "b\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "x")
	diff, err := git(dir, "diff", "--cached", "--raw", "-z",
		"--no-renames", "--no-abbrev")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "b"), "b2\n")
	runGit(t, dir, "add", "b")
	files, err := git(dir, "ls-files", "-s", "-z")
	if err != nil {
		t.Fatal(err)
	}
	if err := sameReads(dir, diff, files); err == nil {
		t.Fatal("a diff that moved must fail")
	}
	writeFile(t, filepath.Join(dir, "b"), "b\n")
	runGit(t, dir, "add", "b")
	if !errors.Is(sameReads(dir, diff, files), errIndexMoved) {
		t.Fatal("a path staged and restored must fail")
	}
	again, _ := git(dir, "ls-files", "-s", "-z")
	if err := sameReads(dir, diff, again); err != nil {
		t.Fatalf("a still index must pass: %v", err)
	}
	if sameReads(t.TempDir(), diff, again) == nil {
		t.Error("outside a repository must fail")
	}
}

// The path parser refuses bad records and trees past the cap.
func TestFillPaths(t *testing.T) {
	rec := func(p string) string {
		return "100644 " + strings.Repeat("a", 64) + " 0\t" + p + "\x00"
	}
	idx := &Index{}
	if err := fillPaths(idx, rec("x")+rec("y"), 1, 2); err != nil {
		t.Fatal(err)
	}
	if idx.SHAs["x"] != strings.Repeat("a", 64) || !idx.Paths["y"] {
		t.Fatalf("got %+v", idx)
	}
	if fillPaths(idx, rec("x")+rec("y")+rec("z"), 1, 2) == nil {
		t.Error("3 paths with a cap of 2 must fail")
	}
	for _, bad := range []string{"no tab\x00", "1 2\tp\x00",
		"1 2 3\t\x00"} {
		if fillPaths(idx, bad, 1, 2) == nil {
			t.Errorf("%q must fail", bad)
		}
	}
}

// The cache walk passes on a vanished path, stops on a read error,
// and refuses a cache path that is a file.
func TestCacheWalkErrors(t *testing.T) {
	c := &cacheScan{r: &Report{}, maxEntries: 10}
	if c.visit("x", nil, fs.ErrNotExist) != nil {
		t.Error("a vanished path must be skipped")
	}
	boom := errors.New("boom")
	if !errors.Is(c.visit("x", nil, boom), boom) {
		t.Error("a read error must stop the walk")
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".cache"), "x")
	r := &Report{}
	if _, ok := cacheDir(root, r); ok || r.OK() {
		t.Error("a file named .cache must fail")
	}
	if err := os.Remove(filepath.Join(root, ".cache")); err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	if p, ok := cacheDir(root, r); !ok || p == "" {
		t.Errorf("a missing cache folder is created: %+v", r.Findings)
	}
}
