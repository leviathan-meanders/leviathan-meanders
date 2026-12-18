// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// reqRowRE finds one requirement trace row, like "| REQ-00-164 | ...".
var reqRowRE = regexp.MustCompile(`^\| (REQ-[0-9]{2}-[0-9]{3}) \|`)

// reqCiteRE finds a requirement ID shape in a §3 design line.
var reqCiteRE = regexp.MustCompile(`REQ-[0-9]{2}-[0-9]{3}`)

// reqRow is one parsed trace row.
type reqRow struct {
	id   string
	line int
	text string
}

func reqRows(content []byte) []reqRow {
	var out []reqRow
	var fence fenceState
	for i, ln := range strings.Split(string(content), "\n") {
		trim := strings.TrimSpace(ln)
		if fence.skip(trim) {
			continue
		}
		if m := reqRowRE.FindStringSubmatch(ln); m != nil {
			out = append(out, reqRow{m[1], i + 1, trim})
		}
	}
	return out
}

func reqRowMap(content []byte) map[string]string {
	m := map[string]string{}
	for _, r := range reqRows(content) {
		if _, ok := m[r.id]; !ok {
			m[r.id] = r.text
		}
	}
	return m
}

// designLine is one §3 design line with its word count.
type designLine struct {
	line  int
	trim  string
	words int
}

// designLines returns the §3 design lines outside fenced code, from
// the one spec walk (scanSpecLines), so it reads headings and fences
// the same way as parseSpec. Code-map rows (REQ-00-165) are skipped:
// a row maps a file to a requirement, so it neither deepens a
// requirement nor makes a thin one look deep.
func designLines(content []byte) []designLine {
	scan, _ := scanSpecLines(content)
	var out []designLine
	for _, l := range scan {
		if l.sec != 3 || l.trim == "" || codeRowRE.MatchString(l.trim) {
			continue
		}
		out = append(out, designLine{l.no, l.trim,
			len(strings.Fields(l.trim))})
	}
	return out
}

// fenceState tracks fenced code by the CommonMark rule (spec 00 §3.8,
// SRC-00-384): a run of three or more backticks or tildes opens a
// block (a backtick opener's info string may not hold a backtick), and
// only a run of the same mark, at least as long and with nothing after
// it, closes it. Lines are trimmed, so indent is not checked. Every
// spec walker uses it, so they all agree on what is code. Example:
// inside a ``` block, a ~~~ line is code, not a closing fence.
type fenceState struct {
	mark byte
	n    int
}

// step reports whether trim (a trimmed line) opens or closes a block.
func (f *fenceState) step(trim string) bool {
	if trim == "" || (trim[0] != '`' && trim[0] != '~') {
		return false
	}
	n := len(trim) - len(strings.TrimLeft(trim, trim[:1]))
	switch {
	case n < 3:
		return false
	case f.n == 0:
		if trim[0] == '`' && strings.Contains(trim[n:], "`") {
			return false
		}
		f.mark, f.n = trim[0], n
		return true
	case trim[0] == f.mark && n >= f.n &&
		strings.TrimSpace(trim[n:]) == "":
		f.n = 0
		return true
	}
	return false
}

// open reports whether the walk is inside a fenced block.
func (f *fenceState) open() bool { return f.n > 0 }

// skip reports a line a walker must not read: a fence line or code.
func (f *fenceState) skip(trim string) bool {
	return f.step(trim) || f.open()
}

