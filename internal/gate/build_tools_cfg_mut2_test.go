// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// ADR-0006: with build items at column 0, a nested list item deeper
// in the build is not a new build, so the build keeps its builder.
func TestMut2CfgGoReleaserNestedItem(t *testing.T) {
	t.Parallel()
	body := mutCfgRel + "builds:\n- id: a\n  builder: prebuilt\n" +
		"  hooks:\n    - x\n"
	if r := runGRMutCfg(body); len(r.Findings) != 0 {
		t.Fatalf("nested item read as a new build: %+v", r.Findings)
	}
}

// ADR-0006: after a bare "-" item, a key at the item's own column is
// not a key of that build, so its builder does not count.
func TestMut2CfgGoReleaserKeyAtItemColumn(t *testing.T) {
	t.Parallel()
	body := mutCfgRel + "builds:\n  -\n  builder: prebuilt\n"
	r := runGRMutCfg(body)
	mutCfgOneLine(t, r, 3)
	if r.Findings[0].Rule != grBldMsg {
		t.Fatalf("want %q, got %+v", grBldMsg, r.Findings)
	}
}

// REQ-00-093: a banned key that only the leaf walker sees (the
// scanner reads the backslash as an escape and skips the rest) is
// still refused through the walker's leaf check.
func TestMut2CfgTOMLStmtLeafBanned(t *testing.T) {
	t.Parallel()
	r := &Report{}
	st := tomlStatement{line: 4, text: `a = { b = "x\", Skip = 1 }`}
	if checkTOMLStmt("lefthook.toml", st, r) {
		t.Fatalf("banned leaf key accepted")
	}
	if len(r.Findings) != 1 || r.Findings[0].Line != 4 ||
		r.Findings[0].Rule != "banned/invalid lefthook TOML (REQ-00-093)" {
		t.Fatalf("want one walker finding on line 4, got %+v", r.Findings)
	}
	r = &Report{}
	st.text = `a = { b = "x\", keep = 1 }`
	if !checkTOMLStmt("lefthook.toml", st, r) || len(r.Findings) != 0 {
		t.Fatalf("allowed leaf key refused: %+v", r.Findings)
	}
}
