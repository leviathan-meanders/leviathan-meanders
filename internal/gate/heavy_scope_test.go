// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// E-107: exactly maxNeedPaths changed paths are read one by one; one
// more runs everything, over every package.
func TestScopeEntriesPathCap(t *testing.T) {
	t.Parallel()
	dirs := []string{"./a"}
	many := make([]Entry, maxNeedPaths+1)
	for i := range many {
		many[i] = Entry{Path: "docs/" + strconv.Itoa(i) + ".md",
			OldMode: "100644", NewMode: "100644"}
	}
	if s := scopeEntries(many[:maxNeedPaths], dirs, nil); s.Full ||
		len(s.Files) != maxNeedPaths {
		t.Fatalf("%d paths must be read one by one: %v %q",
			maxNeedPaths, s.Full, s.Reason)
	}
	s := scopeEntries(many, dirs, nil)
	if !s.Full || s.Reason != tooManyPaths || !slices.Equal(s.Dirs, dirs) ||
		len(s.Files) != maxNeedPaths+1 ||
		!strings.Contains(s.Output(), " and 19971 more") {
		t.Fatalf("%d paths must run everything: %+v", maxNeedPaths+1,
			s)
	}
}

// scopeRepo builds a small module: a, b imports a, c alone, c's test
// imports a, f imports b, g imports f (so g imports a only through b
// and f), e alone, and docs/x.md. It also commits one submodule
// pointer, so a test can remove one. It returns the folder and the
// base commit.
func scopeRepo(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "config", "user.email", "t@example.test")
	for p, body := range map[string]string{
		"go.mod":      "module example.com/m\n\ngo 1.22\n",
		"a/a.go":      "package a\n",
		"a/data.json": "{}\n",
		"b/b.go":      "package b\n\nimport _ \"example.com/m/a\"\n",
		"c/c.go":      "package c\n",
		"c/c_test.go": "package c\n\nimport _ \"example.com/m/a\"\n",
		"e/e.go":      "package e\n",
		"f/f.go":      "package f\n\nimport _ \"example.com/m/b\"\n",
		"g/g.go":      "package g\n\nimport _ \"example.com/m/f\"\n",
		"h/h1.go":     "package h\n\nimport _ \"example.com/m/a\"\n",
		"h/h2.go":     "package h\n\nimport _ \"example.com/m/e\"\n",
		"k/k.go": "//go:build never\n\npackage k\n\n" +
			"import _ \"example.com/m/a\"\n",
		"e/testdata/f.go": "package e\n",
		"docs/x.md":       "x\n",
	} {
		writeAt(t, dir, p, body)
	}
	commitAll(t, dir, "base")
	sub := filepath.Join(dir, "sub")
	runGit(t, dir, "init", "-q", sub)
	writeAt(t, sub, "s.md", "s\n")
	runGit(t, sub, "add", "-A")
	runGit(t, sub, "-c", "user.email=t@example.com", "-c",
		"user.name=t", "commit", "-q", "-m", "sub")
	sha := strings.TrimSpace(gitOut(t, sub, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	commitAll(t, dir, "submodule")
	return dir, strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
}

// scopeAfter commits one change and returns the push scope.
func scopeAfter(t *testing.T, change func(dir string)) HeavyScope {
	t.Helper()
	dir, base := scopeRepo(t)
	change(dir)
	commitAll(t, dir, "head")
	s, err := ScopeHeavy(dir, "push", base, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// TC-173: a push tests the changed packages and their importers.
func TestScopeHeavyPackages(t *testing.T) {
	t.Parallel()
	edit := func(t *testing.T, rel string) func(string) {
		body := "x\n"
		if strings.HasSuffix(rel, ".go") {
			body = "package " + filepath.Base(filepath.Dir(rel)) + "\n"
		}
		return func(dir string) { writeAt(t, dir, rel, body+"// x\n") }
	}
	cases := map[string][]string{
		"docs/x.md": nil,
		"e/e.go":    {"./e", "./h"},
		"a/a.go": {"./a", "./b", "./c", "./f", "./g", "./h",
			"./k"},
		"a/data.json": {"./a", "./b", "./c", "./f", "./g", "./h",
			"./k"},
		"a/new/x.txt": {"./a", "./b", "./c", "./f", "./g", "./h",
			"./k"},
		"b/b.go":          {"./b", "./f", "./g"},
		"f/f.go":          {"./f", "./g"},
		"c/c_test.go":     {"./c"},
		"d/d.go":          {"./d"},
		"docs/new/y.md":   nil,
		"e/README.md":     {"./e", "./h"},
		"e/testdata/f.g":  {"./e", "./h"},
		"e/testdata/f.go": {"./e", "./h"},
		"a/testdata/x.go": {"./a", "./b", "./c", "./f", "./g",
			"./h", "./k"},
		"e/testdata/gone.go": {"./e", "./h"},
	}
	// Each case builds its own repo, so the cases run side by side.
	for rel, want := range cases {
		t.Run(rel, func(t *testing.T) {
			t.Parallel()
			s := scopeAfter(t, edit(t, rel))
			if s.Full || !slices.Equal(s.Dirs, want) {
				t.Errorf("%s: got full=%v %v, want %v", rel, s.Full,
					s.Dirs, want)
			}
			if !slices.Contains(s.Files, showPath(rel)) {
				t.Errorf("%s: the changed file is not listed: %v", rel,
					s.Files)
			}
			if rel == "docs/x.md" && !strings.Contains(s.Reason,
				"no Go package") {
				t.Errorf("a docs push names why it tests nothing: %q",
					s.Reason)
			}
		})
	}
}

// TC-174, E-107: the gate, workflows, scripts, skills, rulebooks,
// go.mod, other files, a link, a doubtful path, and a removed package
// each run everything, and every package is listed.
func TestScopeHeavyFull(t *testing.T) {
	t.Parallel()
	edit := func(rel string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			writeAt(t, dir, rel, "x\n")
		}
	}
	cases := map[string]func(*testing.T, string){
		".github/workflows/heavy.yml": edit(".github/workflows/heavy.yml"),
		"scripts/a.sh":                edit("scripts/a.sh"),
		".opencode/skills/x/SKILL.md": edit(".opencode/skills/x/SKILL.md"),
		"internal/gate/x.md":          edit("internal/gate/x.md"),
		"cmd/lm-gate/x.md":            edit("cmd/lm-gate/x.md"),
		"CLAUDE.md":                   edit("CLAUDE.md"),
		"AGENTS.md":                   edit("AGENTS.md"),
		"GEMINI.md":                   edit("GEMINI.md"),
		"go.mod": func(t *testing.T, dir string) {
			writeAt(t, dir, "go.mod", "module example.com/m\n\ngo 1.23\n")
		},
		"LICENSE":                     edit("LICENSE"),
		"docs/a~.md":                  edit("docs/a~.md"),
		"Scripts/a.sh":                edit("Scripts/a.sh"),
		"claude.md":                   edit("claude.md"),
		"scripts/hooks/pre-commit.sh": edit("scripts/hooks/pre-commit.sh"),
		"go.sum":                      edit("go.sum"),
		"go.work":                     edit("go.work"),
		"lefthook.yml":                edit("lefthook.yml"),
		"Specs/00-gates.md":           edit("Specs/00-gates.md"),
		"removed package": func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, "e", "e.go")); err != nil {
				t.Fatal(err)
			}
		},
		"removed submodule": func(t *testing.T, dir string) {
			if err := os.RemoveAll(filepath.Join(dir, "sub")); err != nil {
				t.Fatal(err)
			}
			runGit(t, dir, "update-index", "--force-remove", "sub")
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := scopeAfter(t, func(dir string) { change(t, dir) })
			checkFullScope(t, name, s)
		})
	}
}

