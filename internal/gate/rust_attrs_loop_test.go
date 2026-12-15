// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TestRustAttrEndLoopEdges pins rustAttrEnd at the edges of its
// bounded range loop: a start offset, nesting, the last byte, and
// an attribute that never closes.
func TestRustAttrEndLoopEdges(t *testing.T) {
	cases := []struct {
		view string
		i    int
		want int
	}{
		{"#[cfg(x)]", 6, 8},
		{"#[cfg(a(b[c]{d}))]", 6, 17},
		{")", 0, 1},
		{"", 0, -1},
		{"(", 1, -1},
		{"#[cfg(a(b)", 6, -1},
		{"ab)cd)", 3, 6},
		{"ab", 3, -1},
	}
	for _, c := range cases {
		if got := rustAttrEnd(c.view, c.i); got != c.want {
			t.Errorf("rustAttrEnd(%q, %d) = %d, want %d",
				c.view, c.i, got, c.want)
		}
	}
}

// TestRawStringLenHashEdges pins the # run count in rawStringLen.
func TestRawStringLenHashEdges(t *testing.T) {
	cases := []struct {
		src  string
		i    int
		want int
	}{
		{`r""`, 0, 3},
		{`r`, 1, 0},
		{`r##"a"#"##`, 0, 10},
		{`xr#"a"#y`, 1, 6},
		{`r`, 0, 0},
		{`r###`, 0, 0},
		{`r#x"a"#`, 0, 0},
		{`r#"abc`, 0, -1},
		{`r##"a"#`, 0, -1},
	}
	for _, c := range cases {
		if got := rawStringLen(c.src, c.i); got != c.want {
			t.Errorf("rawStringLen(%q, %d) = %d, want %d",
				c.src, c.i, got, c.want)
		}
	}
}

// TestCappedScanLoopEdges pins blockCommentLen and quotedLen, whose
// loops run at most len(src) passes, at their end-of-input edges.
func TestCappedScanLoopEdges(t *testing.T) {
	if got := blockCommentLen("/**/", 0); got != 4 {
		t.Errorf("blockCommentLen(/**/) = %d, want 4", got)
	}
	if got := blockCommentLen("x/*/**/*/", 1); got != 8 {
		t.Errorf("blockCommentLen(nested) = %d, want 8", got)
	}
	if got := blockCommentLen("/*/**/", 0); got != -1 {
		t.Errorf("blockCommentLen(open) = %d, want -1", got)
	}
	if got := quotedLen(`""`, 0); got != 2 {
		t.Errorf("quotedLen(\"\") = %d, want 2", got)
	}
	if got := quotedLen(`x"a\"b"`, 1); got != 6 {
		t.Errorf("quotedLen(escaped) = %d, want 6", got)
	}
	if got := quotedLen(`"a\"`, 0); got != -1 {
		t.Errorf("quotedLen(open) = %d, want -1", got)
	}
}
