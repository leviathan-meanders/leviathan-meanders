// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// traceRowRE is the first cell of a trace table row: a requirement,
// a test case, or an edge case ID. A TC or E ID is global ("TC-142",
// "E-79", spec 00's form) or spec-prefixed ("TC-01-142", "E-01-079",
// drafts 01 to 28's form). The prefixed form is tried first.
var traceRowRE = regexp.MustCompile(
	`^\| (REQ-\d\d-\d{3}|(?:TC|E)-\d{2}-\d{3}|(?:TC|E)-\d{2,3}) \|`)

// traceIDRE finds test and edge case IDs and ranges in a cell. A
// global ID has two or three digits; a spec-prefixed ID has a 2-digit
// prefix and a 3-digit number. The prefixed form is tried first so
// TC-01-142 is one prefixed ID, not global TC-01 ranged to 142. A
// range keeps the first ID's kind and prefix.
var traceIDRE = regexp.MustCompile(strings.Join([]string{
	`\b(TC|E)-(?:(\d{2})-(\d{3})|(\d{2,3}))`,
	`(?:\s*(?:to|-|–)\s*`,
	`(?:(TC|E)-)?(?:(\d{2})-(\d{3})|(\d{2,3})))?\b`,
}, ""))

// traceFact is one problem the trace check found, with its line.
type traceFact struct {
	line int
	text string
}

// SpecTrace checks one spec's trace tables (spec 00 REQ-00-157, gate
// import row 4): every ID row is unique; every requirement row names
// its rule, at least one test case, and at least one edge case; every
// test case and edge case a requirement names exists; and every test
// case is named by a requirement or names one itself. Example: a
// requirement row whose test column cites a test case with no row is
// refused at its line.
func SpecTrace(content []byte) []traceFact {
	lines := strings.Split(string(content), "\n")
	rows := map[string]int{}
	var bad []traceFact
	cited := map[string]bool{}
	type req struct {
		line  int
		cells []string
	}
	var reqs []req
	var fence fenceState
	for i, ln := range lines {
		if fence.skip(strings.TrimSpace(ln)) {
			continue
		}
		m := traceRowRE.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		if at, ok := rows[m[1]]; ok {
			bad = append(bad, traceFact{i + 1, fmt.Sprintf(
				"%s has a second row (first at line %d)", m[1], at)})
			continue
		}
		rows[m[1]] = i + 1
		if strings.HasPrefix(m[1], "REQ-") {
			reqs = append(reqs, req{i + 1, strings.Split(ln, "|")})
		}
	}
	for _, q := range reqs {
		bad = append(bad, checkTraceReq(q.line, q.cells, rows, cited)...)
	}
	bad = append(bad, uncitedTests(lines, rows, cited)...)
	sort.SliceStable(bad, func(i, j int) bool {
		return bad[i].line < bad[j].line
	})
	return bad
}

// checkTraceReq validates one requirement row's columns and citations.
func checkTraceReq(line int, cells []string, rows map[string]int,
	cited map[string]bool) []traceFact {
	var bad []traceFact
	id := strings.TrimSpace(cells[1])
	if len(cells) < 5 {
		return []traceFact{{line, id + " lacks its test " +
			"and edge case columns"}}
	}
	if strings.TrimSpace(cells[2]) == "" {
		bad = append(bad, traceFact{line, id + " has no rule text"})
	}
	tests := traceIDs(cells[3])
	if !hasIDPrefix(tests, "TC-") {
		bad = append(bad, traceFact{line, id + " names no test case"})
	}
	edges := traceIDs(cells[4])
	if !hasIDPrefix(edges, "E-") {
		bad = append(bad, traceFact{line, id + " names no edge case"})
	}
	for _, t := range append(tests, edges...) {
		cited[t] = true
		if _, ok := rows[t]; !ok {
			bad = append(bad, traceFact{line, id + " names " + t +
				", which has no row"})
		}
	}
	return bad
}

// hasIDPrefix reports whether a cell's expanded IDs contain at least
// one ID with the given prefix ("TC-" or "E-").
func hasIDPrefix(ids []string, prefix string) bool {
	for _, id := range ids {
		if strings.HasPrefix(id, prefix) {
			return true
		}
	}
	return false
}

// uncitedTests lists test case rows that no requirement names and that
// name no requirement themselves.
func uncitedTests(lines []string, rows map[string]int,
	cited map[string]bool) []traceFact {
	var bad []traceFact
	for id, at := range rows {
		if !strings.HasPrefix(id, "TC-") || cited[id] ||
			strings.Contains(lines[at-1], "REQ-") {
			continue
		}
		bad = append(bad, traceFact{at, id + " is named by no " +
			"requirement and names none"})
	}
	return bad
}

// traceIDs expands the TC and E IDs in a cell, ranges included
// ("TC-233 to TC-242" names ten; "TC-01-115 to TC-01-147" names
// thirty-three and keeps the spec prefix).
func traceIDs(cell string) []string {
	var out []string
	for _, loc := range traceIDRE.FindAllStringSubmatchIndex(cell, -1) {
		if cutBeforeDigits(cell, loc[1]) {
			continue
		}
		out = append(out, expandTraceID(groupsAt(cell, loc))...)
	}
	return out
}

// cutBeforeDigits reports a match that stopped just before "-<digit>",
// the tail of a malformed ID such as TC-01-1234; such a match names no
// ID.
func cutBeforeDigits(s string, end int) bool {
	return end+1 < len(s) && s[end] == '-' &&
		s[end+1] >= '0' && s[end+1] <= '9'
}

// groupsAt turns one submatch index list into its strings; an unset
// group is "".
func groupsAt(s string, loc []int) []string {
	out := make([]string, len(loc)/2)
	for i := range out {
		if loc[2*i] >= 0 {
			out[i] = s[loc[2*i]:loc[2*i+1]]
		}
	}
	return out
}

// expandTraceID expands one matched ID or range. A range keeps the
// first ID's kind, prefix, and number width; a reversed, oversized, or
// kind- or prefix-mismatched range names only its first ID.
func expandTraceID(m []string) []string {
	kind, prefix, fromStr := m[1], "", m[4]
	if m[2] != "" {
		prefix, fromStr = m[2]+"-", m[3]
	}
	width := len(fromStr)
	from := 0
	if n, err := strconv.Atoi(fromStr); err == nil {
		from = n
	}
	to := from
	if m[7] != "" || m[8] != "" {
		toKind, toPrefix, toStr := m[5], "", m[8]
		if m[7] != "" {
			toPrefix, toStr = m[6]+"-", m[7]
		}
		same := (toKind == "" || toKind == kind) &&
			(toPrefix == "" || toPrefix == prefix)
		if toNum, err := strconv.Atoi(toStr); err == nil && same &&
			toNum >= from && toNum-from <= 200 {
			to = toNum
		}
	}
	var out []string
	for n := from; n <= to; n++ {
		out = append(out, fmt.Sprintf("%s-%s%0*d",
			kind, prefix, width, n))
	}
	return out
}
