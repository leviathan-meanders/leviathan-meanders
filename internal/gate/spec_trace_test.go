// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const traceGood = "| ID | Test | Expected | Tier |\n" +
	"| TC-01 | a | b | 1 |\n| TC-02 | a | b | 1 |\n| TC-03 | a | b | 1 |\n" +
	"| TC-04 | c (REQ-00-002) | d | 1 |\n" +
	"| E-01 | x | y |\n" +
	"| REQ-00-001 | r | TC-01 to TC-03 | E-01 |\n" +
	"| REQ-00-002 | r | TC-04 | E-01 |\n"

// TC-257, REQ-00-157: a clean trace passes; a second row, a
// requirement with no test, a cited ID with no row, a requirement row
// with too few columns, and a test no requirement names are refused
// at their line.
func TestSpecTrace(t *testing.T) {
	t.Parallel()
	if bad := SpecTrace([]byte(traceGood)); len(bad) != 0 {
		t.Fatalf("clean trace: %+v", bad)
	}
	for want, text := range map[string]string{
		"has a second row": traceGood + "| TC-01 | again | b | 1 |\n",
		"names no test case": traceGood +
			"| REQ-00-003 | r | none | E-01 |\n",
		"has no rule text": traceGood +
			"| REQ-00-003 |  | TC-01 | E-01 |\n",
		"names no edge case": traceGood +
			"| REQ-00-003 | r | TC-01 | none |\n",
		"TC-09, which has no row": traceGood +
			"| REQ-00-003 | r | TC-09 | E-01 |\n",
		"E-07, which has no row": traceGood +
			"| REQ-00-003 | r | TC-01 | E-07 |\n",
		"lacks its test": traceGood + "| REQ-00-003 | r |\n",
		"named by no requirement": strings.Replace(traceGood,
			"TC-01 to TC-03", "TC-01, TC-02", 1),
	} {
		bad := SpecTrace([]byte(text))
		if len(bad) != 1 || !strings.Contains(bad[0].text, want) ||
			bad[0].line == 0 {
			t.Errorf("%s: got %+v", want, bad)
		}
	}
	cell := "TC-08 to TC-10, E" + "-3 and E" + "-05-07"
	if got := traceIDs(cell); strings.Join(got, ",") !=
		"TC-08,TC-09,TC-10,E-05,E-06,E-07" {
		t.Errorf("ranges: %v", got)
	}
	if got := traceIDs("TC-10 to TC-08"); strings.Join(got, ",") !=
		"TC-10" {
		t.Errorf("a reversed range names its first ID only: %v", got)
	}
}

// prefixedTrace is a clean trace in the spec-prefixed ID form.
const prefixedTrace = "| ID | Test | Expected | Tier |\n" +
	"| TC-01-001 | a | b | 1 |\n" +
	"| TC-01-002 | a | b | 1 |\n" +
	"| TC-01-003 | c (REQ-01-001) | d | 1 |\n" +
	"| E-01-001 | x | y |\n" +
	"| E-01-079 | x | y |\n" +
	"| REQ-01-001 | r | TC-01-001 to TC-01-002 | E-01-001 |\n" +
	"| REQ-01-002 | r | TC-01-003 | E-01-079 |\n"

// mixedTrace holds the global form and the spec-prefixed form in one
// trace.
const mixedTrace = "| ID | Test | Expected | Tier |\n" +
	"| TC-01 | a | b | 1 |\n" +
	"| TC-01-001 | a | b | 1 |\n" +
	"| E-01 | x | y |\n" +
	"| E-01-079 | x | y |\n" +
	"| REQ-00-001 | r | TC-01 | E-01 |\n" +
	"| REQ-01-079 | r | TC-01-001 | E-01-079 |\n" +
	"| REQ-01-080 | r | TC-01, TC-01-001 | E-01, E-01-079 |\n"