// uniqueIDs removes repeated IDs while keeping their order.
func uniqueIDs(ids []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// reqIDsIn returns the whole REQ IDs cited in text, in order, with no
// repeats. A hyphen or identifier byte beside an ID makes it part of a
// longer token, which is not a citation.
func reqIDsIn(text string) []string {
	var out []string
	for _, loc := range reqCiteRE.FindAllStringIndex(text, -1) {
		if loc[0] > 0 && tokenByte(text[loc[0]-1]) {
			continue
		}
		if loc[1] < len(text) && tokenByte(text[loc[1]]) {
			continue
		}
		out = append(out, text[loc[0]:loc[1]])
	}
	return uniqueIDs(out)
}

// citeStats holds the §3 citing-line count and word total per REQ ID.
type citeStats struct {
	count map[string]int
	words map[string]int
}

// designCites totals, for each REQ ID, the §3 design lines that cite
// it and the words on those lines. One line citing an ID twice counts
// once.
func designCites(lines []designLine) citeStats {
	s := citeStats{count: map[string]int{}, words: map[string]int{}}
	for _, d := range lines {
		for _, id := range reqIDsIn(d.trim) {
			s.count[id]++
			s.words[id] += d.words
		}
	}
	return s
}

// specScanLine is one non-fenced spec line with its 1-based line
// number and section number.
type specScanLine struct {
	no   int
	sec  int
	text string
	trim string
}

// SpecDepth checks that a spec has enough depth (REQ-00-164, TC-265,
// TC-266): full §3 design prose, clean-room notes in §7, complete §4
// TC and §5 E rows, Given/When/Then in §6, a §8 REQ row, and no
// placeholder in a trace row. Example: a spec whose §3 holds only "x"
// is refused at the §3 heading.
func SpecDepth(content []byte) []traceFact {
	s := parseSpec(content)
	scan, heads := scanSpecLines(content)
	bad := append(specSectionDepth(s, scan, heads), specRowDepth(scan)...)
	sort.SliceStable(bad, func(i, j int) bool {
		return bad[i].line < bad[j].line
	})
	return bad
}

// scanSpecLines walks a spec once, skipping fenced code and mapping
// each other line to its section. heads keeps the first heading line
// of each section, using the same exact heading form as parseSpec.
func scanSpecLines(content []byte) ([]specScanLine, map[int]int) {
	lines := strings.Split(string(content), "\n")
	heads := map[int]int{}
	var out []specScanLine
	sec := 0
	var fence fenceState
	for i, ln := range lines {
		trim := strings.TrimSpace(ln)
		if fence.skip(trim) {
			continue
		}
		if m := specHead.FindStringSubmatch(ln); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil {
				sec = n
			}
			if heads[sec] == 0 {
				heads[sec] = i + 1
			}
			continue
		}
		out = append(out, specScanLine{i + 1, sec, ln, trim})
	}
	return out, heads
}

// countSectRows counts strict trace rows of one kind in one section.
func countSectRows(scan []specScanLine, sec, kind int) int {
	n := 0
	for _, ln := range scan {
		if ln.sec == sec && specRowKind(ln.text) == kind {
			n++
		}
	}
	return n
}

// specSectionDepth checks the presence and word floors of the spec's
// fixed sections: §3, §4, §5, §6, §7, and §8.
func specSectionDepth(s specDoc, scan []specScanLine,
	heads map[int]int) []traceFact {
	var bad []traceFact
	need := max(20*countSectRows(scan, 8, rowREQ), 40)
	words := 0
	for _, ln := range scan {
		if ln.sec == 3 && !codeRowRE.MatchString(ln.trim) {
			words += len(strings.Fields(ln.trim))
		}
	}
	if words < need {
		bad = append(bad, traceFact{heads[3], fmt.Sprintf(
			"section 3 Design is thin: %d words, need at least %d",
			words, need)})
	}
	if w7 := len(strings.Fields(strings.Join(s.bodies[7], " "))); w7 < 10 {
		bad = append(bad, traceFact{heads[7], fmt.Sprintf(
			"section 7 Clean-room implementation notes is thin: "+
				"%d words, need at least 10", w7)})
	}
	if countSectRows(scan, 4, rowTC) == 0 {
		bad = append(bad, traceFact{heads[4],
			"section 4 Test cases has no TC row"})
	}
	if countSectRows(scan, 5, rowE) == 0 {
		bad = append(bad, traceFact{heads[5],
			"section 5 Edge cases has no E row"})
	}
	bad = append(bad, bddDepth(s.bodies[6], heads[6])...)
	if countSectRows(scan, 8, rowREQ) == 0 {
		bad = append(bad, traceFact{heads[8],
			"section 8 Requirement IDs and trace has no REQ row"})
	}
	return bad
}

