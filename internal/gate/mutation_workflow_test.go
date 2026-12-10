// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// mwSHA is a full commit SHA that holds every boundary digit and letter:
// '0', '9', 'a', and 'f'.
const mwSHA = "0123456789abcdef0123456789abcdef01234567"

// mwBase is a small workflow that passes the workflow rules.
const mwBase = "on: push\npermissions:\n  contents: read\n" +
	"jobs:\n  x:\n    runs-on: ubuntu-24.04\n"

// TC-82: an action pinned by a full SHA passes, even with '@' first,
// and every hex boundary character counts as hex.
func TestMutationWorkflowPinnedSHA(t *testing.T) {
	if !isHexSHA(mwSHA) {
		t.Fatal("0-9 and a-f must all be hex")
	}
	if !pinnedUse("uses: @" + mwSHA) {
		t.Fatal("an '@' at index 0 must still be read as the pin")
	}
	if pinnedUse("uses: a@v4") {
		t.Fatal("a tag pin must fail")
	}
}

// TC-82: a single unmatched double quote is odd; an escaped one is not.
func TestMutationWorkflowOddQuotes(t *testing.T) {
	if !oddDoubleQuotes(`"`) {
		t.Fatal("one double quote must be odd")
	}
	if !oddDoubleQuotes(`a: "b" "`) {
		t.Fatal("three double quotes must be odd")
	}
	if oddDoubleQuotes(`a: "b"`) {
		t.Fatal("two double quotes must be even")
	}
	if oddDoubleQuotes(`a: \"`) {
		t.Fatal("an escaped double quote must not count")
	}
}

// TC-82: a comment starts only after a space, a tab, or at column 0.
func TestMutationWorkflowStripComment(t *testing.T) {
	cases := map[string]string{
		"a #b":  "a ",
		"a\t#b": "a\t",
		"a#b":   "a#b",
		"#b":    "",
	}
	for in, want := range cases {
		if got := stripYAMLComment(in); got != want {
			t.Fatalf("stripYAMLComment(%q) = %q, want %q", in, got, want)
		}
	}
}

// TC-82: a quoted key is refused, including an empty quoted key.
func TestMutationWorkflowQuotedKey(t *testing.T) {
	for _, in := range []string{`"a": b`, `"": b`, `- 'x': y`} {
		if !quotedKey(in) {
			t.Fatalf("quotedKey(%q) must be true", in)
		}
	}
	for _, in := range []string{"", "a: b", `"a b`} {
		if quotedKey(in) {
			t.Fatalf("quotedKey(%q) must be false", in)
		}
	}
}

// TC-82: block scalar headers, including a colon at index 0 and the
// indentation digits 1 and 9.
func TestMutationWorkflowBlockHeader(t *testing.T) {
	for _, in := range []string{":|", "a: |1", "a: |9", "a: >-"} {
		if !blockHeader(in) {
			t.Fatalf("blockHeader(%q) must be true", in)
		}
	}
	for _, in := range []string{"a: |0", "a: b", "a", "a: |x"} {
		if blockHeader(in) {
			t.Fatalf("blockHeader(%q) must be false", in)
		}
	}
}

// TC-82: a block scalar under permissions is refused only when it is
// deeper than the permissions key, even when that key is at indent 0.
func TestMutationWorkflowPermsBlockScalar(t *testing.T) {
	p := workflowPerms{indent: 0}
	if !p.blockScalar(2, "x: |") {
		t.Fatal("a deeper block under indent 0 must be refused")
	}
	p = workflowPerms{indent: 2}
	if p.blockScalar(2, "x: |") {
		t.Fatal("a block at the same indent is not under permissions")
	}
	if !p.blockScalar(4, "x: |") {
		t.Fatal("a deeper block must be refused")
	}
	p = workflowPerms{indent: -1}
	if p.blockScalar(4, "x: |") {
		t.Fatal("no permissions key means no refusal")
	}
}

// TC-82: every write scope on one line is collected, not only the first.
func TestMutationWorkflowAppendWrites(t *testing.T) {
	got := appendWrites(nil, "contents: write, issues: write")
	if len(got) != 2 || got[0] != "contents" || got[1] != "issues" {
		t.Fatalf("appendWrites = %v, want [contents issues]", got)
	}
}

// TC-82: an indented first line is not inside a permissions block or a
// block scalar, so it is checked like any other line.
func TestMutationWorkflowFirstLineIndented(t *testing.T) {
	if !workflowOK("  a: |\n" + mwBase) {
		t.Fatal("an indented block header first must pass")
	}
	if workflowOK("  a: [x]\n" + mwBase) {
		t.Fatal("an indented flow-style first line must be refused")
	}
}

// TC-82: a top-level block scalar swallows only deeper lines.
func TestMutationWorkflowTopBlock(t *testing.T) {
	if !workflowOK("name: |\n  [x]\n" + mwBase) {
		t.Fatal("a deeper line inside a top-level block must pass")
	}
	if workflowOK("name: |\nb: [x]\n" + mwBase) {
		t.Fatal("a same-indent flow line after a block must be refused")
	}
}

// TC-82: a secret inside a top-level block scalar is refused, both in
// the middle of the file and at the very end with no final newline.
func TestMutationWorkflowTopBlockSecret(t *testing.T) {
	mid := "name: |\n  ${{ secrets.k }}\n" + mwBase
	if workflowOK(mid) {
		t.Fatal("a secret in a middle top-level block must be refused")
	}
	end := mwBase + "name: |\n  ${{ secrets.k }}"
	if workflowOK(end) {
		t.Fatal("a secret in a final top-level block must be refused")
	}
	if !workflowOK(mwBase + "name: |\n  plain") {
		t.Fatal("a final block without a secret must pass")
	}
}
