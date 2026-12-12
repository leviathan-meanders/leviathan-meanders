// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// TestPushInputMustBeObjectIDs covers TC-113: a full-length ID that is
// not lowercase hex, or looks like an option, is refused.
func TestPushInputMustBeObjectIDs(t *testing.T) {
	good := strings.Repeat("a", 64)
	ids := []string{
		strings.Repeat("g", 40),
		strings.ToUpper(strings.Repeat("ab", 32)),
		"--all" + strings.Repeat("0", 35),
	}
	for _, id := range ids {
		for _, line := range []string{
			"refs/heads/main " + id + " refs/heads/main " + good,
			"refs/heads/main " + good + " refs/heads/main " + id,
		} {
			err := verifyPushLine(t.TempDir(), line, nil)
			if err == nil || err.Error() != "bad pre-push input" {
				t.Errorf("%q: want bad pre-push input, got %v",
					line, err)
			}
		}
	}
	if !isObjectID(strings.Repeat("0", 40)) || !isObjectID(good) {
		t.Error("SHA-1 and SHA-256 IDs must pass")
	}
}

func TestSecretNearMissPasses(t *testing.T) {
	r := &Report{}
	CheckSecrets(Entry{Path: "x.txt",
		Content: []byte("disk-abcdefghij0123456789xyz\n")}, r)
	if !r.OK() {
		t.Errorf("a word ending in sk- is not a key: %+v", r.Findings)
	}
}

