// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// countDocs replaces the checker runner with one that counts calls.
func countDocs(t *testing.T) *int {
	t.Helper()
	n := 0
	old := runDocsTool
	runDocsTool = func(string, []string, string) (string, int, error) {
		n++
		return "", 0, nil
	}
	t.Cleanup(func() { runDocsTool = old })
	return &n
}

// TC-255, REQ-00-154: Check runs the docs checkers on a local run and
// never in CI, where the pinned binaries do not exist.
func TestCheckRunsDocsStyleOnlyLocally(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{"docs/a.md": "# A\n"})
	n := countDocs(t)
	Check(dir, idx, &Report{}, Options{})
	if *n == 0 {
		t.Fatal("a local check must run the docs checkers")
	}
	*n = 0
	Check(dir, idx, &Report{}, Options{CI: true})
	if *n != 0 {
		t.Fatalf("CI must not run the docs checkers: %d calls", *n)
	}
}

// REQ-00-160, TC-261: CI, which runs no checker, still refuses a
// Markdown suppression comment, so a fork pull request cannot add one.
func TestCheckCIRefusesDocsSuppression(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{
		"docs/a.md": "# A\n\n<!-- vale off -->\n"})
	countDocs(t)
	for _, o := range []Options{{CI: true}, {}} {
		r := &Report{}
		Check(dir, idx, r, o)
		if !hasDocsRule(r, "switches a docs") {
			t.Errorf("%+v: the comment must be refused: %+v", o,
				r.Findings)
		}
	}
}

// hasDocsRule reports a finding whose rule holds want.
func hasDocsRule(r *Report, want string) bool {
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, want) {
			return true
		}
	}
	return false
}

// REQ-00-160, TC-261: a full sweep scans the whole tree for a
// suppression comment, while the deleted-config rule reads the staged
// change; a clean tree passes.
func TestCheckDocsGuardsFullTree(t *testing.T) {
	staged := &Index{Entries: []Entry{{Path: "b.md",
		Content: []byte("# B\n")}}}
	full := &Index{Entries: []Entry{{Path: "old/A.md",
		Content: []byte("# A\n<!-- vale off -->\n")}}}
	r := &Report{}
	CheckDocsGuards(staged, full, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != "old/A.md" ||
		r.Findings[0].Line != 2 {
		t.Fatalf("full tree: %+v", r.Findings)
	}
	r = &Report{}
	CheckDocsGuards(staged, staged, r)
	if !r.OK() {
		t.Fatalf("clean tree: %+v", r.Findings)
	}
	gone := &Index{Entries: []Entry{{Path: ".vale.ini", Deleted: true}}}
	r = &Report{}
	CheckDocsGuards(gone, staged, r)
	if !hasDocsRule(r, "config is deleted") {
		t.Fatalf("deleted config: %+v", r.Findings)
	}
}

// REQ-00-154: a comment that switches Vale, rumdl, or markdownlint off
// in a Markdown file is refused with its line; other files and a
// clean document pass.
func TestCheckDocsSuppressions(t *testing.T) {
	bad := []string{"<!-- vale off -->", "<!--vale LM.PlainWords = NO-->",
		"<!-- Rumdl-disable MD013 -->",
		"<!-- " + "markdown" + "lint-disable -->"}
	for _, c := range bad {
		r := &Report{}
		CheckDocsSuppressions(&Index{Entries: []Entry{{Path: "d/A.MD",
			Content: []byte("# A\n\n" + c + "\n")}}}, r)
		if len(r.Findings) != 1 || r.Findings[0].Line != 3 ||
			!strings.Contains(r.Findings[0].Rule, "switches a docs") {
			t.Errorf("%q: %+v", c, r.Findings)
		}
	}
	r := &Report{}
	CheckDocsSuppressions(&Index{Entries: []Entry{
		{Path: "a.md", Content: []byte("# A\n\nThe vale off switch.\n")},
		{Path: "a.txt", Content: []byte("<!-- vale off -->")},
		{Path: "b.md", Deleted: true, Content: []byte("<!-- vale off -->")},
	}}, r)
	if !r.OK() {
		t.Fatalf("clean input: %+v", r.Findings)
	}
	r = &Report{}
	CheckDocsStyle(t.TempDir(), &Index{SHAs: map[string]string{},
		Entries: []Entry{{Path: "a.md",
			Content: []byte("<!-- vale off -->\n")}}}, r)
	if !r.OK() {
		t.Fatalf("CheckDocsStyle must leave the comment to the "+
			"guards, so it is not reported twice: %+v", r.Findings)
	}
}

// REQ-00-161, TC-262: the docs configs, every Vale style file, and
// the pinned scanner configs are owner pinned, case ignored; a
// look-alike in another folder is not.
func TestDocsConfigsOwnerPinned(t *testing.T) {
	for _, p := range []string{".rumdl.toml", ".Vale.ini",
		".vale/styles/LM/PlainWords.yml", ".VALE/x",
		"scripts/scan-gitleaks.toml", "scripts/scan-osv.toml",
		"Scripts/scan-lychee.toml"} {
		if !isOwnerPinned(p) {
			t.Errorf("%s must be owner pinned", p)
		}
	}
	for _, p := range []string{"docs/.vale.ini", "docs/.vale/x",
		"rumdl.toml"} {
		if isOwnerPinned(p) {
			t.Errorf("%s must not be owner pinned", p)
		}
	}
}

// TC-255, TC-261: deleting a Vale style file is refused like a
// config, also by the no-compile path's CheckDocsSuppressions.
func TestCheckDocsStyleDeletedStyle(t *testing.T) {
	r := &Report{}
	CheckDocsSuppressions(&Index{SHAs: map[string]string{},
		Entries: []Entry{{Path: ".vale/styles/LM/PlainWords.yml",
			Deleted: true}}}, r)
	if len(r.Findings) != 1 ||
		!strings.Contains(r.Findings[0].Rule, "config is deleted") {
		t.Fatalf("deleted style: %+v", r.Findings)
	}
}

// CLAUDE.md section 12: checker output that names a private value or
// secret is redacted in every finding, even when Report.Sensitive is
// nil; other output is kept.
func TestDocsOutputRedacted(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{"docs/a.md": "# A\n"})
	sens := func(s string) bool { return strings.Contains(s, "acme") }
	tok := "ghp_" + strings.Repeat("a", 36)
	cases := []struct {
		code int
		out  string
		hide string
		sens func(string) bool
	}{
		{2, "acme crashed\n", "acme", sens},
		{1, "acme odd line\n", "acme", sens},
		{1, "docs/a.md:3:1:quoted acme text\n", "acme", sens},
		{2, tok + " crashed\n", tok, nil},
		{1, tok + " odd line\n", tok, nil},
		{1, "docs/a.md:3:1:quoted " + tok + "\n", tok, nil},
	}
	for _, c := range cases {
		stubDocs(t, c.code, c.out)
		r := &Report{Sensitive: c.sens}
		CheckDocsStyle(dir, idx, r)
		for _, f := range r.Findings {
			if strings.Contains(f.Rule, c.hide) ||
				!strings.Contains(f.Rule, docsRedacted) {
				t.Errorf("%q not redacted: %+v", c.out, f)
			}
		}
		if r.OK() {
			t.Errorf("%q must fail", c.out)
		}
	}
	stubDocs(t, 2, "plain crash\n")
	r := &Report{Sensitive: sens}
	CheckDocsStyle(dir, idx, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "plain crash") {
		t.Fatalf("plain output must stay: %+v", r.Findings)
	}
}

