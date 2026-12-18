// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
	"testing"
)

// TC-265: every spec walker treats a ~~~ fence as code, like ```, so
// text inside either fence is never read as design or as a heading.
func TestSpecWalkersShareFence(t *testing.T) {
	t.Parallel()
	doc := []byte("## 3. Design\n\n~~~\n## 4. Not a heading\n" +
		"hidden words\n~~~\n```\nmore hidden\n```\nreal line\n" +
		"## 4. Test cases\n\nafter\n")
	got := designLines(doc)
	if len(got) != 1 || got[0].trim != "real line" {
		t.Fatalf("design lines %+v, want only \"real line\"", got)
	}
	if b := parseSpec(doc).bodies[3]; strings.Contains(
		strings.Join(b, "\n"), "hidden") {
		t.Errorf("parseSpec read fenced text: %q", b)
	}
	for _, l := range []string{"```", "~~~", "~~~go", "````bash"} {
		var f fenceState
		if !f.step(l) || !f.open() {
			t.Errorf("%q opens a fence", l)
		}
	}
	var f fenceState
	if f.step("~~ x") || f.step("``") {
		t.Error("two marks are not a fence")
	}
}

// TC-265, TC-275: a fence closes only on the same mark, at least as
// long; rows inside any fence are never read by the trace, req,
// code-map, source, spec-change, or cut-off walkers, and a spec may
// end on a closed ~~~ block.
func TestSpecWalkersMixedFence(t *testing.T) {
	t.Parallel()
	var f fenceState
	steps := []bool{f.step("````md"), f.step("~~~"), f.step("```"),
		f.step("```` x"), f.step("`````")}
	if fmt.Sprint(steps) != "[true false false false true]" || f.open() {
		t.Fatalf("steps %v open %v", steps, f.open())
	}
	if f.step("```x` text") || f.open() {
		t.Fatal("a backtick in a backtick info string is not a fence")
	}
	fenced := "| REQ-00-" + "999 | Fenced rule | none | none |\n" +
		"| TC-99 | Fenced test | Pass | 1 |\n" +
		"| E-99 | Fenced edge | Handle |\n"
	doc := []byte("## 3. Design\n\n~~~\n" + fenced +
		"| CODE-00-901 | `a.go` | REQ-00-001 | x y z w v u |\n" +
		"| SRC-00-901 | doc | `u` | REQ-00-001 | x |\n```\n" +
		"| CODE-00-902 | `b.go` | REQ-00-001 | x y z w v u |\n" +
		"~~~\n\n```\n" + fenced +
		"| CODE-00-903 | `c.go` | REQ-00-001 | x y z w v u |\n" +
		"```\n\nDone.\n\n~~~text\nsample\n~~~\n")
	if rows, bad := codeRows("s.md", doc); len(rows)+len(bad) != 0 {
		t.Errorf("code rows read from a fence: %v %v", rows, bad)
	}
	if rows, bad := srcRows(doc); len(rows)+len(bad) != 0 {
		t.Errorf("source rows read from a fence: %v %v", rows, bad)
	}
	if got := SpecCutOff(doc); len(got) != 0 {
		t.Errorf("a spec ending on a closed ~~~ block is cut off: %v",
			got)
	}
	assertFencedRowsIgnored(t, doc)
}

// assertFencedRowsIgnored checks that SpecTrace, reqRows, SpecSources,
// CheckCodeMap, and CheckSpecChanges ignore rows inside fences.
func assertFencedRowsIgnored(t *testing.T, doc []byte) {
	t.Helper()
	if got := SpecTrace(doc); len(got) != 0 {
		t.Errorf("SpecTrace read fenced rows: %+v", got)
	}
	if got := reqRows(doc); len(got) != 0 {
		t.Errorf("reqRows read fenced rows: %+v", got)
	}
	if got := SpecSources(doc, nil); len(got) != 0 {
		t.Errorf("SpecSources read fenced rows: %+v", got)
	}
	idx := &Index{
		Paths: map[string]bool{"specs/00-gates.md": true},
		Entries: []Entry{{Path: "specs/00-gates.md", Status: "A",
			Content: doc}},
	}
	r := &Report{}
	CheckCodeMap(idx, r)
	if !r.OK() {
		t.Errorf("CheckCodeMap read fenced rows: %+v", r.Findings)
	}
	cite := string(doc) + "\n| CODE-00-001 | `internal/gate/foo.go` | " +
		"REQ-00-" + "999 | Parses the trace tables of one spec |\n"
	if cr := codeMapReport(cite, "internal/gate/foo.go"); cr.OK() {
		t.Error("CheckCodeMap accepted a fenced REQ row as a trace row")
	}
	r = &Report{}
	CheckSpecChanges("", idx, r)
	if !r.OK() {
		t.Errorf("CheckSpecChanges read fenced rows: %+v", r.Findings)
	}
}

