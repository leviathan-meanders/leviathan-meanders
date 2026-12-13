// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

const goodSpec = `# Test spec

## 1. Status, owner, and related specs
x
## 2. Context, goals, and non-goals
x
## 3. Design
x
## 4. Test cases
x
## 5. Edge cases
x
## 6. BDD scenarios
x
## 7. Clean-room implementation notes
x
## 8. Requirement IDs and trace
x
## 9. Open questions
None.
`

func TestCheckSpecs(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(goodSpec),
	}}}
	r := &Report{}
	CheckSpecs(idx, r)
	if !r.OK() {
		t.Fatalf("good spec failed: %v", r.Findings)
	}
	bad := removeLine(goodSpec, "## 6. BDD scenarios")
	idx = &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(bad),
	}}}
	r = &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("missing section should fail")
	}
	wrong := replaceLine(goodSpec, "## 4. Test cases",
		"## 4. Placeholder")
	idx = &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(wrong),
	}}}
	r = &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("wrong title should fail")
	}
	open := replaceLine(goodSpec, "None.", "Why?")
	idx = &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(open),
	}}}
	r = &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("open question should fail")
	}
}

func TestSpecOrderAndDuplicates(t *testing.T) {
	t.Parallel()
	swapped := replaceLine(goodSpec, "## 5. Edge cases",
		"## 6. Temp")
	swapped = replaceLine(swapped, "## 6. BDD scenarios",
		"## 5. Edge cases")
	idx := &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(swapped),
	}}}
	r := &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("out-of-order sections should fail")
	}
	dup := goodSpec + "\n## 4. Test cases\nx\n"
	idx = &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(dup),
	}}}
	r = &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("duplicate section should fail")
	}
}

func TestSpecFence(t *testing.T) {
	t.Parallel()
	fenced := replaceLine(goodSpec, "## 6. BDD scenarios",
		"```\n## 6. BDD scenarios\n```")
	idx := &Index{Entries: []Entry{{
		Path: "specs/01-x.md", Content: []byte(fenced),
	}}}
	r := &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("a heading inside a fence must not count")
	}
}

func TestSpecBadName(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{{
		Path: "specs/sub/01-x.md", Content: []byte(goodSpec),
	}}}
	r := &Report{}
	CheckSpecs(idx, r)
	if r.OK() {
		t.Fatal("a nested spec path should fail")
	}
	upper := replaceLine(goodSpec, "# Test spec", "# Test spec")
	idx = &Index{Entries: []Entry{{
		Path: "specs/99-EVIL.MD", Content: []byte(upper),
	}}}
	r = &Report{}
	CheckSpecs(idx, r)
	if !r.OK() {
		t.Fatalf("a valid upper-case spec should pass: %v",
			r.Findings)
	}
}

func TestOneSpecPerCommit(t *testing.T) {
	t.Parallel()
	idx := &Index{Entries: []Entry{
		{Path: "specs/01-a.md", Status: "A"},
		{Path: "specs/02-b.md", Status: "A"},
	}}
	r := &Report{}
	CheckOneSpec(idx, r)
	if r.OK() {
		t.Fatal("two new specs should fail")
	}
	idx = &Index{Entries: []Entry{
		{Path: "specs/01-a.md", Status: "A"},
		{Path: "specs/00-gates.md", Status: "M"},
	}}
	r = &Report{}
	CheckOneSpec(idx, r)
	if !r.OK() {
		t.Fatalf("one new spec should pass: %v", r.Findings)
	}
}

func removeLine(s, target string) string {
	out := ""
	for _, line := range splitLines([]byte(s)) {
		if line == target {
			continue
		}
		out += line + "\n"
	}
	return out
}

func replaceLine(s, old, new string) string {
	out := ""
	for _, line := range splitLines([]byte(s)) {
		if line == old {
			out += new + "\n"
			continue
		}
		out += line + "\n"
	}
	return out
}