// TC-255: when the temp folder cannot be made, the check fails closed
// and runs no checker; a config blob that cannot be read fails too.
func TestDocsPrepareFails(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{"a.md": "# A\n"})
	n := countDocs(t)
	writeAt(t, dir, ".cache/tmp", "a file, not a folder")
	r := &Report{}
	CheckDocsStyle(dir, idx, r)
	if r.OK() || *n != 0 ||
		!strings.Contains(r.Findings[0].Rule, "cannot prepare") {
		t.Fatalf("prepare failure: %d %+v", *n, r.Findings)
	}
	bad := &Index{SHAs: map[string]string{".vale.ini": strings.Repeat(
		"0", len(idx.SHAs[".vale.ini"]))}}
	if err := writeDocsTree(dir, bad, nil, t.TempDir()); err == nil {
		t.Fatal("an unreadable config blob must fail")
	}
}

// docsChildEnv makes this test binary act as a docs checker.
const docsChildEnv = "LM_DOCS_TOOL_CHILD"

// TestDocsToolChild is the stand-in checker: "exit1" exits with code
// 1, and "hang" blocks on a listener until it is killed.
func TestDocsToolChild(t *testing.T) {
	switch os.Getenv(docsChildEnv) {
	case "exit1":
		os.Exit(1)
	case "hang":
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			os.Exit(3)
		}
		c, err := ln.Accept()
		if err != nil {
			os.Exit(4)
		}
		if err := c.Close(); err != nil {
			os.Exit(4)
		}
		os.Exit(4)
	}
}

