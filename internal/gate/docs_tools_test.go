// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// docsRepo stages the docs configs and the given Markdown files, puts
// stand-in checker binaries in .cache/tools, and pins them.
func docsRepo(t *testing.T, files map[string]string) (string, *Index) {
	t.Helper()
	dir := t.TempDir()
	gitOrFail(t, dir, "init", "-q")
	files[".rumdl.toml"] = "[global]\n"
	files[".vale.ini"] = "StylesPath = .vale/styles\n"
	files[".vale/styles/LM/PlainWords.yml"] = "extends: substitution\n"
	for p, body := range files {
		writeAt(t, dir, p, body)
	}
	runGit(t, dir, "add", "-A")
	sum := sha256.Sum256([]byte("stand-in"))
	tools := make([]docsTool, 0, len(docsTools))
	for _, tl := range docsTools {
		tl.sha = map[string]string{runtime.GOOS: hex.EncodeToString(sum[:])}
		p := docsToolPath(dir, tl)
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("stand-in"), 0o700); err != nil {
			t.Fatal(err)
		}
		tools = append(tools, tl)
	}
	old := docsTools
	docsTools = tools
	t.Cleanup(func() { docsTools = old })
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, idx
}

// stubDocs makes each checker answer code and out, and records the
// staged copy of every file it was asked to check.
func stubDocs(t *testing.T, code int, out string) *[]string {
	t.Helper()
	var seen []string
	old := runDocsTool
	runDocsTool = func(bin string, args []string, dir string) (string,
		int, error) {
		for _, a := range args {
			if strings.HasSuffix(a, ".md") {
				b, err := os.ReadFile(filepath.Join(dir, a))
				if err != nil {
					t.Errorf("%s not written: %v", a, err)
				}
				seen = append(seen, a+"="+string(b))
			}
		}
		if _, err := os.Stat(filepath.Join(dir, ".vale.ini")); err != nil {
			t.Error("the config was not written")
		}
		return out, code, nil
	}
	t.Cleanup(func() { runDocsTool = old })
	return &seen
}

// TC-255, REQ-00-154, REQ-00-155: both checkers run on the staged
// Markdown with the staged configs; a finding names its file and line;
// a clean run passes; a tool error fails closed.
func TestCheckDocsStyle(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{"docs/a.md": "# A\n",
		"x.go": "package x\n"})
	seen := stubDocs(t, 0, "")
	r := &Report{}
	CheckDocsStyle(dir, idx, r)
	if !r.OK() || len(*seen) != 2 || (*seen)[0] != "docs/a.md=# A\n" {
		t.Fatalf("clean run: %v %v", r.Findings, *seen)
	}
	stubDocs(t, 1, "docs\\a.md:3:1:LM.PlainWords:use 'to'\n")
	r = &Report{}
	CheckDocsStyle(dir, idx, r)
	if len(r.Findings) != 2 || r.Findings[0].Line != 3 ||
		r.Findings[0].Path != "docs/a.md" {
		t.Fatalf("finding: %+v", r.Findings)
	}
	stubDocs(t, 1, "something odd\n")
	r = &Report{}
	CheckDocsStyle(dir, idx, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "something odd") {
		t.Fatalf("unparsed output must fail: %+v", r.Findings)
	}
	stubDocs(t, 2, "panic\n")
	r = &Report{}
	CheckDocsStyle(dir, idx, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "did not run") {
		t.Fatalf("a tool error must fail: %+v", r.Findings)
	}
}

// TC-255: a missing or changed checker binary fails closed, a change
// with no Markdown runs nothing, and a tree without the configs is
// skipped while deleting a config is refused.
func TestCheckDocsStyleRefusals(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{"a.md": "# A\n"})
	stubDocs(t, 0, "")
	if err := os.WriteFile(docsToolPath(dir, docsTools[1]),
		[]byte("changed"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(docsToolPath(dir, docsTools[0])); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckDocsStyle(dir, idx, r)
	got := ""
	for _, f := range r.Findings {
		got += f.Rule + "\n"
	}
	if !strings.Contains(got, "is missing") ||
		!strings.Contains(got, "does not match its SHA-256 pin") {
		t.Fatalf("binary checks: %s", got)
	}
	dir, idx = docsRepo(t, map[string]string{"a.go": "package a\n"})
	seen := stubDocs(t, 1, "x")
	r = &Report{}
	CheckDocsStyle(dir, idx, r)
	if !r.OK() || len(*seen) != 0 {
		t.Fatalf("no Markdown must run nothing: %v", r.Findings)
	}
	r = &Report{}
	gone := &Index{SHAs: map[string]string{},
		Entries: []Entry{{Path: "a.md", Content: []byte("x")},
			{Path: ".vale.ini", Deleted: true}}}
	CheckDocsStyle(dir, gone, r)
	if !r.OK() || len(*seen) != 0 {
		t.Fatalf("no config must run nothing: %+v", r.Findings)
	}
	CheckDocsGuards(gone, gone, r)
	if len(r.Findings) != 1 ||
		!strings.Contains(r.Findings[0].Rule, "config is deleted") {
		t.Fatalf("deleted config: %+v", r.Findings)
	}
}

// TC-279: the docs check folder holds an empty stand-in for every
// tracked path, so a link to an unchanged tracked file resolves, while
// the staged Markdown keeps its body and an untracked path is absent.
func TestDocsTreeStandIns(t *testing.T) {
	dir, idx := docsRepo(t, map[string]string{
		"README.md": "[l](LICENSE)\n", "LICENSE": "text\n",
		"docs/adr/0005-a.md": "# A\n"})
	out := t.TempDir()
	md := []Entry{{Path: "README.md", Content: []byte("[l](LICENSE)\n")}}
	if err := writeDocsTree(dir, idx, md, out); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[string]string{"README.md": "[l](LICENSE)\n",
		"LICENSE": "", "docs/adr/0005-a.md": ""} {
		got, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(p)))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q %v, want %q", p, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "missing.md")); err == nil {
		t.Error("an untracked path must not get a stand-in")
	}
}

