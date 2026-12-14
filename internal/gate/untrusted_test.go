// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// untrustedFile is one blob in a hand-built candidate tree.
type untrustedFile struct {
	path    string
	mode    string
	content string
	size    int64
}

// untrustedIndex builds an *Index by hand, with no Git, from files and
// the list of changed paths.
func untrustedIndex(files []untrustedFile, changed []string) *Index {
	idx := &Index{
		Paths:   map[string]bool{},
		Modes:   map[string]string{},
		SHAs:    map[string]string{},
		Changed: changed,
	}
	for i, f := range files {
		mode := f.mode
		if mode == "" {
			mode = "100644"
		}
		idx.Paths[f.path] = true
		idx.Modes[f.path] = mode
		idx.SHAs[f.path] = strings.Repeat("a", 63) + string(rune('0'+i%10))
		size := f.size
		if size == 0 {
			size = int64(len(f.content))
		}
		idx.Entries = append(idx.Entries, Entry{
			Path: f.path, NewMode: mode, Size: size,
			Content: []byte(f.content),
		})
	}
	return idx
}

// cleanBase is a small trusted-looking tree that passes every rule.
func cleanBase() []untrustedFile {
	return []untrustedFile{
		{path: "README.md", content: "# Hi\n"},
		{path: ".gitattributes",
			content: "* text=auto eol=lf\n*.png binary\n"},
		{path: "lefthook.yml", content: "pre-commit:\n"},
		{path: "rust-toolchain.toml", content: "[toolchain]\n"},
		{path: "docs/guide.md", content: "text\n"},
	}
}

// runUntrusted runs CheckUntrusted on base plus extra files.
func runUntrusted(extra []untrustedFile, changed []string) *Report {
	r := &Report{}
	CheckUntrusted(untrustedIndex(append(cleanBase(), extra...),
		changed), r)
	return r
}

// TC-202: a clean candidate passes, including config files that
// already exist on trusted main but are not changed.
func TestUntrustedCleanPasses(t *testing.T) {
	cases := []struct {
		name    string
		extra   []untrustedFile
		changed []string
	}{
		{"docs only", nil, []string{"docs/guide.md"}},
		{"new spec", []untrustedFile{{path: "specs/x.md",
			content: "a\n"}}, []string{"specs/x.md"}},
		{"lean manifest", []untrustedFile{{
			path:    "proofs/lake-manifest.json",
			content: "{}\n"}},
			[]string{"proofs/lake-manifest.json"}},
		{"tilde word", []untrustedFile{{path: "docs/a~b.md"}},
			[]string{"docs/a~b.md"}},
		{"no change", nil, []string{}},
	}
	for _, c := range cases {
		r := runUntrusted(c.extra, c.changed)
		if !r.OK() {
			t.Errorf("%s: want pass, got %+v", c.name, r.Findings)
		}
	}
}

// failCase is one refused candidate and the path it must name.
type failCase struct {
	name    string
	extra   []untrustedFile
	changed []string
	want    string
}

// checkFails asserts each case fails and names its path.
func checkFails(t *testing.T, cases []failCase) {
	t.Helper()
	for _, c := range cases {
		r := runUntrusted(c.extra, c.changed)
		found := false
		for _, f := range r.Findings {
			if f.Path == c.want && f.Rule != "" && f.Fix != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want a finding on %q, got %+v",
				c.name, c.want, r.Findings)
		}
	}
}

// TC-203: a fork may never change gate-pinned paths.
func TestUntrustedGatePinned(t *testing.T) {
	var cases []failCase
	for _, p := range []string{
		"go.mod", "go.sum", "cmd/lm-gate/main.go",
		"internal/gate/x.go", "scripts/tier2.sh",
		"scripts/hooks/pre-commit.sh", "lefthook.yml",
		".github/workflows/ci.yml", "AGENTS.md", "CLAUDE.md",
		"GEMINI.md", ".opencode/skills/a/SKILL.md",
		"plugins/claude-leviathan/hooks/hooks.json",
		"plugins/claude-leviathan/skills/checks/c/SKILL.md",
		"Internal/Gate/y.go", "scripts",
	} {
		cases = append(cases, failCase{name: "pinned " + p,
			changed: []string{p}, want: p})
	}
	checkFails(t, cases)
}