// checkFullScope checks one TestScopeHeavyFull case.
func checkFullScope(t *testing.T, name string, s HeavyScope) {
	t.Helper()
	want := []string{"./a", "./b", "./c", "./e", "./f", "./g",
		"./h", "./k"}
	path, why := name, ""
	switch name {
	case "removed package":
		want = []string{"./a", "./b", "./c", "./f", "./g", "./h",
			"./k"}
		path, why = "e/e.go", "removes a whole Go package"
	case "removed submodule":
		path, why = "sub", "is a link or a submodule"
	}
	if !s.Full || !slices.Equal(s.Dirs, want) ||
		!strings.HasPrefix(s.Reason, showPath(path)+" ") ||
		!strings.Contains(s.Reason, why) ||
		!slices.Contains(s.Files, showPath(path)) {
		t.Errorf("%s: want the full run over %v, got %+v", name, want,
			s)
	}
}

// E-107: nightly, on demand, a push with no passed heavy run, and a
// last tested commit that cannot be read all run everything.
func TestScopeHeavyEvents(t *testing.T) {
	t.Parallel()
	dir, base := scopeRepo(t)
	cases := []struct{ event, base, want string }{
		{"schedule", base, "schedule run"},
		{"workflow_dispatch", base, "workflow_dispatch run"},
		{"push", strings.Repeat("0", len(base)), "no passed heavy run"},
		{"push", "none", "no passed heavy run"},
		{"push", "", "no passed heavy run"},
		{"push", strings.Repeat("e", len(base)), "cannot be read"},
	}
	for _, c := range cases {
		s, err := ScopeHeavy(dir, c.event, c.base, "HEAD")
		if err != nil || !s.Full || !strings.Contains(s.Reason, c.want) {
			t.Errorf("%s %s: got %+v %v", c.event, c.base, s, err)
		}
	}
	if _, err := ScopeHeavy(dir, "push", base, base+"x"); err == nil {
		t.Fatal("a bad head must be an error")
	}
	writeAt(t, dir, "e/e.go", "package e\n\n// y\n")
	commitAll(t, dir, "next")
	if _, err := ScopeHeavy(dir, "push", base, base); err == nil ||
		!strings.Contains(err.Error(), "checked-out commit") {
		t.Fatalf("a head that is not checked out must be refused: %v",
			err)
	}
}

