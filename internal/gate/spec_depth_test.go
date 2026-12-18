// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"strings"
	"testing"
)

// TC-265, REQ-00-164: a spec must have real depth, so a thin,
// incomplete, or placeholder row cannot pass the gate.
const (
	goodTCRow = "| TC-01 | Stage a complete spec | Passes | 1 |"
	goodERow  = "| E-01 | An empty repository | " +
		"Fail closed and name the missing file |"
	thinSpec = `# Thin spec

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
)

// replaceSection replaces the body of one exact heading with body.
func replaceSection(t *testing.T, spec, heading, body string) string {
	t.Helper()
	var out []string
	inside, done := false, false
	for _, line := range splitLines([]byte(spec)) {
		switch {
		case line == heading:
			out = append(out, line, body)
			inside = true
		case inside && strings.HasPrefix(line, "## "):
			inside = false
			done = true
			out = append(out, line)
		case !inside:
			out = append(out, line)
		}
	}
	if !done {
		t.Fatalf("heading %q not found", heading)
	}
	return strings.Join(out, "\n")
}

// specEntry returns the loaded entry for path, or fails the test.
func specEntry(t *testing.T, idx *Index, path string) Entry {
	t.Helper()
	for _, e := range idx.Entries {
		if e.Path == path {
			return e
		}
	}
	t.Fatalf("%s missing from the specs index", path)
	return Entry{}
}

// specWithFourReqs keeps the design small while adding three more REQ
// rows, so 20 words per REQ row is not met.
func specWithFourReqs() string {
	extra := "| REQ-00-002 | Second rule with a full test and edge | " +
		"TC-01 | E-01 |\n" +
		"| REQ-00-003 | Third rule with a full test and edge | " +
		"TC-01 | E-01 |\n" +
		"| REQ-00-112 | Fourth rule with a full test and edge | " +
		"TC-01 | E-01 |\n"
	return strings.Replace(goodSpec, "## 9. Open questions",
		extra+"\n## 9. Open questions", 1)
}

// TestSpecDepthGood: a deep spec with one REQ row passes.
func TestSpecDepthGood(t *testing.T) {
	t.Parallel()
	if got := SpecDepth([]byte(goodSpec)); len(got) != 0 {
		t.Fatalf("a deep spec must pass: %+v", got)
	}
}

// TestSpecDepthRejects: thin bodies, missing rows, empty cells, and
// missing Given/When/Then each fail.
func TestSpecDepthRejects(t *testing.T) {
	t.Parallel()
	bdd := "## 6. BDD scenarios"
	cases := []struct {
		name string
		body string
		want string
	}{
		{"thin design", replaceSection(t, goodSpec, "## 3. Design",
			"Short design."), "section 3 Design is thin"},
		{"thin clean-room", replaceSection(t, goodSpec,
			"## 7. Clean-room implementation notes", "Own words."),
			"section 7 Clean-room implementation notes is thin"},
		{"no test row", removeLine(goodSpec, goodTCRow),
			"section 4 Test cases has no TC row"},
		{"empty test cell", replaceLine(goodSpec, goodTCRow,
			"| TC-01 |  | Passes | 1 |"),
			"row TC-01 lacks its test or expected result"},
		{"empty expected cell", replaceLine(goodSpec, goodTCRow,
			"| TC-01 | Stage a complete spec |  | 1 |"),
			"row TC-01 lacks its test or expected result"},
		{"no edge row", removeLine(goodSpec, goodERow),
			"section 5 Edge cases has no E row"},
		{"empty edge case", replaceLine(goodSpec, goodERow,
			"| E-01 |  | Fail closed |"),
			"row E-01 lacks its edge case or handling"},
		{"empty edge handling", replaceLine(goodSpec, goodERow,
			"| E-01 | An empty repository |  |"),
			"row E-01 lacks its edge case or handling"},
		{"no bdd keywords", replaceSection(t, goodSpec, bdd,
			"No keywords here."),
			"section 6 BDD scenarios lacks Given/When/Then"},
		{"bdd lacks given", replaceSection(t, goodSpec, bdd,
			"When the gate runs\nThen it passes"), "lacks Given"},
		{"bdd lacks when", replaceSection(t, goodSpec, bdd,
			"Given a spec\nThen it passes"), "lacks When"},
		{"bdd lacks then", replaceSection(t, goodSpec, bdd,
			"Given a spec\nWhen it runs"), "lacks Then"},
		{"no req row", removeLine(goodSpec, goodReq),
			"section 8 Requirement IDs and trace has no REQ row"},
		{"thin design for rows", specWithFourReqs(),
			"section 3 Design is thin"},
	}
	for _, c := range cases {
		got := SpecDepth([]byte(c.body))
		if !hasFact(got, c.want) {
			t.Errorf("%s: want %q in %+v", c.name, c.want, got)
		}
	}
}

// TestSpecDepthPlaceholders: placeholder words in any TC, E, or REQ row
// fail.
func TestSpecDepthPlaceholders(t *testing.T) {
	t.Parallel()
	words := []string{"TBD", "TODO", "to be decided", "and so on",
		"see later", "similar to above", "etc.", "`TBD`"}
	for _, word := range words {
		body := replaceLine(goodSpec, goodTCRow,
			"| TC-01 | Stage a spec "+word+" | Passes | 1 |")
		if got := SpecDepth([]byte(body)); !hasFact(got,
			"placeholder phrase") {
			t.Errorf("TC row with %q: %+v", word, got)
		}
	}
	for _, c := range []struct {
		name string
		body string
	}{
		{"edge row TBD", replaceLine(goodSpec, goodERow,
			"| E-01 | An empty repository TBD | Fail closed |")},
		{"req row TODO", replaceLine(goodSpec, goodReq,
			"| REQ-00-001 | The gate accepts TODO | TC-01 | E-01 |")},
	} {
		if got := SpecDepth([]byte(c.body)); !hasFact(got,
			"placeholder phrase") {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

// hasFact reports whether one traceFact text holds want.
func hasFact(facts []traceFact, want string) bool {
	for _, f := range facts {
		if strings.Contains(f.text, want) {
			return true
		}
	}
	return false
}

// TC-265, REQ-00-164: every committed spec passes the depth check.
func TestRealSpecsDepth(t *testing.T) {
	t.Parallel()
	for _, f := range realSpecFiles(t) {
		for _, b := range SpecDepth(readRepoFile(t, f)) {
			t.Errorf("%s:%d: %s", f, b.line, b.text)
		}
	}
}

// TC-265, REQ-00-164: every tracked spec is loaded from the
// staged tree, even when only a code file is staged.
func TestLoadSpecsReadsUnchanged(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "base")
	writeAt(t, dir, "modules/mod_x/a.go",
		"// SPDX-License-Identifier: Apache-2.0\npackage x\n")
	runGit(t, dir, "add", "modules/mod_x/a.go")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(idx.Changed, "specs/00-gates.md") {
		t.Fatal("the spec must not be part of the staged change")
	}
	sidx, err := LoadSpecs(dir, idx)
	if err != nil {
		t.Fatal(err)
	}
	e := specEntry(t, sidx, "specs/00-gates.md")
	if strings.TrimSpace(string(e.Content)) !=
		strings.TrimSpace(fixtureSpec(goodSpec)) {
		t.Fatalf("unchanged spec content not loaded: %q", e.Content)
	}
	r := &Report{}
	CheckSpecs(sidx, r)
	if !r.OK() {
		t.Fatalf("the unchanged good spec failed: %v", r.Findings)
	}
}

// TestCheckTrackedSpecsClean: a deep tracked spec and an unrelated
// staged code change pass the tracked-spec check.
func TestCheckTrackedSpecsClean(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "base")
	writeAt(t, dir, "modules/mod_x/a.go",
		"// SPDX-License-Identifier: Apache-2.0\npackage x\n")
	runGit(t, dir, "add", "modules/mod_x/a.go")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(idx.Changed, "specs/00-gates.md") {
		t.Fatal("the spec must not be staged")
	}
	r := &Report{}
	CheckTrackedSpecs(dir, idx, r)
	if !r.OK() {
		t.Fatalf("clean tracked specs failed: %v", r.Findings)
	}
}

// assertThinFinding: the report fails at the thin spec with a depth rule.
func assertThinFinding(t *testing.T, r *Report) {
	t.Helper()
	for _, f := range r.Findings {
		if f.Path == "specs/01-thin.md" &&
			strings.Contains(f.Rule, "thin") {
			return
		}
	}
	t.Fatalf("no thin-spec finding for specs/01-thin.md: %+v", r.Findings)
}

// TC-265, REQ-00-164: a thin spec that is already committed
// blocks an unrelated code commit, and the finding names that spec.
func TestCheckAllThinSpecBlocksCode(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "base")
	writeAt(t, dir, "specs/01-thin.md", thinSpec)
	commitAll(t, dir, "thin spec")
	writeAt(t, dir, "modules/mod_x/a.go",
		"// SPDX-License-Identifier: Apache-2.0\npackage x\n")
	runGit(t, dir, "add", "modules/mod_x/a.go")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(idx.Changed, "specs/01-thin.md") {
		t.Fatal("the thin spec must be committed, not staged")
	}
	r := &Report{}
	CheckTrackedSpecs(dir, idx, r)
	assertThinFinding(t, r)
	r = &Report{}
	CheckAll(dir, idx, r)
	assertThinFinding(t, r)
}

// TC-267, REQ-00-164: a receipt without a
// spec-depth-review PASS is refused, naming the skill.
func TestReceiptRefusesMissingSpecDepthPass(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "base")
	writeAt(t, dir, "modules/mod_x/a.go",
		"// SPDX-License-Identifier: Apache-2.0\npackage x\n")
	runGit(t, dir, "add", "modules/mod_x/a.go")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeSkillPins(t, vaultPath(dir), dir)
	all := skillRecords(t, dir, idx)
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: drop(all, "spec-depth-review")}
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), "spec-depth-review") {
		t.Fatalf("signing must name the missing spec-depth-review: %v", err)
	}
}

// TC-265, REQ-00-164: prefixed TC, E, and REQ rows count toward depth,
// and a malformed prefix leaves the section without its row.
func TestSpecDepthPrefixedRows(t *testing.T) {
	t.Parallel()
	tc := "| TC-01-001 | Stage a complete spec | Passes | 1 |"
	e := "| E-01-079 | An empty repository | " +
		"Fail closed and name the missing file |"
	req := "| REQ-01-001 | The gate accepts a spec with all nine " +
		"sections and full design depth | TC-01-001 | E-01-079 |"
	good := replaceLine(goodSpec, goodTCRow, tc)
	good = replaceLine(good, goodERow, e)
	good = replaceLine(good, goodReq, req)
	if got := SpecDepth([]byte(good)); len(got) != 0 {
		t.Fatalf("prefixed rows must count as depth: %+v", got)
	}
	cases := []struct{ name, want, body string }{
		{"malformed TC prefix", "section 4 Test cases has no TC row",
			replaceLine(good, tc,
				"| TC-1-142 | Stage a complete spec | Passes | 1 |")},
		{"malformed E prefix", "section 5 Edge cases has no E row",
			replaceLine(good, e,
				"| E-1-079 | An empty repository | Fail closed |")},
		{"empty prefixed TC cell",
			"row TC-01-001 lacks its test or expected result",
			replaceLine(good, tc,
				"| TC-01-001 |  | Passes | 1 |")},
	}
	for _, c := range cases {
		if got := SpecDepth([]byte(c.body)); !hasFact(got, c.want) {
			t.Errorf("%s: want %q in %+v", c.name, c.want, got)
		}
	}
}

// TC-265, REQ-00-164: LoadSpecs keeps a deleted spec entry (with
// Deleted intact and no blob read) and skips symlinks and gitlinks.
func TestLoadSpecsDeletedAndModes(t *testing.T) {
	t.Parallel()
	idx := &Index{
		Entries: []Entry{
			{Path: "specs/01-del.md", NewMode: "000000", Deleted: true},
			{Path: "specs/02-lnk.md", NewMode: "120000"},
			{Path: "specs/03-sub.md", NewMode: "160000"},
			{Path: "specs/04-reg.md", NewMode: "100644", Content: []byte("ok")},
		},
		Paths: map[string]bool{
			"specs/04-reg.md": true,
			"specs/05-lnk.md": true,
			"specs/06-sub.md": true,
		},
		Modes: map[string]string{
			"specs/04-reg.md": "100644",
			"specs/05-lnk.md": "120000",
			"specs/06-sub.md": "160000",
		},
		SHAs: map[string]string{},
	}
	got, err := LoadSpecs("", idx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Entries) != 2 {
		t.Fatalf("want 2 entries, got %+v", got.Entries)
	}
	del := got.Entries[0]
	if del.Path != "specs/01-del.md" || !del.Deleted || del.Content != nil {
		t.Fatalf("unexpected deleted entry: %+v", del)
	}
	if got.Entries[1].Path != "specs/04-reg.md" {
		t.Fatalf("unexpected second entry: %+v", got.Entries[1])
	}
}
