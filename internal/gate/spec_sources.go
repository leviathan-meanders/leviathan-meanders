// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strings"
)

// srcRowRE finds one source row, like
// "| SRC-00-001 | doc | https://example.invalid/x | REQ-00-001 | ... |".
var srcRowRE = regexp.MustCompile(
	`^\| (SRC-[0-9]{2}-[0-9]{3}) \|(.*)\|\s*$`)

// srcKindRE maps each source kind to the shape of its identifier.
var srcKindRE = map[string]*regexp.Regexp{
	// A granted or published patent number, like US10599740B1.
	"patent": regexp.MustCompile(
		`^(US|EP|WO|JP|CN|KR|DE|GB)[0-9]{5,11}[A-Z][0-9]?$`),
	// An arXiv ID or a DOI, like arXiv:2104.08663 or doi:10.1137/x.
	"paper": regexp.MustCompile(strings.Join([]string{
		`^(arXiv:[0-9]{4}\.[0-9]{4,5}`,
		`(v[0-9]+)?|(?i:doi):10\.[0-9]{4,9}/\S+)$`}, "")),
	// One public technical document, named by its https address.
	"doc": regexp.MustCompile(strings.Join([]string{
		`^https://[A-Za-z0-9.-]+\.[a-z]{2,}`, `(/\S*)?$`}, "")),
	// A tracked owner decision record: an ADR or the rulebook.
	"decision": regexp.MustCompile(
		`^(docs/adr/[0-9]{4}-[a-z0-9-]+\.md|CLAUDE\.md)$`),
}

// minSourceWords is the least words a source row must use to say, in
// our own words, what the requirement took from the source.
const minSourceWords = 8

// srcRow is one parsed source row.
type srcRow struct {
	id, kind, ident, used string
	reqs                  []string
	line                  int
}

func parseSrcRow(ln string, line int) (srcRow, string) {
	m := srcRowRE.FindStringSubmatch(ln)
	cells := strings.Split(m[2], "|")
	if len(cells) != 4 {
		return srcRow{}, m[1] + " must have 5 cells: ID, kind, " +
			"identifier, requirements, and what was used"
	}
	for i := range cells {
		cells[i] = strings.Trim(strings.TrimSpace(cells[i]), "`")
	}
	return srcRow{id: m[1], kind: cells[0], ident: cells[1],
		reqs: reqCiteRE.FindAllString(cells[2], -1),
		used: cells[3], line: line}, ""
}

// srcRows returns every source row outside fenced code, with the
// facts for rows that cannot be parsed.
func srcRows(content []byte) ([]srcRow, []traceFact) {
	var rows []srcRow
	var bad []traceFact
	var fence fenceState
	for i, ln := range strings.Split(string(content), "\n") {
		if fence.skip(strings.TrimSpace(ln)) || !srcRowRE.MatchString(ln) {
			continue
		}
		row, msg := parseSrcRow(ln, i+1)
		if msg != "" {
			bad = append(bad, traceFact{i + 1, msg})
			continue
		}
		rows = append(rows, row)
	}
	return rows, bad
}

// checkSrcRow returns the facts for one source row: a known kind, an
// identifier in that kind's shape, a decision file that exists, at
// least one requirement of this spec, and enough own words.
func checkSrcRow(s srcRow, reqs map[string]string,
	paths map[string]bool) []traceFact {
	var out []traceFact
	add := func(f string, a ...any) {
		out = append(out, traceFact{s.line, s.id + ": " +
			fmt.Sprintf(f, a...)})
	}
	re, ok := srcKindRE[s.kind]
	switch {
	case !ok:
		add("kind %q is not patent, paper, doc, or decision", s.kind)
	case !re.MatchString(s.ident):
		add("identifier %q is not a valid %s identifier",
			s.ident, s.kind)
	case s.kind == "decision" && !paths[s.ident]:
		add("decision record %s is not tracked", s.ident)
	}
	if len(s.reqs) == 0 {
		add("names no requirement it backs")
	}
	for _, id := range s.reqs {
		if _, ok := reqs[id]; !ok {
			add("backs %s, which has no trace row in this spec", id)
		}
	}
	if n := len(strings.Fields(s.used)); n < minSourceWords {
		add("says what was used in %d words, need at least %d",
			n, minSourceWords)
	}
	return out
}

// SpecSources checks that every requirement is backed by a real,
// checkable source and that every source row is well formed (spec 00
// REQ-00-166). Paths holds the tracked paths, so a decision source must
// name a record that exists.
func SpecSources(content []byte, paths map[string]bool) []traceFact {
	rows, out := srcRows(content)
	reqs := reqRowMap(content)
	backed := map[string]bool{}
	seen := map[string]int{}
	for _, s := range rows {
		if first, dup := seen[s.id]; dup {
			out = append(out, traceFact{s.line, fmt.Sprintf(
				"%s has a second row (first at line %d)", s.id,
				first)})
			continue
		}
		seen[s.id] = s.line
		facts := checkSrcRow(s, reqs, paths)
		out = append(out, facts...)
		if len(facts) == 0 {
			for _, id := range s.reqs {
				backed[id] = true
			}
		}
	}
	for _, r := range reqRows(content) {
		if !backed[r.id] && reqs[r.id] == r.text {
			out = append(out, traceFact{r.line, r.id +
				" has no valid source row (SRC): cite the patent, " +
				"paper, technical document, or owner decision"})
		}
	}
	return out
}
