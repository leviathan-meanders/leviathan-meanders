// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var specPath = regexp.MustCompile(`(?i)^specs/[0-9]{2}-.+\.md$`)
var specHead = regexp.MustCompile(`^## ([1-9])\. (.+)$`)

var specTitles = map[int]string{
	1: "Status, owner, and related specs",
	2: "Context, goals, and non-goals",
	3: "Design",
	4: "Test cases",
	5: "Edge cases",
	6: "BDD scenarios",
	7: "Clean-room implementation notes",
	8: "Requirement IDs and trace",
	9: "Open questions",
}

// CheckSpecs validates every spec in the index it is given.
func CheckSpecs(idx *Index, r *Report) {
	CheckOneSpec(idx, r)
	for _, e := range idx.Entries {
		if e.Deleted || e.TypeChanged || e.Binary {
			continue
		}
		if !specCandidate(e.Path) {
			continue
		}
		if !specPath.MatchString(e.Path) {
			r.Fail(e.Path, 0,
				"spec file name must be specs/NN-name.md",
				"rename the file")
			continue
		}
		checkSpecFile(e, r)
		for _, b := range SpecTrace(e.Content) {
			r.Fail(e.Path, b.line, b.text, "fix the trace tables: "+
				"each ID once, each requirement tested (REQ-00-157)")
		}
		for _, b := range SpecDepth(e.Content) {
			r.Fail(e.Path, b.line, b.text, "deepen the spec: give "+
				"each requirement its design, tests, edge cases, "+
				"BDD, clean-room notes, and no truncation "+
				"(REQ-00-164)")
		}
		for _, b := range SpecSources(e.Content, idx.Paths) {
			r.Fail(e.Path, b.line, b.text, "back each requirement "+
				"with a real source row (REQ-00-166)")
		}
		for _, b := range SpecCutOff(e.Content) {
			r.Fail(e.Path, b.line, b.text, cutFix)
		}
	}
}

func checkSpecFile(e Entry, r *Report) {
	s := parseSpec(e.Content)
	if s.badOrder {
		r.Fail(e.Path, 0, "spec sections are out of order",
			"use sections 1 to 9 in order")
	}
	if s.dup {
		r.Fail(e.Path, 0, "a spec section appears twice",
			"keep one heading per section")
	}
	for i := range len(specTitles) {
		n := i + 1
		want := specTitles[n]
		got := s.titles[n]
		if got == "" {
			r.Fail(e.Path, 0,
				fmt.Sprintf("missing section %d", n),
				"add section "+strconv.Itoa(n)+": "+want)
			continue
		}
		if got != want {
			r.Fail(e.Path, 0,
				fmt.Sprintf("section %d must be titled %q",
					n, want),
				"rename the heading")
			continue
		}
		if n < 9 && len(s.bodies[n]) == 0 {
			r.Fail(e.Path, 0,
				fmt.Sprintf("section %d is empty", n),
				"fill the section")
		}
	}
	open := strings.Join(s.bodies[9], " ")
	open = strings.TrimSpace(strings.ToLower(open))
	if open != "none" && open != "none." {
		r.Fail(e.Path, 0,
			"open questions must say None", "answer them")
	}
}

// CheckOneSpec allows one new spec per commit.
func CheckOneSpec(idx *Index, r *Report) {
	added := 0
	for _, e := range idx.Entries {
		if e.Status == "A" && specPath.MatchString(e.Path) {
			added++
		}
	}
	if added > 1 {
		r.Fail("specs/", 0,
			"only one new spec is allowed per commit",
			"split the specs into separate commits")
	}
}

type specDoc struct {
	titles   map[int]string
	bodies   map[int][]string
	badOrder bool
	dup      bool
}

func parseSpec(content []byte) specDoc {
	s := specDoc{
		titles: map[int]string{},
		bodies: map[int][]string{},
	}
	current := 0
	last := 0
	var fence fenceState
	for _, line := range strings.Split(string(content), "\n") {
		trim := strings.TrimSpace(line)
		if fence.skip(trim) {
			continue
		}
		m := specHead.FindStringSubmatch(line)
		if m != nil {
			n, _ := strconv.Atoi(m[1])
			if n <= last {
				s.badOrder = true
			}
			if s.titles[n] != "" {
				s.dup = true
			}
			last = n
			current = n
			s.titles[n] = strings.TrimSpace(m[2])
			continue
		}
		if current > 0 && trim != "" {
			s.bodies[current] = append(s.bodies[current], line)
		}
	}
	return s
}
