// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// flat joins a document onto one line so a wrapped phrase still matches.
func flat(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// readLive reads a live repository file from the package test directory.
func readLive(t *testing.T, root, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return string(b)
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

// The live count copies name 44 skills, 38 reviewers, and 32 follow-on
// reviewers, and no live copy keeps a 42/36/30 or 43/37/31 count.
type liveCountCase struct {
	name string
	want []string
	bad  []string
}

func liveSkillCountCases() []liveCountCase {
	return []liveCountCase{
		{"docs/adr/0018-move-fast-release-hard.md",
			[]string{"all 44 skills", "38 reviewers", "other 32"},
			[]string{"all 43 skills", "37 reviewers", "other 31"}},
		{"ROADMAP.md",
			[]string{"38 reviewers in all", "all 44 skills"},
			[]string{"37 reviewers in all", "all 43 skills"}},
		{"README.md",
			[]string{"all 44 skills", "38 reviewer skills"},
			[]string{"all 43 skills", "37 required reviewers"}},
		{"AGENTS.md",
			[]string{"44-skill gate", "38 reviewer skills"},
			[]string{"43-skill gate", "37 reviewer skills"}},
		{"CLAUDE.md",
			[]string{"44-skill gate", "38 reviewer skills"},
			[]string{"43-skill gate", "37 reviewer skills"}},
		{"GEMINI.md",
			[]string{"44-skill gate", "38 reviewer skills"},
			[]string{"43-skill gate", "37 reviewer skills"}},
		{"specs/00-gates.md",
			[]string{"all 44 skills", "38 reviewer skills", "other 32"},
			[]string{"all 43 skills", "All 37 reviewers", "other 31"}},
		{"docs/agent-watchdog.md",
			[]string{"all 44 skills", "other 32"},
			[]string{"all 43 skills", "other 31"}},
		{"docs/user-manual.md",
			[]string{"all 44 skills", "38 reviewer"},
			[]string{"all 43 skills", "37 independent"}},
		{"docs/review-protocol.md",
			[]string{"other 32", "all 44 skill"},
			[]string{"other 31", "all 43 skill"}},
		{"docs/spec-rewrite-plan.md",
			[]string{"all 44 skills"},
			[]string{"all 43 skills"}},
		{"docs/skills-merge.md",
			[]string{"Final skills in `.opencode/skills/` | 44",
				"wordpress-connector-review"},
			[]string{"Final skills in `.opencode/skills/` | 43"}},
		{"docs/waivers/2026-12-12-final-canary-round.md",
			[]string{"37 reviewers and 31 follow-on reviewers"},
			[]string{"36 reviewers"}},
	}
}

func TestLiveSkillCounts(t *testing.T) {
	root := filepath.Join("..", "..")
	for _, c := range liveSkillCountCases() {
		body := flat(readLive(t, root, c.name))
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
	root := filepath.Join("..", "..")
	lessons := readLive(t, root, "docs/lessons.md")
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
	root := filepath.Join("..", "..")
	body := flat(readLive(t, root, "scripts/pin-gate.sh"))
	if !strings.Contains(body, "44-skill") ||
		strings.Contains(body, "43-skill") {
		t.Error("pin-gate.sh must name the 44-skill receipt")
	}
}

// The spec keeps the test-path and documentation rules the code uses.
func TestSpecTestPathDefinition(t *testing.T) {
	root := filepath.Join("..", "..")
	spec := flat(readLive(t, root, "specs/00-gates.md"))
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
