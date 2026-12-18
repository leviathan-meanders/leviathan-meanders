// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// flat joins a document onto one line so a wrapped phrase still matches.
func flat(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// lessonPart returns one lesson section, up to the next section.
func lessonPart(t *testing.T, body, head, next string) string {
	t.Helper()
	i := strings.Index(body, head)
	if i < 0 {
		t.Fatalf("missing %s", head)
	}
	part := body[i:]
	if j := strings.Index(part, next); j >= 0 {
		part = part[:j]
	}
	return part
}

// The live count copies name 52 skills, 46 reviewers, and 32 follow-on
// reviewers, and no live copy keeps the old 49/43/48/42 counts.
type liveCountCase struct {
	name string
	want []string
	bad  []string
}

func liveSkillCountCases() []liveCountCase {
	return []liveCountCase{
		{"docs/adr/0018-move-fast-release-hard.md",
			[]string{"all 52 skills", "46 reviewers", "other 32"},
			[]string{"all 49 skills", "43 reviewers", "all 44 skills",
				"38 reviewers"}},
		{"ROADMAP.md",
			[]string{"46 reviewers in all", "all 52 skills"},
			[]string{"43 reviewers in all", "all 49 skills",
				"38 reviewers in all", "all 44 skills"}},
		{"README.md",
			[]string{"all 52 skills", "46 reviewer skills"},
			[]string{"all 49 skills", "43 reviewer skills",
				"all 44 skills", "38 reviewer skills"}},
		{"AGENTS.md",
			[]string{"52-skill gate", "46 reviewer skills",
				"46 distinct reviewer sessions, or 47"},
			[]string{"49-skill gate", "43 reviewer skills",
				"44-skill gate", "38 reviewer skills",
				"43 distinct reviewer sessions"}},
		{"CLAUDE.md",
			[]string{"52-skill gate", "46 reviewer skills",
				"46 distinct reviewer sessions, or 47"},
			[]string{"49-skill gate", "43 reviewer skills",
				"44-skill gate", "38 reviewer skills",
				"43 distinct reviewer sessions"}},
		{"GEMINI.md",
			[]string{"52-skill gate", "46 reviewer skills",
				"46 distinct reviewer sessions, or 47"},
			[]string{"49-skill gate", "43 reviewer skills",
				"44-skill gate", "38 reviewer skills",
				"43 distinct reviewer sessions"}},
	}
}

// liveSkillCountCases2 holds the spec, manual, and plan copies.
func liveSkillCountCases2() []liveCountCase {
	return []liveCountCase{
		{"specs/00-gates.md",
			[]string{"all 52 skills", "46 reviewer skills", "other 32",
				"needs 46 distinct sessions, or 47",
				"carries 52 records, or 53"},
			[]string{"all 49 skills", "43 reviewer skills",
				"all 44 skills", "38 reviewer skills",
				"needs 43 distinct sessions", "(up to all 43)"}},
		{"docs/agent-watchdog.md",
			[]string{"all 52 skills", "other 32"},
			[]string{"all 49 skills", "all 44 skills"}},
		{"docs/user-manual.md",
			[]string{"all 52 skills", "46 reviewer"},
			[]string{"all 49 skills", "43 reviewer", "all 44 skills",
				"38 reviewer"}},
		{"docs/review-protocol.md",
			[]string{"other 32", "all 52 skill"},
			[]string{"all 49 skill", "all 44 skill"}},
		{"docs/spec-rewrite-plan.md",
			[]string{"all 52 skills"},
			[]string{"all 49 skills", "all 44 skills"}},
		{"docs/skills-merge.md",
			[]string{"Final skills in `.opencode/skills/` | 52",
				"wordpress-connector-review"},
			[]string{"Final skills in `.opencode/skills/` | 49",
				"Final skills in `.opencode/skills/` | 44"}},
		{"docs/waivers/2026-12-12-final-canary-round.md",
			[]string{"37 reviewers and 31 follow-on reviewers"},
			[]string{"36 reviewers"}},
	}
}

func TestLiveSkillCounts(t *testing.T) {
	cases := append(liveSkillCountCases(), liveSkillCountCases2()...)
	for _, c := range cases {
		body := flat(string(readRepoFile(t, c.name)))
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: missing %q", c.name, w)
			}
		}
		for _, b := range c.bad {
			if strings.Contains(body, b) {
				t.Errorf("%s: stale %q", c.name, b)
			}
		}
	}
}

// The two lesson copies name the current count and the repeat.
func TestLiveLessonCounts(t *testing.T) {
	lessons := string(readRepoFile(t, "docs/lessons.md"))
	l26 := flat(lessonPart(t, lessons, "## L-026:", "## L-027:"))
	if !strings.Contains(l26, "43-skill") ||
		strings.Contains(l26, "42-skill") {
		t.Errorf("L-026 must name the 43-skill receipt")
	}
	l28 := flat(lessonPart(t, lessons, "## L-028:", "## L-029:"))
	for _, w := range []string{
		"43 skills, 37 reviewers, 31 follow-on reviewers",
		"Counts to update everywhere",
		"Canary round 13",
	} {
		if !strings.Contains(l28, w) {
			t.Errorf("L-028: missing %q", w)
		}
	}
	if strings.Contains(l28, "Counts updated everywhere") {
		t.Errorf("L-028: stale 'Counts updated everywhere' claim")
	}
}

// The pin script names the current receipt.
func TestLivePinCount(t *testing.T) {
	body := flat(string(readRepoFile(t, "scripts/pin-gate.sh")))
	if !strings.Contains(body, "52-skill") ||
		strings.Contains(body, "49-skill") ||
		strings.Contains(body, "48-skill") ||
		strings.Contains(body, "44-skill") {
		t.Error("pin-gate.sh must name the 52-skill receipt")
	}
}

// The spec keeps the test-path and documentation rules the code uses.
func TestSpecTestPathDefinition(t *testing.T) {
	spec := flat(string(readRepoFile(t, "specs/00-gates.md")))
	for _, w := range []string{
		"a test path ends in `_test.go`",
		"never under `docs/`",
		"a documentation path ends in `.md`",
		"`.adoc`",
	} {
		if !strings.Contains(spec, w) {
			t.Errorf("spec 00: missing %q", w)
		}
	}
}
