// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
	"testing"
)

// mdNumbered returns n different Markdown lines starting at from.
func mdNumbered(from, n int) string {
	var b strings.Builder
	for i := from; i < from+n; i++ {
		fmt.Fprintf(&b, "Line %d of the spec.\n", i)
	}
	return b.String()
}

// dupFindings runs the duplicate check on one staged file.
func dupFindings(path, text string) []Finding {
	idx := &Index{Entries: []Entry{{Path: path, Status: "M",
		Content: []byte(text)}}}
	var r Report
	CheckMarkdownDuplicates(idx, &r)
	return r.Findings
}

// TC-245, REQ-00-143, L-016: a Markdown file holding the same block
// of 40 varied lines twice is refused, naming where the copy starts.
func TestMarkdownDuplicates(t *testing.T) {
	t.Parallel()
	spec := mdNumbered(1, 2030)
	// The L-016 accident: most of the spec pasted again at the end.
	doubled := spec + mdNumbered(1, 1820)
	got := dupFindings("specs/00-gates.md", doubled)
	if len(got) != 1 || got[0].Line != 2031 ||
		!strings.Contains(got[0].Fix, "L-016") {
		t.Fatalf("the doubled spec was not refused at 2031: %v", got)
	}
	block := mdNumbered(5000, 40)
	if got := dupFindings("docs/A.MD", block+mdNumbered(1, 3)+
		block); len(got) != 1 || got[0].Line != 44 {
		t.Errorf("a repeated 40-line block was not refused: %v", got)
	}
	pass := map[string]string{
		"39 lines repeated": mdNumbered(1, 39) + "x\n" +
			mdNumbered(1, 39),
		"blank and rule lines": strings.Repeat("---\n\n", 100),
		"not Markdown":         block + block,
		"no repeat":            spec,
	}
	for name, text := range pass {
		path := "docs/a.md"
		if name == "not Markdown" {
			path = "docs/a.txt"
		}
		if got := dupFindings(path, text); len(got) != 0 {
			t.Errorf("%s: want no finding, got %v", name, got)
		}
	}
}

// A deleted or binary Markdown entry is not read.
func TestMarkdownDuplicatesSkips(t *testing.T) {
	t.Parallel()
	block := mdNumbered(1, 40)
	idx := &Index{Entries: []Entry{
		{Path: "a.md", Deleted: true, Content: []byte(block + block)},
		{Path: "b.md", Binary: true, Content: []byte(block + block)},
		{Path: "c.md", TypeChanged: true, Content: []byte(block + block)},
	}}
	var r Report
	CheckMarkdownDuplicates(idx, &r)
	if len(r.Findings) != 0 {
		t.Errorf("skipped entries were judged: %v", r.Findings)
	}
}

// TC-245, REQ-00-143: exact overlap (offset 39 vs 40) and distinct
// non-blank line count (9 vs 10) boundaries for duplicate detection.
func TestMarkdownDuplicatesBoundaries(t *testing.T) {
	t.Parallel()
	overlap := mdNumbered(1, 39) + mdNumbered(1, 39) + mdNumbered(1, 1)
	if got := dupFindings("docs/a.md", overlap); len(got) != 0 {
		t.Errorf("offset 39 (overlap) must pass, got %v", got)
	}
	nonOverlap := mdNumbered(1, 40) + mdNumbered(1, 40)
	if got := dupFindings("docs/a.md", nonOverlap); len(got) != 1 ||
		got[0].Line != 41 {
		t.Errorf("offset 40 must fail at line 41, got %v", got)
	}
	nine := mdNumbered(1, 9) + strings.Repeat("\n", 31)
	if got := dupFindings("docs/a.md", nine+nine); len(got) != 0 {
		t.Errorf("9 distinct non-blank lines must pass, got %v", got)
	}
	ten := mdNumbered(1, 10) + strings.Repeat("\n", 30)
	if got := dupFindings("docs/a.md", ten+ten); len(got) != 1 ||
		got[0].Line != 41 {
		t.Errorf("10 distinct non-blank lines must fail at 41, got %v",
			got)
	}
}

// TC-245, TC-40, REQ-00-004, REQ-00-143: CheckCI and CheckFull check
// every tracked Markdown file via FullIndex even with nothing staged.
func TestMarkdownDuplicatesCIAndFull(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	block := mdNumbered(1, 40)
	doubled := block + block
	writeAt(t, dir, "docs/dup.md", doubled)
	runGit(t, dir, "add", "docs/dup.md")
	runGit(t, dir, "-c", "user.name=t", "-c", "user.email=t@example.com",
		"commit", "-q", "-m", "commit duplicate doc")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.Entries) != 0 {
		t.Fatalf("want no staged entries, got %d", len(idx.Entries))
	}
	runs := []struct {
		name string
		fn   func(string, *Index, *Report)
	}{
		{"CheckCI", CheckCI},
		{"CheckFull", CheckFull},
	}
	for _, tc := range runs {
		var r Report
		tc.fn(dir, idx, &r)
		found := false
		for _, f := range r.Findings {
			if f.Path == "docs/dup.md" && f.Line == 41 &&
				strings.Contains(f.Fix, "L-016") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: want docs/dup.md:41 duplicate, got %v",
				tc.name, r.Findings)
		}
	}
}