// TC-255: the real runner returns a checker's exit code, and a
// checker that outlives docsTimeout is killed and returns an error,
// so the run fails as "did not run".
func TestRunDocsToolExitAndTimeout(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"-test.run=^TestDocsToolChild$"}
	t.Setenv(docsChildEnv, "exit1")
	_, code, err := runDocsTool(self, args, t.TempDir())
	if err != nil || code != 1 {
		t.Fatalf("exit code: %d %v", code, err)
	}
	old := docsTimeout
	docsTimeout = 500 * time.Millisecond
	t.Cleanup(func() { docsTimeout = old })
	t.Setenv(docsChildEnv, "hang")
	start := time.Now()
	_, _, err = runDocsTool(self, args, filepath.Dir(self))
	if err == nil {
		t.Fatal("a hung checker must return an error")
	}
	if time.Since(start) > 30*time.Second {
		t.Fatalf("the timeout did not stop the checker")
	}
}

// docsTree is an index of tracked paths with no staged change.
func docsTree(paths ...string) *Index {
	idx := &Index{Paths: map[string]bool{}}
	for _, p := range paths {
		idx.Paths[p] = true
	}
	return idx
}

// REQ-00-160, TC-261: a tree that holds the docs gate must hold
// .rumdl.toml, .vale.ini, and a Vale style; each missing one is
// refused once, a deleted one is not named twice, and a tree without
// the docs gate is not checked.
func TestCheckDocsConfigsPresent(t *testing.T) {
	full := []string{docsGateSource, ".rumdl.toml", ".vale.ini",
		".vale/styles/LM/PlainWords.yml"}
	r := &Report{}
	CheckDocsGuards(&Index{}, docsTree(full...), r)
	if !r.OK() {
		t.Fatalf("a full tree must pass: %+v", r.Findings)
	}
	for i := 1; i < len(full); i++ {
		rest := append(append([]string(nil), full[:i]...),
			full[i+1:]...)
		want := full[i]
		if i == 3 {
			want = docsStyleDir
		}
		r = &Report{}
		CheckDocsGuards(&Index{}, docsTree(rest...), r)
		if len(r.Findings) != 1 || r.Findings[0].Path != want ||
			!strings.Contains(r.Findings[0].Rule, "config is missing") {
			t.Errorf("without %s: %+v", full[i], r.Findings)
		}
		r = &Report{}
		gone := &Index{Entries: []Entry{{Path: full[i], Deleted: true}}}
		CheckDocsGuards(gone, docsTree(rest...), r)
		if len(r.Findings) != 1 ||
			!strings.Contains(r.Findings[0].Rule, "config is deleted") {
			t.Errorf("deleted %s: %+v", full[i], r.Findings)
		}
	}
	r = &Report{}
	CheckDocsGuards(&Index{}, docsTree(".vale.ini", ".VALE.INI"), r)
	if !r.OK() {
		t.Fatalf("a tree without the docs gate: %+v", r.Findings)
	}
	r = &Report{}
	CheckDocsGuards(&Index{}, docsTree(docsGateSource, ".rumdl.toml",
		".Vale.ini", ".VALE/x"), r)
	if len(r.Findings) != 2 {
		t.Fatalf("a config in another case does not count: %+v",
			r.Findings)
	}
	seen := map[string]bool{}
	for _, f := range r.Findings {
		seen[f.Path] = true
		if !strings.Contains(f.Rule, "config is missing") {
			t.Errorf("wrong rule for %s: %+v", f.Path, f)
		}
	}
	if !seen[".vale.ini"] || !seen[docsStyleDir] {
		t.Errorf("wrong-case paths: want .vale.ini and %s: %+v",
			docsStyleDir, r.Findings)
	}
}

// REQ-00-160, TC-261, E-171: a CI sweep has no staged change, so it
// refuses a tree that lost .vale.ini through the missing-config rule;
// the same tree with the config passes the rule.
func TestCheckCIRefusesMissingDocsConfig(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{
		docsGateSource: "// SPDX-License-Identifier: Apache-2.0\n" +
			"package gate\n", "docs/a.md": "# A\n"})
	countDocs(t)
	ci := *idx
	ci.Entries = nil
	r := &Report{}
	Check(dir, &ci, r, Options{CI: true, Full: true})
	if hasDocsRule(r, "config is missing") {
		t.Fatalf("a tree with the configs: %+v", r.Findings)
	}
	ci.Paths = map[string]bool{}
	for p := range idx.Paths {
		if p != ".vale.ini" {
			ci.Paths[p] = true
		}
	}
	r = &Report{}
	Check(dir, &ci, r, Options{CI: true, Full: true})
	n := 0
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, "config is missing") {
			n++
			if f.Path != ".vale.ini" {
				t.Errorf("wrong path: %+v", f)
			}
		}
	}
	if n != 1 {
		t.Fatalf("CI must refuse the missing config once: %+v",
			r.Findings)
	}
}