// TestLoadSpecsAndCheckTrackedSpecsBadBlob checks that LoadSpecs returns
// an error and CheckTrackedSpecs fails the report when an unchanged
// tracked spec points to a missing Git blob (TC-265, REQ-00-164).
func TestLoadSpecsAndCheckTrackedSpecsBadBlob(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	sha := strings.Repeat("a", 64)
	idx := &Index{
		Paths: map[string]bool{"specs/01-bad.md": true},
		Modes: map[string]string{"specs/01-bad.md": "100644"},
		SHAs:  map[string]string{"specs/01-bad.md": sha},
	}
	if _, err := LoadSpecs(dir, idx); err == nil {
		t.Fatal("LoadSpecs succeeded on a missing spec blob")
	}
	r := &Report{}
	CheckTrackedSpecs(dir, idx, r)
	if r.OK() {
		t.Fatal("CheckTrackedSpecs passed on a missing spec blob")
	}
	for _, f := range r.Findings {
		if strings.Contains(f.Rule, "cannot read every tracked spec") {
			return
		}
	}
	t.Fatalf("missing unreadable-spec finding: %+v", r.Findings)
}

// exactWords builds a single line with n whitespace-separated words,
// ending with tail so REQ citations count inside the exact total.
func exactWords(n int, tail ...string) string {
	body := strings.Repeat("word ", n-len(tail)) + strings.Join(tail, " ")
	return strings.TrimSpace(body)
}

// TestSpecDepthExactBoundaries checks the exact word floors in sections
// 3 and 7, short-row bounds in specRowFacts, and bulleted BDD markers
// in section 6 (TC-265, REQ-00-164).
func TestSpecDepthExactBoundaries(t *testing.T) {
	t.Parallel()
	four := specWithFourReqs()
	fourIDs := []string{"REQ-00-001", "REQ-00-002", "REQ-00-003",
		"REQ-00-112"}
	s3 := "## 3. Design"
	s7 := "## 7. Clean-room implementation notes"
	bdd := "- Given a repo\n* When a commit runs\n" +
		"+ Then the gate checks it"
	failCases := []struct{ name, doc, want string }{
		{"s3 1 req 39 words",
			replaceSection(t, goodSpec, s3, exactWords(39, "REQ-00-001")),
			"section 3 Design is thin"},
		{"s3 4 reqs 79 words",
			replaceSection(t, four, s3, exactWords(79, fourIDs...)),
			"section 3 Design is thin"},
		{"s7 9 words",
			replaceSection(t, goodSpec, s7, exactWords(9)),
			"section 7 Clean-room"},
		{"short tc row",
			replaceLine(goodSpec, goodTCRow, "| TC-01 | only |"),
			"row TC-01 lacks its test or expected result"},
		{"tc row 5 cells",
			replaceLine(goodSpec, goodTCRow, "| TC-01 | a | b |"),
			"row TC-01 lacks its test or expected result"},
		{"short edge row",
			replaceLine(goodSpec, goodERow, "| E-01 | only |"),
			"row E-01 lacks its edge case or handling"},
	}
	for _, c := range failCases {
		if got := SpecDepth([]byte(c.doc)); !hasFact(got, c.want) {
			t.Errorf("%s: want %q in %+v", c.name, c.want, got)
		}
	}
	passCases := []struct{ name, doc string }{
		{"s3 1 req 40 words",
			replaceSection(t, goodSpec, s3, exactWords(40, "REQ-00-001"))},
		{"s3 4 reqs 80 words",
			replaceSection(t, four, s3, exactWords(80, fourIDs...))},
		{"s7 10 words",
			replaceSection(t, goodSpec, s7, exactWords(10))},
		{"bulleted bdd",
			replaceSection(t, goodSpec, "## 6. BDD scenarios", bdd)},
	}
	for _, c := range passCases {
		if got := SpecDepth([]byte(c.doc)); len(got) != 0 {
			t.Errorf("%s: want no findings, got %+v", c.name, got)
		}
	}
}