func TestWriteAtomic(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.json")
	if err := writeAtomic(p, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil || string(b) != "{}" {
		t.Fatalf("got %q, %v", b, err)
	}
	if err := writeAtomic(filepath.Join(p, "x"), nil); err == nil {
		t.Error("a bad folder must fail")
	}
}

func TestHiddenFlag(t *testing.T) {
	cases := map[string]bool{
		"": true, "H": true, "h ": true, "S x": true, "h x": true,
		"H x": false,
	}
	for rec, want := range cases {
		if _, got := hiddenFlag(rec); got != want {
			t.Errorf("%q: hidden=%v, want %v", rec, got, want)
		}
	}
	if name, _ := hiddenFlag("S a/b.go"); name != "a/b.go" {
		t.Errorf("name: %q", name)
	}
}

func TestSameIndex(t *testing.T) {
	idx := &Index{
		Entries: []Entry{{Path: "a", NewSHA: "1", NewMode: "100644"},
			{Path: "d", Deleted: true}},
		Paths: map[string]bool{"a": true},
		SHAs:  map[string]string{"a": "1"},
		Modes: map[string]string{"a": "100644"},
	}
	if err := sameIndex(idx); err != nil {
		t.Fatal(err)
	}
	idx.SHAs["a"] = "2"
	if sameIndex(idx) == nil {
		t.Error("a changed blob must fail")
	}
	idx.SHAs["a"] = "1"
	idx.Paths["d"] = true
	if sameIndex(idx) == nil {
		t.Error("a deleted path that came back must fail")
	}
}

// TestCachePrunesPastTheEntryCap: old files after the entry cap are
// still pruned, and the cap counts only kept entries.
func TestCachePrunesPastTheEntryCap(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	for i := 0; i < 6; i++ {
		p := filepath.Join(cache, "f"+string(rune('a'+i)))
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if i >= 2 {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
	}
	r := &Report{}
	checkCache(root, r, maxCacheBytes, 4)
	if !r.OK() {
		t.Fatalf("2 kept files plus the root fit in 4: %+v", r.Findings)
	}
	left, err := os.ReadDir(cache)
	if err != nil || len(left) != 2 {
		t.Fatalf("want 2 files left, got %d, %v", len(left), err)
	}
}

// TestSuppressionForms: every suppression form a reviewer found is
// caught, and a cargo-deny policy value is not.
func TestSuppressionForms(t *testing.T) {
	bad := map[string]string{
		"a.rs":               "# [allow(dead_code)]\n",
		"b.rs":               "# ! [allow(unused)]\n",
		"c.rs":               "#[rustfmt::skip]\nfn f() {}\n",
		"d/Cargo.toml":       "[lints.rust]\nunused = 'allow'\n",
		"e/Cargo.toml":       "[workspace.lints.clippy]\nall = { level = 'allow' }\n",
		".cargo/config.toml": "[build]\nrustflags = ['-A', 'warnings']\n",
		"f/config.toml":      "[build]\nrustflags = \"-D warnings -A unused\"\n",
		"g/config.toml":      "[build]\nrustflags = [\"--allow=dead_code\"]\n",
		"h/config.toml":      "[build]\nrustflags = [\n  \"-D\",\n  \"-A\",\n]\n",
		"w.yml":              "env:\n  RUSTFLAGS: -A warnings\n",
	}
	for p, body := range bad {
		r := &Report{}
		CheckSuppressions(Entry{Path: p, Content: []byte(body)}, r)
		if r.OK() {
			t.Errorf("%s must fail: %q", p, body)
		}
	}
	good := map[string]string{
		"deny.toml": "[bans]\nwildcards = \"allow\"\n",
		"x.yml":     "run: git log -A\n",
		"y.rs":      "fn allow_list() {}\n",
	}
	for p, body := range good {
		r := &Report{}
		CheckSuppressions(Entry{Path: p, Content: []byte(body)}, r)
		if !r.OK() {
			t.Errorf("%s must pass: %+v", p, r.Findings)
		}
	}
}

// TestBDDMessagesMatchTheGate keeps spec 00's quoted messages and the
// gate's real messages in step, for every check that is built.
func TestBDDMessagesMatchTheGate(t *testing.T) {
	spec, err := os.ReadFile(filepath.Join("..", "..", "specs",
		"00-gates.md"))
	if err != nil {
		t.Fatal(err)
	}
	src := ""
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src += string(b)
	}
	space := regexp.MustCompile(`\s+`)
	flat := space.ReplaceAllString(string(spec), " ")
	cases := map[string][2]string{
		"BDD-01": {"file type is banned", "file type is banned"},
		"BDD-05": {"no review receipt for this tree",
			"no review receipt for this tree"},
		"BDD-06": {"the review receipt is stale",
			"the review receipt is stale"},
		"BDD-07": {"the adversarial session must differ from the author",
			"the adversarial session must differ from the author"},
		"BDD-08": {"missing section 6", "missing section %d"},
		// BDD-13 has no quoted gate message. Its spec text is the
		// case title, and the gate names the six canaries.
		"BDD-13": {"Reviewers start in two waves.", "canaryNames"},
		"BDD-15": {"cache is 4100000000 bytes; limit is 4000000000",
			"cache is %d bytes; limit is %d"},
	}
	for id, c := range cases {
		at := strings.Index(flat, "**"+id+":")
		end := strings.Index(flat[at+2:], "**BDD-")
		if at < 0 || end < 0 {
			t.Fatalf("%s not found", id)
		}
		section := flat[at : at+2+end]
		// A case with a quoted message must carry it in the spec. A
		// case with no message (BDD-13) must carry its title.
		if !strings.Contains(section, `"`+c[0]) &&
			!strings.Contains(section, "**"+id+": "+c[0]+"**") {
			t.Errorf("%s must quote or be titled %q", id, c[0])
		}
		if !strings.Contains(src, c[1]) {
			t.Errorf("%s: the gate never has %q", id, c[1])
		}
	}
}

// TC-115 round 5: every Cargo lint form and command-line flag form.
func TestSuppressionFormsRound5(t *testing.T) {
	bad := map[string]string{
		"a/Cargo.toml": "lints.clippy.all = \"allow\"\n",
		"b/Cargo.toml": "lints = { clippy = { all = \"allow\" } }\n",
		"c/Cargo.toml": "[lints.rust]\nunexpected_cfgs = { level = \"warn\"," +
			" check-cfg = ['cfg(x)'] }\ndead_code = \"allow\"\n",
		"d/Cargo.toml": "[workspace]\nlints.rust.x = \"expect\"\n",
		"e/Cargo.toml": "[ lints . rust ]\ny = 'allow'\n",
		// Plain command lines in scripts and workflows are left to
		// the owner review of the pinned files (REQ-00-104).
		"u.yml": "env:\n  RUSTFLAGS: >-\n    -D warnings\n    -A dead_code\n",
	}
	for p, body := range bad {
		r := &Report{}
		CheckSuppressions(Entry{Path: p, Content: []byte(body)}, r)
		if r.OK() {
			t.Errorf("%s must fail: %q", p, body)
		}
	}
	good := map[string]string{
		"deny.toml":    "[licenses]\nallow = [\"MIT\"]\n[bans]\nx = \"allow\"\n",
		"f/Cargo.toml": "[lints.rust]\nunsafe_code = \"forbid\"\n",
		"g/Cargo.toml": "[package]\nname = \"allow\"\n",
		"r.sh":         "cargo test --all-targets\n",
		"q.yml":        "run: cargo clippy -- -D warnings\n",
	}
	for p, body := range good {
		r := &Report{}
		CheckSuppressions(Entry{Path: p, Content: []byte(body)}, r)
		if !r.OK() {
			t.Errorf("%s must pass: %+v", p, r.Findings)
		}
	}
}

// The failure names the token and tells a beginner what to do.
func TestSuppressionMessageNamesTheToken(t *testing.T) {
	r := &Report{}
	CheckSuppressions(Entry{Path: "a.rs",
		Content: []byte("#[allow(dead_code)]\n")}, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "#[allow(") ||
		r.Findings[0].Fix != suppressFix {
		t.Fatalf("got %+v", r.Findings)
	}
}

// TC-117 round 5: old empty folders removed by the prune do not count.
func TestCacheRemovedFoldersDoNotCount(t *testing.T) {
	root := t.TempDir()
	cache := filepath.Join(root, ".cache")
	old := time.Now().Add(-8 * 24 * time.Hour)
	for i := 0; i < 5; i++ {
		p := filepath.Join(cache, "d"+string(rune('a'+i)))
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, old, old); err != nil {
			t.Fatal(err)
		}
	}
	r := &Report{}
	// 6 entries are seen (root + 5); only the root is kept.
	checkCache(root, r, maxCacheBytes, 4)
	if !r.OK() {
		t.Fatalf("only the root is kept: %+v", r.Findings)
	}
	if left, _ := os.ReadDir(cache); len(left) != 0 {
		t.Fatalf("old empty folders must go, %d left", len(left))
	}
}

// TC-116 round 5: the staged diff must read the same twice. A path
// staged between the two reads changes it, even when that path was
// unchanged at the first read.
func TestSameDiff(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.invalid")
	runGit(t, dir, "config", "user.name", "t")
	for _, n := range []string{"a", "b"} {
		writeFile(t, filepath.Join(dir, n), n+"\n")
	}
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "x")
	writeFile(t, filepath.Join(dir, "a"), "a2\n")
	runGit(t, dir, "add", "a")
	first, err := git(dir, "diff", "--cached", "--raw", "-z",
		"--no-renames", "--no-abbrev")
	if err != nil {
		t.Fatal(err)
	}
	if err := sameDiff(dir, first); err != nil {
		t.Fatalf("an unchanged index must pass: %v", err)
	}
	writeFile(t, filepath.Join(dir, "b"), "b2\n")
	runGit(t, dir, "add", "b")
	if !errors.Is(sameDiff(dir, first), errIndexMoved) {
		t.Fatal("a path staged between the reads must fail")
	}
}