// bddDepth reports which Given, When, and Then markers §6 lacks.
func bddDepth(bodies []string, line int) []traceFact {
	var missing []string
	for _, word := range []string{"Given", "When", "Then"} {
		if !hasBDDMarker(bodies, word) {
			missing = append(missing, word)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return []traceFact{{line, "section 6 BDD scenarios lacks " +
		strings.Join(missing, "/")}}
}

// hasBDDMarker reports a §6 line that starts with word after any
// leading bullet. Example: "- Given a spec" and "Given a spec" count;
// "given a spec" does not.
func hasBDDMarker(bodies []string, word string) bool {
	for _, ln := range bodies {
		t := strings.TrimSpace(ln)
		for strings.HasPrefix(t, "- ") ||
			strings.HasPrefix(t, "* ") ||
			strings.HasPrefix(t, "+ ") {
			t = strings.TrimSpace(t[2:])
		}
		if strings.HasPrefix(t, word+" ") {
			return true
		}
	}
	return false
}

// specRowDepth checks every TC, E, and REQ row for missing cells or a
// placeholder phrase.
func specRowDepth(scan []specScanLine) []traceFact {
	var bad []traceFact
	for _, ln := range scan {
		kind := specRowKind(ln.text)
		if kind == rowNone {
			continue
		}
		bad = append(bad, specRowFacts(ln, kind)...)
	}
	return bad
}

// specRowKind names a trace row by the shared SpecTrace pattern, so a
// malformed ID cannot satisfy a depth floor. A header or separator row
// is rowNone.
func specRowKind(line string) int {
	m := traceRowRE.FindStringSubmatch(line)
	if m == nil {
		return rowNone
	}
	switch {
	case strings.HasPrefix(m[1], "TC-"):
		return rowTC
	case strings.HasPrefix(m[1], "E-"):
		return rowE
	case strings.HasPrefix(m[1], "REQ-"):
		return rowREQ
	}
	return rowNone
}

const (
	rowNone = iota
	rowTC
	rowE
	rowREQ
)

// specRowFacts checks one row's cells and placeholder phrases.
func specRowFacts(ln specScanLine, kind int) []traceFact {
	var bad []traceFact
	cells := strings.Split(ln.text, "|")
	id := specRowID(cells)
	switch kind {
	case rowTC:
		if len(cells) < 6 || strings.TrimSpace(cells[2]) == "" ||
			strings.TrimSpace(cells[3]) == "" {
			bad = append(bad, traceFact{ln.no, fmt.Sprintf(
				"row %s lacks its test or expected result", id)})
		}
	case rowE:
		if len(cells) < 5 || strings.TrimSpace(cells[2]) == "" ||
			strings.TrimSpace(cells[3]) == "" {
			bad = append(bad, traceFact{ln.no, fmt.Sprintf(
				"row %s lacks its edge case or handling", id)})
		}
	}
	if phrase := placeholderPhrase(ln.text); phrase != "" {
		bad = append(bad, traceFact{ln.no, fmt.Sprintf(
			"row %s uses a placeholder phrase %q", id, phrase)})
	}
	return bad
}

// specRowID returns the ID cell of a table row.
func specRowID(cells []string) string {
	if len(cells) > 1 {
		if id := strings.TrimSpace(cells[1]); id != "" {
			return id
		}
	}
	return "?"
}

// placeholderPhrases are the truncation placeholders refused in a
// trace row, in the order reported.
var placeholderPhrases = []string{
	"tbd", "todo", "to be decided", "and so on", "see later",
	"similar to above", "etc.",
}

// placeholderPhrase returns the first placeholder phrase in line, in
// any letter case, or "".
func placeholderPhrase(line string) string {
	low := strings.ToLower(line)
	for _, phrase := range placeholderPhrases {
		if strings.Contains(low, phrase) {
			return phrase
		}
	}
	return ""
}
