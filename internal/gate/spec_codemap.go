// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// codeRowRE finds one code-map row, like
// "| CODE-00-001 | `internal/gate/spec.go` | REQ-00-157 | ... |".
var codeRowRE = regexp.MustCompile(
	`^\| (CODE-[0-9]{2}-[0-9]{3}) \|(.*)\|\s*$`)

// minCodeWords is the least words a code-map row must use to say what
// the file does.
const minCodeWords = 6

// IsCodePath reports a tracked path that is code: a source file by the
// one owner list in names.go (IsSource: sourceExt and sourceBase, in
// any letter case, so BUCK and Buck both count), or a GitHub workflow,
// which holds shell steps. Markup and style sheets are source for the
// size and licence checks but are not code in the rulebook's code
// list (section 10.1), so they need no code-map row.
func IsCodePath(p string) bool {
	if IsSource(p) {
		return !markupExt[extOf(p)]
	}
	return isWorkflowPath(p)
}

// markupExt are the source endings that are not code (REQ-00-165).
var markupExt = map[string]bool{"html": true, "css": true,
	"scss": true}

// codeRow is one parsed code-map row.
type codeRow struct {
	id, file, spec, what string
	reqs                 []string
	line                 int
}

func parseCodeRow(spec, ln string, line int) (codeRow, string) {
	m := codeRowRE.FindStringSubmatch(ln)
	cells := strings.Split(m[2], "|")
	if len(cells) != 3 {
		return codeRow{}, m[1] + " must have 4 cells: ID, file, " +
			"requirements, and what the file does"
	}
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return codeRow{id: m[1], file: strings.Trim(cells[0], "`"),
		spec: spec, reqs: reqCiteRE.FindAllString(cells[1], -1),
		what: cells[2], line: line}, ""
}

// codeRows returns every code-map row of one spec outside fenced code.
func codeRows(spec string, content []byte) ([]codeRow, []traceFact) {
	var rows []codeRow
	var bad []traceFact
	var fence fenceState
	for i, ln := range strings.Split(string(content), "\n") {
		if fence.skip(strings.TrimSpace(ln)) || !codeRowRE.MatchString(ln) {
			continue
		}
		row, msg := parseCodeRow(spec, ln, i+1)
		if msg != "" {
			bad = append(bad, traceFact{i + 1, msg})
			continue
		}
		rows = append(rows, row)
	}
	return rows, bad
}

// checkCodeRow reports one row's faults: a file that is not tracked
// code, no requirement, a requirement this spec does not trace, or too
// few words.
func checkCodeRow(c codeRow, reqs map[string]string,
	paths map[string]bool, r *Report) {
	fail := func(f string, a ...any) {
		r.Fail(c.spec, c.line, c.id+": "+fmt.Sprintf(f, a...),
			"fix the code map row (REQ-00-165)")
	}
	if !paths[c.file] || !IsCodePath(c.file) {
		fail("%s is not a tracked code file", c.file)
	}
	if len(c.reqs) == 0 {
		fail("names no requirement for %s", c.file)
	}
	for _, id := range c.reqs {
		if _, ok := reqs[id]; !ok {
			fail("cites %s, which has no trace row in this spec", id)
		}
	}
	if n := len(strings.Fields(c.what)); n < minCodeWords {
		fail("says what the file does in %d words, need at least %d",
			n, minCodeWords)
	}
}

// specEntries returns the checkable spec entries of an index.
func specEntries(idx *Index) []Entry {
	var out []Entry
	for _, e := range idx.Entries {
		if e.Deleted || e.TypeChanged || e.Binary ||
			!specCandidate(e.Path) {
			continue
		}
		out = append(out, e)
	}
	return out
}

// CheckCodeMap blocks code that no in-depth spec describes, however
// old it is (REQ-00-165): every tracked code file must appear in
// exactly one code-map row of a tracked spec, and that row must cite a
// requirement the same spec traces. The index must hold every tracked
// spec with its content and every tracked path.
func CheckCodeMap(idx *Index, r *Report) {
	mapped := map[string]string{}
	ids := map[string]string{}
	for _, e := range specEntries(idx) {
		rows, bad := codeRows(e.Path, e.Content)
		for _, b := range bad {
			r.Fail(e.Path, b.line, b.text,
				"fix the code map row (REQ-00-165)")
		}
		reqs := reqRowMap(e.Content)
		for _, c := range rows {
			where := fmt.Sprintf("%s:%d", e.Path, c.line)
			if first, dup := ids[c.id]; dup {
				r.Fail(e.Path, c.line, c.id+" is used twice (first at "+
					first+")", "give each row its own ID")
			}
			ids[c.id] = where
			if first, dup := mapped[c.file]; dup {
				r.Fail(e.Path, c.line, c.file+" is mapped twice "+
					"(first at "+first+")", "keep one row per file")
			}
			mapped[c.file] = where
			checkCodeRow(c, reqs, idx.Paths, r)
		}
	}
	checkUnmapped(idx.Paths, mapped, r)
}

// checkUnmapped fails every tracked code file no spec maps.
func checkUnmapped(paths map[string]bool, mapped map[string]string,
	r *Report) {
	var miss []string
	for p := range paths {
		if IsCodePath(p) && mapped[p] == "" {
			miss = append(miss, p)
		}
	}
	sort.Strings(miss)
	for _, p := range miss {
		r.Fail(p, 0, "this code has no in-depth spec: no spec "+
			"code map row names it",
			"add a CODE row to the owning spec that names the file, "+
				"its requirements, and what it does (REQ-00-165)")
	}
}
