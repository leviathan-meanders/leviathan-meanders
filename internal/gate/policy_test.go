// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path string
		fail bool
	}{
		{"main.go", false},
		{"docs/x.md", false},
		{"wp-plugin/x.php", false},
		{"bad" + "." + "ps1", true},
		{"bad.py", true},
		{"app.js", true},
		{"app.mjs", true},
		{"Dockerfile", true},
		{"compose.yaml", true},
		{"x.unknown", true},
		{"nul.md", true},
		{"con/sub/x.md", true},
		{"foo:bar.md", true},
		{"trail.", true},
		{"docs\\evil.md", true},
		{".cache/x.txt", true},
		{".env.example", false},
		{"NOTICE", false},
		{"docs/日本.md", false},
	}
	for _, c := range cases {
		r := &Report{}
		CheckName(Entry{Path: c.path}, r)
		if c.fail == r.OK() {
			t.Errorf("%s: want fail=%v: %v",
				c.path, c.fail, r.Findings)
		}
	}
}

func TestCheckNameDeleted(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckName(Entry{Path: "old.py", Deleted: true}, r)
	if !r.OK() {
		t.Fatalf("deleted file should pass: %v", r.Findings)
	}
}

func TestCheckPHP(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path string
		fail bool
	}{
		{"wp-plugin/x.php", false},
		{"xenforo-addon/y.php", false},
		{"x.php", true},
		{"WP-Plugin/z.php", true},
	}
	for _, c := range cases {
		r := &Report{}
		CheckPHP(Entry{Path: c.path}, r)
		if c.fail == r.OK() {
			t.Errorf("%s: want fail=%v", c.path, c.fail)
		}
	}
}

func TestCheckMode(t *testing.T) {
	t.Parallel()
	hook := Entry{Path: "scripts/hooks/pre-commit.sh", NewMode: "100644"}
	r := &Report{}
	CheckMode(hook, r)
	if r.OK() {
		t.Fatal("644 hook should fail")
	}
	hook.NewMode = "100755"
	r = &Report{}
	CheckMode(hook, r)
	if !r.OK() {
		t.Fatalf("755 hook should pass: %v", r.Findings)
	}
	for _, m := range []string{"120000", "160000"} {
		r = &Report{}
		CheckMode(Entry{Path: "x", NewMode: m}, r)
		if r.OK() {
			t.Fatalf("mode %s should fail", m)
		}
	}
	r = &Report{}
	CheckMode(Entry{Path: "x", TypeChanged: true}, r)
	if r.OK() {
		t.Fatal("type change should fail")
	}
}

func TestCheckModes(t *testing.T) {
	t.Parallel()
	idx := &Index{Modes: map[string]string{
		"scripts/hooks/pre-commit.sh": "100644",
		"scripts/gate.sh":             "100755",
	}}
	r := &Report{}
	CheckModes(idx, r)
	if r.OK() {
		t.Fatal("644 hook should fail")
	}
	idx.Modes["scripts/hooks/pre-commit.sh"] = "100755"
	r = &Report{}
	CheckModes(idx, r)
	if !r.OK() {
		t.Fatalf("all executable should pass: %v", r.Findings)
	}
	idx.Modes["internal/gate/x.go"] = "120000"
	r = &Report{}
	CheckModes(idx, r)
	if r.OK() {
		t.Fatal("a symlink anywhere in the index should fail")
	}
}

func TestCheckSize(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckSize(Entry{Path: "x.go", Size: maxCodeBytes + 1}, r)
	if r.OK() {
		t.Fatal("oversize code should fail")
	}
	r = &Report{}
	CheckSize(Entry{Path: "x.md", Size: maxCodeBytes + 1}, r)
	if !r.OK() {
		t.Fatalf("large doc should pass: %v", r.Findings)
	}
	r = &Report{}
	CheckSize(Entry{Path: "x.svg", Size: maxCodeBytes + 1}, r)
	if !r.OK() {
		t.Fatalf("large svg asset should pass: %v", r.Findings)
	}
	r = &Report{}
	CheckSize(Entry{Path: "x.png", Size: maxDocBytes + 1}, r)
	if r.OK() {
		t.Fatal("oversize asset should fail")
	}
}

func TestCheckRequired(t *testing.T) {
	t.Parallel()
	idx := &Index{Paths: map[string]bool{}}
	for _, p := range requiredFiles {
		idx.Paths[p] = true
	}
	r := &Report{}
	CheckRequired(idx, r)
	if !r.OK() {
		t.Fatalf("full set should pass: %v", r.Findings)
	}
	for _, p := range []string{"LICENSE", "scripts/hooks/commit-msg.sh"} {
		delete(idx.Paths, p)
		r = &Report{}
		CheckRequired(idx, r)
		if r.OK() {
			t.Fatalf("missing %s should fail", p)
		}
		idx.Paths[p] = true
	}
}

func TestCheckLicenseFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	apache := "Apache License\nVersion 2.0\n"
	writeFile(t, filepath.Join(dir, "LICENSE"), apache)
	r := &Report{}
	CheckLicenseFile(&Index{}, dir, r)
	if !r.OK() {
		t.Fatalf("Apache text should pass: %v", r.Findings)
	}
	writeFile(t, filepath.Join(dir, "LICENSE"), "GNU GPL\n")
	r = &Report{}
	CheckLicenseFile(&Index{}, dir, r)
	if r.OK() {
		t.Fatal("GPL text should fail")
	}
	idx := &Index{Entries: []Entry{{
		Path: "LICENSE", Content: []byte("GNU GPL\n"),
	}}}
	writeFile(t, filepath.Join(dir, "LICENSE"), apache)
	r = &Report{}
	CheckLicenseFile(idx, dir, r)
	if r.OK() {
		t.Fatal("a staged GPL license must fail")
	}
}

func TestCheckLicenseFileMissing(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckLicenseFile(&Index{}, t.TempDir(), r)
	if r.OK() {
		t.Fatal("missing LICENSE should fail")
	}
}

func TestCheckCaseDuplicates(t *testing.T) {
	t.Parallel()
	cases := []map[string]bool{
		{"foo": true, "Foo/bar.md": true},
		{"README.md": true, "readme.md": true},
		{"Docs/a.md": true, "docs/b.md": true},
	}
	for _, paths := range cases {
		r := &Report{}
		CheckCaseDuplicates(&Index{Paths: paths}, r)
		if r.OK() {
			t.Errorf("case collision should fail: %v", paths)
		}
	}
	idx := &Index{Paths: map[string]bool{
		"a.md": true, "b.md": true,
	}}
	r := &Report{}
	CheckCaseDuplicates(idx, r)
	if !r.OK() {
		t.Fatalf("clean paths should pass: %v", r.Findings)
	}
}

func TestCheckNameControl(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckName(Entry{Path: "bad\x1bname.md"}, r)
	if r.OK() {
		t.Fatal("control character should fail")
	}
	r = &Report{}
	CheckName(Entry{Path: "trail .md"}, r)
	if !r.OK() {
		t.Fatalf("inner space is allowed: %v", r.Findings)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}
