// Copyright 2026 The Leviathan Meanders Authors
// SPDX-License-Identifier: Apache-2.0

package gate

import (
	"strconv"
	"strings"
	"testing"
)

// TC-273: an empty tracked spec or code file blocks whenever it was
// written; an empty file of another kind does not.
func TestEmptyTrackedBlocks(t *testing.T) {
	empty := "473a0f4c3be8a93681a267e3b1e9a7dc" +
		"da1185436fe141f7749120a303721813"
	idx := &Index{SHAs: map[string]string{
		"internal/gate/zz.go": empty,
		"specs/09-x.md":       empty,
		"specs/08-y.MD":       empty,
		"docs/notes.md":       empty,
		"internal/gate/a.go":  strings.Repeat("a", 64),
	}}
	r := &Report{}
	CheckEmptyTracked(idx, r)
	got := failText(r)
	for _, p := range []string{"internal/gate/zz.go", "specs/09-x.md",
		"specs/08-y.MD"} {
		if !strings.Contains(got, p+":0: this file is empty") {
			t.Errorf("%s must block as empty:\n%s", p, got)
		}
	}
	for _, p := range []string{"docs/notes.md", "internal/gate/a.go"} {
		if strings.Contains(got, p) {
			t.Errorf("%s must not block:\n%s", p, got)
		}
	}
}

// TC-274: a changed code or spec file of blank space, or one with no
// final newline, blocks; a finished file, a plain doc, empty content,
// and deleted, type-changed, or binary entries pass.
func TestCutOffChangedFile(t *testing.T) {
	cases := []struct {
		path, body, want string
	}{
		{"scripts/a.sh", "  \n\t\n", "only blank space"},
		{"internal/gate/a.go", "package gate\nfunc A(", "part way"},
		{"specs/09-x.md", "# Spec\n\nNone.", "part way"},
		{"specs/08-y.MD", "# Spec\n\nNone.", "part way"},
		{"specs/07-z.Md", " \n", "only blank space"},
		{"internal/gate/a.go", "package gate\n", ""},
		{"docs/a.md", "no newline", ""},
	}
	for _, c := range cases {
		r := &Report{}
		CheckCutOff(Entry{Path: c.path, Content: []byte(c.body)}, r)
		got := failText(r)
		if c.want == "" && got != "" {
			t.Errorf("%s must pass, got %s", c.path, got)
		}
		if c.want != "" && !strings.Contains(got, c.want) {
			t.Errorf("%s must say %q, got %s", c.path, c.want, got)
		}
	}
	p := "internal/gate/a.go"
	noNL := []byte("package gate\nfunc A(")
	skips := []struct {
		name  string
		entry Entry
	}{
		{"empty", Entry{Path: p, Content: []byte("")}},
		{"nil", Entry{Path: p, Content: nil}},
		{"deleted", Entry{Path: p, Content: noNL, Deleted: true}},
		{"type-changed", Entry{Path: p, Content: noNL, TypeChanged: true}},
		{"binary", Entry{Path: p, Content: noNL, Binary: true}},
	}
	for _, s := range skips {
		r := &Report{}
		CheckCutOff(s.entry, r)
		if len(r.Findings) != 0 {
			t.Errorf("%s must pass, got %s", s.name, failText(r))
		}
	}
}

// TC-275: a spec cut off mid-row, mid-fence, mid-sentence, or after a
// bare heading blocks; a spec that ends in a sentence or a closed row
// passes.
func TestSpecCutOff(t *testing.T) {
	cases := []struct {
		body, want string
	}{
		{"# A\n\n| E-08-041 | A page with\n", "table row stops"},
		{"# A\n\n```text\nx\n", "never closed"},
		{"# A\n\nThe engine then sorts the\n", "mid-sentence"},
		{"# A\n\n## 9. Open questions\n", "mid-sentence"},
		{"# A\n\nNone.\n", ""},
		{"# A\n\n| a | b |\n", ""},
		{"# A\n\n```text\n| x\n```\n\nDone.\n", ""},
		{"", ""},
	}
	for _, c := range cases {
		facts := SpecCutOff([]byte(c.body))
		var got []string
		for _, f := range facts {
			got = append(got, f.text)
		}
		all := strings.Join(got, "; ")
		if c.want == "" && len(facts) != 0 {
			t.Errorf("%q must pass, got %s", c.body, all)
		}
		if c.want != "" && !strings.Contains(all, c.want) {
			t.Errorf("%q must say %q, got %s", c.body, c.want, all)
		}
	}
}

// failText joins every finding as path:line: rule, one per line.
func failText(r *Report) string {
	var b strings.Builder
	for _, f := range r.Findings {
		b.WriteString(f.Path + ":" + strconv.Itoa(f.Line) + ": " +
			f.Rule + "\n")
	}
	return b.String()
}
