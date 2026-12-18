// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// goodReq is the trace row of goodSpec: one requirement that names its
// test case and its edge case.
const goodReq = "| REQ-00-001 | The gate accepts a spec with all nine " +
	"sections and full design depth | TC-01 | E-01 |"

// goodSrc is the source row of goodSpec: one public technical document
// that backs its one requirement (REQ-00-166).
const goodSrc = "| SRC-00-001 | doc | https://git-scm.com/docs/githooks | " +
	"REQ-00-001 | The hook contract says when the gate runs and how " +
	"it stops a commit |"

// goodSpec is a deep fixture: nine sections, a design section long enough
// for its one requirement row, one test case, one edge case, a BDD
// scenario, and a trace row that names both.
const goodSpec = `# Test spec

## 1. Status, owner, and related specs
Status: draft. Owner: test team. Related: none.

## 2. Context, goals, and non-goals
This fixture proves the spec checks accept a complete document and
reject holes.

## 3. Design
The gate reads each spec as plain text and counts the words in this
design section. It requires enough detail for every requirement row in
section eight. Each test row names an input and the expected result.
Each edge row names a case and how the gate handles it. The gate fails
closed when a row is empty.

## 4. Test cases
| ID | Test | Expected | Tier |
|---|---|---|---|
| TC-01 | Stage a complete spec | Passes | 1 |

## 5. Edge cases
| ID | Case | Handling |
|---|---|---|
| E-01 | An empty repository | Fail closed and name the missing file |

## 6. BDD scenarios
Given a staged spec with all nine sections
When the gate runs the spec checks
Then the spec passes with no finding

## 7. Clean-room implementation notes
This fixture is written from scratch for the gate tests and copies no
other text.

` + goodSrc + `

## 8. Requirement IDs and trace
| ID | Rule | Test | Edge |
|---|---|---|---|
` + goodReq + `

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