// TC-257, REQ-00-157: spec-prefixed TC and E rows and citations pass,
// missing rows fail, an uncited prefixed TC row fails, and a malformed
// prefix names no ID.
func TestSpecTracePrefixed(t *testing.T) {
	t.Parallel()
	if bad := SpecTrace([]byte(prefixedTrace)); len(bad) != 0 {
		t.Fatalf("clean prefixed trace: %+v", bad)
	}
	cases := []struct {
		name string
		want string
		text string
	}{
		{"missing prefixed TC", "TC-01-009, which has no row",
			prefixedTrace +
				"| REQ-01-003 | r | TC-01-009 | E-01-001 |\n"},
		{"missing prefixed E", "E-01-080, which has no row",
			prefixedTrace +
				"| REQ-01-003 | r | TC-01-001 | E-01-080 |\n"},
		{"uncited prefixed TC",
			"TC-01-004 is named by no requirement and names none",
			prefixedTrace + "| TC-01-004 | a | b | 1 |\n"},
		{"one-digit prefix", "names no test case",
			prefixedTrace +
				"| REQ-01-003 | r | TC-1-142 | E-01-001 |\n"},
		{"overlong prefixed number", "names no test case",
			prefixedTrace +
				"| REQ-01-003 | r | TC-01-1234 | E-01-001 |\n"},
		{"one-digit edge prefix", "names no edge case",
			prefixedTrace +
				"| REQ-01-003 | r | TC-01-001 | E-1-079 |\n"},
		{"overlong edge number", "names no edge case",
			prefixedTrace +
				"| REQ-01-003 | r | TC-01-001 | E-01-0790 |\n"},
	}
	for _, c := range cases {
		bad := SpecTrace([]byte(c.text))
		if len(bad) != 1 || !strings.Contains(bad[0].text, c.want) ||
			bad[0].line == 0 {
			t.Errorf("%s: want %q, got %+v", c.name, c.want, bad)
		}
	}
}

// TC-257, REQ-00-157: a prefixed range names every prefixed row, and a
// missing member of the range is refused.
func TestSpecTracePrefixedRange(t *testing.T) {
	t.Parallel()
	base := "| ID | Test | Expected | Tier |\n" +
		"| TC-01-001 | a | b | 1 |\n" +
		"| TC-01-002 | a | b | 1 |\n" +
		"| E-01-001 | x | y |\n" +
		"| REQ-01-001 | r | TC-01-001 to TC-01-002 | E-01-001 |\n"
	if bad := SpecTrace([]byte(base)); len(bad) != 0 {
		t.Fatalf("prefixed range trace: %+v", bad)
	}
	short := strings.Replace(base, "| TC-01-002 | a | b | 1 |\n", "", 1)
	bad := SpecTrace([]byte(short))
	if len(bad) != 1 || !strings.Contains(bad[0].text,
		"TC-01-002, which has no row") {
		t.Fatalf("missing range member: %+v", bad)
	}
}

// TC-257, REQ-00-157: global and prefixed IDs in one trace both work.
func TestSpecTraceBothForms(t *testing.T) {
	t.Parallel()
	if bad := SpecTrace([]byte(mixedTrace)); len(bad) != 0 {
		t.Fatalf("mixed trace: %+v", bad)
	}
}

// idRange names every ID with prefix from from through to, padded to
// width digits.
func idRange(prefix string, width, from, to int) []string {
	out := make([]string, 0, to-from+1)
	for n := from; n <= to; n++ {
		out = append(out, fmt.Sprintf("%s%0*d", prefix, width, n))
	}
	return out
}

