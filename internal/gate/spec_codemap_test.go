// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// mapSpec returns goodSpec with the given code-map rows in its design.
func mapSpec(rows ...string) string {
	return strings.Replace(goodSpec, "\n## 4. Test cases",
		"\n"+strings.Join(rows, "\n")+"\n\n## 4. Test cases", 1)
}

// codeMapReport runs CheckCodeMap on one spec and the given paths.
func codeMapReport(spec string, paths ...string) *Report {
	idx := &Index{Paths: map[string]bool{"specs/00-gates.md": true},
		Entries: []Entry{{Path: "specs/00-gates.md",
			Content: []byte(spec)}}}
	for _, p := range paths {
		idx.Paths[p] = true
	}
	r := &Report{}
	CheckCodeMap(idx, r)
	return r
}

const goodCodeRow = "| CODE-00-001 | `internal/gate/foo.go` | " +
	"REQ-00-001 | Parses the trace tables of one spec |"

// TC-269, REQ-00-165, E-179: an unmapped code file blocks, however
// old, and one good row lets it pass.
func TestCodeMapBlocksUnmapped(t *testing.T) {
	t.Parallel()
	r := codeMapReport(goodSpec, "internal/gate/foo.go", "README.md")
	if r.OK() || len(r.Findings) != 1 ||
		r.Findings[0].Path != "internal/gate/foo.go" ||
		!strings.Contains(r.Findings[0].Rule, "no in-depth spec") {
		t.Fatalf("unmapped code must block by name: %+v", r.Findings)
	}
	if r := codeMapReport(mapSpec(goodCodeRow),
		"internal/gate/foo.go", "README.md"); !r.OK() {
		t.Fatalf("a mapped file must pass: %+v", r.Findings)
	}
	for _, p := range []string{"scripts/x.sh", "engine_rust/a/BUCK",
		".github/workflows/ci.yml", "engine_cuda/k.cu", "ui/a.ts"} {
		if !IsCodePath(p) {
			t.Errorf("%s must count as code", p)
		}
	}
	for _, p := range []string{"docs/a.md", "contracts/a.json",
		".github/dependabot.yml", "Cargo.toml"} {
		if IsCodePath(p) {
			t.Errorf("%s must not count as code", p)
		}
	}
}

// TC-270, REQ-00-165, E-180: each faulty code-map row is refused.
func TestCodeMapRowFaults(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, row, want string }{
		{"untracked", "| CODE-00-002 | `internal/gate/gone.go` | " +
			"REQ-00-001 | Parses the trace tables of one spec |",
			"not a tracked code file"},
		{"non-code", "| CODE-00-002 | `README.md` | " +
			"REQ-00-001 | Parses the trace tables of one spec |",
			"not a tracked code file"},
		{"no req", "| CODE-00-002 | `internal/gate/bar.go` | none | " +
			"Parses the trace tables of one spec |", "names no requirement"},
		{"untraced", "| CODE-00-002 | `internal/gate/bar.go` | " +
			"REQ-00-" + "999 | Parses the trace tables of one spec |",
			"no trace row"},
		{"few words", "| CODE-00-002 | `internal/gate/bar.go` | " +
			"REQ-00-001 | Parses the trace tables |", "in 4 words"},
		{"five words", "| CODE-00-002 | `internal/gate/bar.go` | " +
			"REQ-00-001 | Parses the trace tables now |", "in 5 words"},
		{"bad cells", "| CODE-00-002 | `internal/gate/bar.go` |",
			"must have 4 cells"},
		{"dup id", "| CODE-00-001 | `internal/gate/bar.go` | " +
			"REQ-00-001 | Parses the trace tables of one spec |",
			"used twice"},
		{"dup file", "| CODE-00-002 | `internal/gate/foo.go` | " +
			"REQ-00-001 | Parses the trace tables of one spec |",
			"mapped twice"},
	}
	for _, c := range cases {
		r := codeMapReport(mapSpec(goodCodeRow, c.row),
			"internal/gate/foo.go", "README.md")
		found := false
		for _, f := range r.Findings {
			found = found || strings.Contains(f.Rule, c.want)
		}
		if !found {
			t.Errorf("%s: want %q, got %+v", c.name, c.want, r.Findings)
		}
	}
	sixWords := "| CODE-00-001 | `internal/gate/foo.go` | REQ-00-001 | " +
		"Parses the trace tables of spec |"
	if r := codeMapReport(mapSpec(sixWords),
		"internal/gate/foo.go"); !r.OK() {
		t.Errorf("six words must pass: %+v", r.Findings)
	}
}

// TC-278: adding code-map rows in section 3 does not deepen the
// requirements they name or pad a thin section 3, so mapping old code
// needs no new code and cannot mask missing design prose.
func TestCodeMapRowsDoNotDeepen(t *testing.T) {
	t.Parallel()
	oldSpec := specWithDesignExtra(
		"The gate builds REQ-00-001 from one very simple design step.")
	newSpec := specWithDesignExtra(
		"The gate builds REQ-00-001 from one very simple design step.\n" +
			"| CODE-00-001 | `internal/gate/a.go` | REQ-00-001 | A " +
			"stand-in file that the gate tests map |")
	if got := deepenChanges([]byte(oldSpec), []byte(newSpec)); len(got) != 0 {
		t.Fatalf("a code-map row must not deepen a requirement: %+v", got)
	}
	padded := "Short design.\n" +
		"| CODE-00-001 | `internal/gate/a.go` | REQ-00-001 | " +
		"First stand-in file that adds many words to section three |\n" +
		"| CODE-00-002 | `internal/gate/b.go` | REQ-00-001 | " +
		"Second stand-in file that adds many words to section three |\n" +
		"| CODE-00-003 | `internal/gate/c.go` | REQ-00-001 | " +
		"Third stand-in file that adds many words to section three |\n" +
		"| CODE-00-004 | `internal/gate/d.go` | REQ-00-001 | " +
		"Fourth stand-in file that adds many words to section three |"
	thin := replaceSection(t, goodSpec, "## 3. Design", padded)
	if got := SpecDepth([]byte(thin)); !hasFact(got,
		"section 3 Design is thin") {
		t.Fatalf("code-map rows must not pad thin section 3: %+v", got)
	}
}

// TC-269, REQ-00-165: IsCodePath uses the one owner list in names.go,
// so every sourceExt ending and sourceBase name is code, in any letter
// case. Example: k.cxx and a "Buck" file need a code-map row.
func TestCodePathUsesSourceList(t *testing.T) {
	t.Parallel()
	for ext := range sourceExt {
		for _, p := range []string{"x/f." + ext,
			"x/f." + strings.ToUpper(ext)} {
			if IsCodePath(p) == markupExt[ext] {
				t.Errorf("%s: code %v, want %v", p,
					IsCodePath(p), !markupExt[ext])
			}
		}
	}
	for base := range sourceBase {
		if !IsCodePath("x/" + base) {
			t.Errorf("%s must count as code", base)
		}
	}
	for _, p := range []string{"engine_cuda/k.cxx", "engine_rust/Buck",
		"BUCK", "proofs/A.lean", "tools/a.star", ".github/workflows/a.yaml",
		".GitHub/Workflows/CI.YML", ".GITHUB/WORKFLOWS/A.YAML"} {
		if !IsCodePath(p) {
			t.Errorf("%s must count as code", p)
		}
	}
	for _, p := range []string{"docs/buck.md", "a/.buckconfig",
		"ui/a.html", "ui/a.CSS", "ui/a.scss",
		"x/.github/workflows/a.yml"} {
		if IsCodePath(p) {
			t.Errorf("%s must not count as code", p)
		}
	}
}
