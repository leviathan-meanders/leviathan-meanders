// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRaw(t *testing.T) {
	sha := strings.Repeat("a", 64)
	cases := []struct {
		raw    string
		path   string
		status string
		fail   bool
	}{
		{":100644 100644 " + sha + " " + sha + " M\x00a.go\x00",
			"a.go", "M", false},
		{":000000 100644 " + sha + " " + sha + " A\x00b.go\x00",
			"b.go", "A", false},
		{":100644 000000 " + sha + " " + sha + " D\x00c.go\x00",
			"c.go", "D", false},
		{":100644 120000 " + sha + " " + sha + " T\x00d\x00",
			"d", "T", false},
		{":100644 100644 " + sha + " " + sha + " U\x00e\x00",
			"e", "U", true},
		{":100644 100644 " + sha + " " + sha + " X\x00f\x00",
			"f", "X", true},
	}
	for _, c := range cases {
		entries, err := parseRaw(c.raw)
		if c.fail {
			if err == nil {
				t.Errorf("%s: expected error", c.status)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", c.status, err)
			continue
		}
		if len(entries) != 1 || entries[0].Path != c.path ||
			entries[0].Status != c.status {
			t.Errorf("%s: bad entry %+v", c.status, entries)
		}
	}
}

func TestParseRawGitlink(t *testing.T) {
	sha := strings.Repeat("b", 64)
	raw := ":000000 160000 " + sha + " " + sha + " A\x00sub\x00"
	entries, err := parseRaw(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !entries[0].Binary {
		t.Fatal("gitlink should be marked binary")
	}
}

func TestLoadIndex(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "--object-format=sha256")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	writeFile(t, filepath.Join(dir, "a.txt"), "one\n")
	writeFile(t, filepath.Join(dir, "c.txt"), "gone\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "one")
	writeFile(t, filepath.Join(dir, "a.txt"), "two\n")
	writeFile(t, filepath.Join(dir, "b.png"), "\x00\x01\x02")
	runGit(t, dir, "rm", "-q", "c.txt")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 3 {
		t.Fatalf("want 3 entries, got %d", len(idx.Entries))
	}
	found := map[string]Entry{}
	for _, e := range idx.Entries {
		found[e.Path] = e
	}
	a := found["a.txt"]
	if string(a.Content) != "two\n" || a.Status != "M" {
		t.Fatalf("bad modify entry: %+v", a)
	}
	if found["c.txt"].Status != "D" ||
		!found["c.txt"].Deleted {
		t.Fatal("missing delete entry")
	}
	b := found["b.png"]
	if !b.Binary || string(b.Content) != "\x00\x01\x02" {
		t.Fatalf("binary content should be read for scanning: %+v",
			b)
	}
	if idx.Modes["a.txt"] != "100644" {
		t.Fatalf("bad mode: %q", idx.Modes["a.txt"])
	}
	if idx.SHAs["a.txt"] == "" {
		t.Fatal("missing blob SHA")
	}
	if idx.Paths["c.txt"] {
		t.Fatal("deleted path is still listed")
	}
}

func TestLoadIndexEmpty(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 0 {
		t.Fatalf("want no entries, got %d", len(idx.Entries))
	}
}

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	t.Chdir(dir)
	got, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err = filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestRootOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if _, err := Root(); err == nil {
		t.Fatal("outside a repository should fail")
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git",
		append([]string{"-C", dir}, args...)...)
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}