// E-107: a last tested commit outside the push's history, or a history
// with a shallow file, runs everything; one inside it is compared.
func TestScopeHeavyBaseChecks(t *testing.T) {
	t.Parallel()
	dir, base := scopeRepo(t)
	writeAt(t, dir, "e/e.go", "package e\n\n// y\n")
	commitAll(t, dir, "head")
	side := strings.TrimSpace(gitOut(t, dir, "commit-tree",
		"HEAD^{tree}", "-m", "side"))
	want := func(b, reason string) {
		t.Helper()
		s, err := ScopeHeavy(dir, "push", b, "HEAD")
		if err != nil || s.Full != (reason != "") ||
			!strings.Contains(s.Reason, reason) {
			t.Fatalf("base %s: got %+v %v, want %q", b, s, err, reason)
		}
	}
	want(side, "not in this push's history")
	want(base, "")
	shallow := filepath.Join(dir, ".git", "shallow")
	if err := os.WriteFile(shallow, []byte(base+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	want(base, "grafts or is shallow")
}

// E-107: a diff Git cannot give, or one that cannot be read path by
// path, runs everything; neither is an error.
func TestScopeHeavyDiffFallbacks(t *testing.T) {
	t.Parallel()
	dir, base := scopeRepo(t)
	writeAt(t, dir, "e/e.go", "package e\n\n// y\n")
	commitAll(t, dir, "head")
	boom := errors.New("boom")
	fail := func(string, string, string) (string, error) { return "", boom }
	s, err := scopeHeavy(dir, "push", base, "HEAD", fail)
	if err != nil || !s.Full || !strings.Contains(s.Reason,
		"changed paths cannot be read") {
		t.Fatalf("a failed diff runs everything: %+v %v", s, err)
	}
	bad := func(string, string, string) (string, error) {
		return "\x00x", nil
	}
	s, err = scopeHeavy(dir, "push", base, "HEAD", bad)
	if err != nil || !s.Full || s.Reason != tooManyPaths {
		t.Fatalf("an unreadable diff runs everything: %+v %v", s, err)
	}
}

// E-107: deleting the last file of a nested package runs everything,
// even when an ancestor folder is itself a package.
func TestScopeHeavyNestedRemoval(t *testing.T) {
	t.Parallel()
	dir, _ := scopeRepo(t)
	writeAt(t, dir, "a/sub/x.go", "package sub\n")
	commitAll(t, dir, "sub")
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if err := os.Remove(filepath.Join(dir, "a", "sub", "x.go")); err != nil {
		t.Fatal(err)
	}
	commitAll(t, dir, "remove")
	s, err := ScopeHeavy(dir, "push", base, "HEAD")
	if err != nil || !s.Full || !strings.Contains(s.Reason,
		"removes a whole Go package") {
		t.Fatalf("a nested removal runs everything: %+v %v", s, err)
	}
}

// Deleting a testdata file changes its parent package, not the full run.
func TestScopeHeavyTestdataRemoval(t *testing.T) {
	t.Parallel()
	dir, _ := scopeRepo(t)
	base := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	if err := os.Remove(filepath.Join(dir, "e", "testdata", "f.go")); err != nil {
		t.Fatal(err)
	}
	commitAll(t, dir, "remove testdata")
	s, err := ScopeHeavy(dir, "push", base, "HEAD")
	if err != nil || s.Full ||
		!slices.Equal(s.Dirs, []string{"./e", "./h"}) {
		t.Fatalf("a testdata removal changes ./e: %+v %v", s, err)
	}
}

// TC-174: the reason names the first changed path that needs the full
// run, not the last.
func TestScopeHeavyFirstFullPath(t *testing.T) {
	t.Parallel()
	s := scopeAfter(t, func(dir string) {
		writeAt(t, dir, "scripts/a.sh", "x\n")
		writeAt(t, dir, "specs/00-gates.md", "x\n")
	})
	if !s.Full || !strings.HasPrefix(s.Reason,
		showPath("scripts/a.sh")+" ") {
		t.Fatalf("the first full path names the reason: %+v", s)
	}
}