// TC-203: agent and tool configs are refused only when changed, and
// .gitmodules and UI lockfiles are refused.
func TestUntrustedAgentConfig(t *testing.T) {
	var cases []failCase
	for _, p := range []string{
		".claude/settings.json", "sub/.claude/x.json", ".mcp.json",
		".vscode/tasks.json", ".envrc", ".cargo/config",
		"engine_rust/.cargo/config.toml", ".npmrc", ".pnpmfile.cjs",
		"ui/.pnpmfile.mjs", "rust-toolchain", "rust-toolchain.toml",
		"proofs/lean-toolchain", "lefthook-local.yml",
		".lefthook.yml", "ui/CLAUDE.md", "ui/pnpm-lock.yaml",
		"ui/package-lock.json", "ui/yarn.lock",
	} {
		cases = append(cases, failCase{name: "config " + p,
			changed: []string{p}, want: p})
	}
	cases = append(cases, failCase{name: "gitmodules unchanged",
		extra:   []untrustedFile{{path: "x/.gitmodules"}},
		changed: []string{}, want: "x/.gitmodules"})
	checkFails(t, cases)
}

// TC-205: risky .gitattributes lines are refused, case-insensitive.
func TestUntrustedAttributes(t *testing.T) {
	var cases []failCase
	for _, line := range []string{
		"*.go filter=lfs", "*.go diff=evil", "*.go merge=ours",
		"*.go working-tree-encoding=UTF-16", "docs export-ignore",
		"*.go export-subst", "*.go -diff", "*.go !DIFF",
		"*.go Filter=x", "[attr]m filter=x",
	} {
		cases = append(cases, failCase{name: "attr " + line,
			extra: []untrustedFile{{path: "sub/.gitattributes",
				content: "# c\n" + line + "\n"}},
			changed: []string{"sub/.gitattributes"},
			want:    "sub/.gitattributes"})
	}
	checkFails(t, cases)
}

// TC-206: links, submodules, tracked outputs, and bad names are
// refused anywhere in the tree.
func TestUntrustedTreeRules(t *testing.T) {
	cases := []failCase{
		{name: "symlink", extra: []untrustedFile{{path: "l",
			mode: "120000"}}, want: "l"},
		{name: "submodule", extra: []untrustedFile{{path: "m",
			mode: "160000"}}, want: "m"},
	}
	for _, p := range []string{
		".cache/a", "a/target/b", "buck-out/x", "ui/node_modules/y",
		"a/../b", ".git/config", "a/.GIT/x", "a/.git./x",
		"a:b", "a\\b", "a\x01b", "a.", "a ", "con", "a/NUL.txt",
		"Com1.md", "lpt9", "GIT~1/x", "a/PROGRA~2", "a//b",
		".g\u200cit/x",
	} {
		cases = append(cases, failCase{name: "tree " + p,
			extra: []untrustedFile{{path: p}}, want: p})
	}
	checkFails(t, cases)
}

// TC-218: size caps, the hook token, and an unknown change list.
func TestUntrustedSizesAndHooks(t *testing.T) {
	big := maxUntrustedBlob + 1
	cases := []failCase{
		{name: "big blob", extra: []untrustedFile{{path: "a.bin",
			size: big}}, want: "a.bin"},
		{name: "big tree", extra: []untrustedFile{
			{path: "1.bin", size: maxUntrustedBlob},
			{path: "2.bin", size: maxUntrustedTree}}, want: "-"},
		{name: "hook token", extra: []untrustedFile{{
			path:    "scripts/hooks/pre-push.sh",
			content: "lm-gate check --no-compile\n"}},
			changed: []string{"scripts/hooks/pre-push.sh"},
			want:    "scripts/hooks/pre-push.sh"},
		{name: "unknown change", changed: nil, want: "-"},
	}
	checkFails(t, cases)
	r := &Report{}
	CheckUntrusted(nil, r)
	if r.OK() {
		t.Error("a nil index must fail")
	}
}

// TC-218: the hook token rule names its own rule, apart from the gate
// file rule, so the reason is clear.
func TestUntrustedHookTokenRule(t *testing.T) {
	r := runUntrusted([]untrustedFile{{path: "lefthook.yml",
		content: "x: lm-gate check --no-compile\n"}},
		[]string{"lefthook.yml"})
	n := 0
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, "--no-compile") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("want one hook token finding, got %+v", r.Findings)
	}
}

// TC-218: a deleted entry adds no size and no blob finding.
func TestUntrustedDeletedEntrySkipped(t *testing.T) {
	idx := untrustedIndex(cleanBase(), []string{"docs/guide.md"})
	idx.Entries = append(idx.Entries, Entry{Path: "old.bin",
		Deleted: true, Size: maxUntrustedTree + 1})
	r := &Report{}
	CheckUntrusted(idx, r)
	if !r.OK() {
		t.Errorf("deleted entry must be skipped, got %+v", r.Findings)
	}
}
