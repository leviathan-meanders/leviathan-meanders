// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// specIDRef finds a test case, edge case, or requirement ID.
var specIDRef = regexp.MustCompile(`\b(?:TC|E|REQ)-[0-9]+(?:-[0-9]+)?\b`)

// specZeroID keeps only spec 00 shapes: REQ-00-NNN and the unprefixed
// TC-N and E-N. A prefixed ID such as TC-01-142 or REQ-01-001 belongs to
// another spec and is cited only as a parser example.
var specZeroID = regexp.MustCompile(`^(REQ-00-[0-9]{3}|(TC|E)-[0-9]+)$`)

// specIDRow finds the ID that starts a table row in a spec.
var specIDRow = regexp.MustCompile(
	`(?m)^\| *((?:TC|E|REQ)-[0-9]+(?:-[0-9]+)?) *\|`)

// specRowCounts counts how many table rows each ID starts.
func specRowCounts(t *testing.T, path string) map[string]int {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	counts := map[string]int{}
	for _, m := range specIDRow.FindAllSubmatch(b, -1) {
		counts[string(m[1])]++
	}
	return counts
}

// citedIDs maps each ID cited in the matched Go files to the first file.
func citedIDs(t *testing.T, globs ...string) map[string]string {
	t.Helper()
	cited := map[string]string{}
	for _, g := range globs {
		files, err := filepath.Glob(g)
		if err != nil || len(files) == 0 {
			t.Fatalf("no Go files match %s (%v)", g, err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatalf("read %s: %v", f, err)
			}
			for _, id := range specIDRef.FindAll(b, -1) {
				if !specZeroID.Match(id) {
					continue
				}
				if _, ok := cited[string(id)]; !ok {
					cited[string(id)] = f
				}
			}
		}
	}
	return cited
}

// REQ-00-049: every test, edge-case, and requirement ID that a gate
// test or gate source file cites is one row in spec 00, so test labels
// and code comments cannot drift.
func TestCitedSpecIDsExist(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	rows := specRowCounts(t, filepath.Join(root, "specs", "00-gates.md"))
	if len(rows) < 100 {
		t.Fatalf("spec 00 rows not found: %d", len(rows))
	}
	cited := citedIDs(t, "*.go",
		filepath.Join(root, "cmd", "lm-gate", "*.go"))
	var bad []string
	for id, file := range cited {
		if rows[id] != 1 {
			bad = append(bad, file+": "+id)
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Errorf("cited IDs that are not exactly one spec 00 row:\n%s",
			strings.Join(bad, "\n"))
	}
}

// The row finder counts duplicates and ignores IDs in prose.
func TestSpecRowCounts(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "s.md")
	body := "| TC-01 | a |\n| TC-01 | b |\n| E-02 | c |\nsee TC-03\n"
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got := specRowCounts(t, p)
	if got["TC-01"] != 2 || got["E-02"] != 1 || got["TC-03"] != 0 {
		t.Fatalf("bad row counts: %v", got)
	}
}