// TestSpecTraceIDsPrefixed: prefixed IDs name one ID each, ranges keep
// the first ID's prefix, and malformed prefixes name no ID.
func TestSpecTraceIDsPrefixed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		cell string
		want []string
	}{
		{"TC-01-142", []string{"TC-01-142"}},
		{"E-01-079", []string{"E-01-079"}},
		{"TC-08 to TC-10", []string{"TC-08", "TC-09", "TC-10"}},
		{"TC-08\u2013TC-10", []string{"TC-08", "TC-09", "TC-10"}},
		{"TC-08-TC-10", []string{"TC-08", "TC-09", "TC-10"}},
		{"E-05-07", []string{"E-05", "E-06", "E-07"}},
		{"TC-233 to TC-242", idRange("TC-", 3, 233, 242)},
		{"TC-01-115 to TC-01-147", idRange("TC-01-", 3, 115, 147)},
		{"TC-01-001 to TC-01-146", idRange("TC-01-", 3, 1, 146)},
		{"TC-01-001 to TC-01-201", idRange("TC-01-", 3, 1, 201)},
		{"TC-01-001 to TC-01-202", []string{"TC-01-001"}},
		{"TC-01-115-147", idRange("TC-01-", 3, 115, 147)},
		{"E-01-079 to E-01-086", idRange("E-01-", 3, 79, 86)},
		{"TC-10 to TC-08", []string{"TC-10"}},
		{"TC-01-147 to TC-01-115", []string{"TC-01-147"}},
		{"TC-01-115 to TC-02-147", []string{"TC-01-115"}},
		{"TC-01 to E-03", []string{"TC-01"}},
		{"E-01-001 to TC-01-003", []string{"E-01-001"}},
		{"E-" + "3", nil},
		{"TC-1-142", nil},
		{"TC-01-1234", nil},
		{"E-01-0790", nil},
		{"TC-08-1234", nil},
		{"TC-08 to TC-01-99", nil},
		{"TC-08 to TC-10, E-" + "3 and E-05-07", []string{"TC-08",
			"TC-09", "TC-10", "E-05", "E-06", "E-07"}},
	}
	for _, c := range cases {
		if got := traceIDs(c.cell); !slices.Equal(got, c.want) {
			t.Errorf("traceIDs(%q) = %v, want %v", c.cell, got,
				c.want)
		}
	}
}

// TC-257, REQ-00-157: the row pattern takes both ID forms only as a
// whole "| ID |" cell and refuses malformed prefixes.
func TestSpecTraceRowStrict(t *testing.T) {
	t.Parallel()
	for _, line := range []string{
		"| TC-01 | x |", "| TC-01-142 | x |", "| E-01-079 | x |",
		"| TC-233 | x |", "| REQ-01-001 | x |",
	} {
		if traceRowRE.FindStringSubmatch(line) == nil {
			t.Errorf("traceRowRE must match %q", line)
		}
	}
	for _, line := range []string{
		"|  TC-01 | x |", "| TC-01  | x |", "|TC-01| x |",
		"| TC-1-142 | x |", "| TC-001-142 | x |",
		"| TC-01-1234 | x |", "| E-01-42 | x |",
	} {
		if traceRowRE.FindStringSubmatch(line) != nil {
			t.Errorf("traceRowRE must not match %q", line)
		}
	}
}

// TC-257, REQ-00-157: an edge ID in the test column and a test ID in
// the edge column are each refused with the missing-kind message.
func TestSpecTraceWrongColumnKind(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		want string
		text string
	}{
		{"edge in test column", "names no test case",
			traceGood + "| REQ-00-003 | r | E-01 | E-01 |\n"},
		{"test in edge column", "names no edge case",
			traceGood + "| REQ-00-003 | r | TC-01 | TC-01 |\n"},
	}
	for _, c := range cases {
		bad := SpecTrace([]byte(c.text))
		if len(bad) != 1 || !strings.Contains(bad[0].text, c.want) ||
			bad[0].line == 0 {
			t.Errorf("%s: want %q, got %+v", c.name, c.want, bad)
		}
	}
}

// TC-257, REQ-00-157: a test row that cites a requirement in its own
// row passes even when no requirement row names it; dropping that
// citation is refused at its line.
func TestSpecTraceSelfCitedTC(t *testing.T) {
	t.Parallel()
	self := traceGood + "| TC-05 | self-cited (REQ-00-001) | d | 1 |\n"
	if bad := SpecTrace([]byte(self)); len(bad) != 0 {
		t.Fatalf("self-cited TC: got %+v", bad)
	}
	uncited := strings.Replace(self, "self-cited (REQ-00-001)",
		"uncited", 1)
	bad := SpecTrace([]byte(uncited))
	want := "named by no requirement"
	if len(bad) != 1 || !strings.Contains(bad[0].text, want) ||
		bad[0].line <= 0 {
		t.Fatalf("uncited TC: want %q, got %+v", want, bad)
	}
}
