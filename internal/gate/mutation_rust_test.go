// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TC-115: a literal at offset 0 is read from its first byte, so the
// .rs check sees exactly the text between the quotes.
func TestMutationRustLiteralAtStart(t *testing.T) {
	if got := rustLiteralEnd(`"a.rs"`, `"a.rs"`, 0); got != 6 {
		t.Fatalf("rustLiteralEnd at 0 = %d, want 6", got)
	}
}

// TC-115: a cfg_attr match whose group starts at offset 0 is still a
// cfg_attr, so its allow is refused.
func TestMutationRustAttrGroupAtZero(t *testing.T) {
	src := "(allow(x))"
	got := rustAttrBodyFinding(src, src, []int{0, 1, 0, 0}, len(src))
	want := `suppression "(allow(x))" is banned`
	if got != want {
		t.Fatalf("rustAttrBodyFinding = %q, want %q", got, want)
	}
}

// TC-115: byte 0x80 is a name byte, because Rust names may hold
// Unicode letters.
func TestMutationRustNameByteBoundary(t *testing.T) {
	if !rustNameByte(0x80) {
		t.Fatal("rustNameByte(0x80) = false, want true")
	}
	if rustNameByte(0x7f) {
		t.Fatal("rustNameByte(0x7f) = true, want false")
	}
}

// TC-115: an empty raw string r"" ends right after its opening quote.
func TestMutationRustEmptyRawString(t *testing.T) {
	if got := rawStringLen(`r""`, 0); got != 3 {
		t.Fatalf("rawStringLen(r\"\") = %d, want 3", got)
	}
	if got := rawStringLen(`r#""#`, 0); got != 5 {
		t.Fatalf("rawStringLen(r#\"\"#) = %d, want 5", got)
	}
}

// TC-115: every path item in a cfg_attr is checked, not only the first.
func TestMutationRustSecondPathItem(t *testing.T) {
	src := "#[cfg_attr(a, path = \"a.rs\", path = \"b.txt\")]\n" +
		"mod m;\n"
	line, msg := rustFinding(src)
	if line != 1 || msg != rustOutsideMsg {
		t.Fatalf("rustFinding = %d %q, want 1 %q",
			line, msg, rustOutsideMsg)
	}
}

// TC-115: every cfg attribute is checked, not only the first.
func TestMutationRustSecondCfg(t *testing.T) {
	src := "#[cfg(unix)]\nfn a() {}\n#[cfg(clippy)]\nfn b() {}\n"
	view, bad := rustCodeView(src)
	if bad != -1 {
		t.Fatalf("rustCodeView bad = %d, want -1", bad)
	}
	line, msg := rustAttrFinding(view, src)
	if line != 3 || msg != rustToolMsg {
		t.Fatalf("rustAttrFinding = %d %q, want 3 %q",
			line, msg, rustToolMsg)
	}
}

// TC-115: an odd space as the very first byte is refused.
func TestMutationRustOddSpaceAtStart(t *testing.T) {
	line, msg := rustFinding("\vfn a() {}\n")
	if line != 1 || msg != rustSpaceMsg {
		t.Fatalf("rustFinding = %d %q, want 1 %q",
			line, msg, rustSpaceMsg)
	}
}

// TC-115: a fragment macro call at the very end of the file is found.
func TestMutationRustMacroAtEnd(t *testing.T) {
	if got := rustMacroFinding("$m!"); got != 1 {
		t.Fatalf("rustMacroFinding($m!) = %d, want 1", got)
	}
}

// TC-115: a != comparison does not hide a later fragment macro call.
func TestMutationRustMacroAfterCompare(t *testing.T) {
	if got := rustMacroFinding("$a != $b;\n$m!(x)\n"); got != 2 {
		t.Fatalf("rustMacroFinding = %d, want 2", got)
	}
}

// TC-115: every #[path] attribute is checked, not only the first.
func TestMutationRustSecondPathAttr(t *testing.T) {
	src := "#[path = \"a.rs\"]\nmod a;\n#[path = \"b.txt\"]\nmod b;\n"
	view, _ := rustCodeView(src)
	line, msg := rustOutsideFinding(view, src)
	if line != 3 || msg != rustOutsideMsg {
		t.Fatalf("rustOutsideFinding = %d %q, want 3 %q",
			line, msg, rustOutsideMsg)
	}
}

// TC-115: every include! call is checked, not only the first.
func TestMutationRustSecondInclude(t *testing.T) {
	src := "include!(\"a.rs\");\ninclude!(\"b.txt\");\n"
	view, _ := rustCodeView(src)
	line, msg := rustOutsideFinding(view, src)
	if line != 2 || msg != rustOutsideMsg {
		t.Fatalf("rustOutsideFinding = %d %q, want 2 %q",
			line, msg, rustOutsideMsg)
	}
}