// writeDocsTree refuses non-local md and cfg paths without writing
// outside dir (e.g. "../escape.md" or ".vale/../../escape.yml").
func TestWriteDocsTreeRefusesUnsafePaths(t *testing.T) {
	parent := t.TempDir()
	out := filepath.Join(parent, "work")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	idx := &Index{SHAs: map[string]string{}}
	md := []Entry{{Path: "../escape.md", Content: []byte("bad\n")}}
	if err := writeDocsTree(parent, idx, md, out); err == nil ||
		!strings.Contains(err.Error(), "unsafe docs path") {
		t.Fatalf("non-local md path must fail: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "escape.md")); err == nil {
		t.Fatal("non-local md path wrote outside dir")
	}
	badCfg := &Index{SHAs: map[string]string{
		".vale/../../escape.yml": "deadbeef",
	}}
	if err := writeDocsTree(parent, badCfg, nil, out); err == nil ||
		!strings.Contains(err.Error(), "unsafe docs path") {
		t.Fatalf("non-local cfg path must fail: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, "escape.yml")); err == nil {
		t.Fatal("non-local cfg path wrote outside dir")
	}
}

// docsFindings keeps the full message with line 0 when a diagnostic
// names a staged file without a line number (e.g. a config error).
func TestDocsFindingsWithoutLineNumber(t *testing.T) {
	r := &Report{}
	docsFindings("rumdl", "docs/a.md: invalid config\n",
		[]string{"docs/a.md"}, r)
	if len(r.Findings) != 1 || r.Findings[0].Path != "docs/a.md" ||
		r.Findings[0].Line != 0 ||
		r.Findings[0].Rule != "rumdl: invalid config" {
		t.Fatalf("line-less finding: %+v", r.Findings)
	}
	r = &Report{}
	docsFindings("vale", "docs/a.md: error: bad rule\n",
		[]string{"docs/a.md"}, r)
	if len(r.Findings) != 1 || r.Findings[0].Line != 0 ||
		r.Findings[0].Rule != "vale: error: bad rule" {
		t.Fatalf("colon line-less finding: %+v", r.Findings)
	}
}

// runDocsCheckers puts "--" before every file argument so a Markdown
// path starting with "-" cannot inject CLI flags into rumdl or vale.
func TestCheckDocsStyleDashPath(t *testing.T) {
	dash := "--exclude=bad.md"
	dir, idx := docsRepo(t, map[string]string{dash: "# A\n"})
	var calls [][]string
	old := runDocsTool
	runDocsTool = func(bin string, args []string, dir string) (string,
		int, error) {
		calls = append(calls, append([]string(nil), args...))
		return "", 0, nil
	}
	t.Cleanup(func() { runDocsTool = old })
	r := &Report{}
	CheckDocsStyle(dir, idx, r)
	if !r.OK() {
		t.Fatalf("clean run failed: %v", r.Findings)
	}
	if len(calls) != len(docsTools) {
		t.Fatalf("got %d checker calls, want %d", len(calls),
			len(docsTools))
	}
	for i, args := range calls {
		sep := -1
		fileAt := -1
		for j, a := range args {
			if a == "--" && sep < 0 {
				sep = j
			}
			if a == dash {
				fileAt = j
			}
		}
		if sep < 0 || fileAt != sep+1 {
			t.Fatalf("call %d args %q must place %q right after --",
				i, args, dash)
		}
	}
}

// TC-255, REQ-00-154: docs-tools.sh removes in-flight temp folders
// and exits 130, 143, or 129 on INT, TERM, and HUP.
func TestDocsToolsSignalCleanup(t *testing.T) {
	t.Parallel()
	pathEnv := fakeSleepBin(t, t.TempDir(), "curl")
	script := repoScript(t, "docs-tools.sh")
	for _, tc := range signalExitCases {
		repo := newDocsToolsRepo(t)
		ready := filepath.Join(t.TempDir(), "ready")
		env := []string{pathEnv, "READY=" + filepath.ToSlash(ready)}
		out, code := runSignalDriver(t, repo, script, tc.sig, ready,
			"", nil, env)
		if code != tc.want {
			t.Fatalf("%s: exit %d, want %d; out=%q",
				tc.sig, code, tc.want, out)
		}
		assertCacheEmpty(t, repo, "tools", "tmp")
	}
}

// docsFirstLine returns "no output" when both output and error are
// blank, and falls back to the first non-blank error line otherwise.
func TestDocsFirstLineEmptyOutput(t *testing.T) {
	t.Parallel()
	if got := docsFirstLine("", nil); got != "no output" {
		t.Fatalf("empty = %q, want no output", got)
	}
	blank := errors.New(" \n")
	if got := docsFirstLine(" \n\t\n", blank); got != "no output" {
		t.Fatalf("blank = %q, want no output", got)
	}
	if got := docsFirstLine("", errors.New("boom\nmore")); got != "boom" {
		t.Fatalf("err fallback = %q, want boom", got)
	}
}
