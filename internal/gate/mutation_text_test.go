// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"strings"
	"testing"
)

// mtFindings runs one check and returns its findings.
func mtFindings(check func(Entry, *Report), p, body string) []Finding {
	r := &Report{}
	check(Entry{Path: p, Content: []byte(body)}, r)
	return r.Findings
}

// mtWantLine asserts exactly one finding on the given line.
func mtWantLine(t *testing.T, got []Finding, line int, rule string) {
	t.Helper()
	if len(got) != 1 || got[0].Line != line || got[0].Rule != rule {
		t.Fatalf("got %+v; want one %q finding on line %d",
			got, rule, line)
	}
}

// TC-06: a CR at byte 0 and a NUL at byte 0 are still found.
func TestMutationTextEncodingAtStart(t *testing.T) {
	got := mtFindings(CheckEncoding, "a.go", "\r\nx\n")
	mtWantLine(t, got, 1, "CRLF line endings are banned")
	got = mtFindings(CheckEncoding, "a.go", "\x00abc")
	mtWantLine(t, got, 1, "binary content in a text file")
}

// TC-08: exactly 400 lines pass; the long-line finding names the
// real 1-based line.
func TestMutationTextGeometryBounds(t *testing.T) {
	body := strings.Repeat("x\n", 400)
	if got := mtFindings(CheckGeometry, "a.go", body); len(got) != 0 {
		t.Fatalf("400 lines: got %+v; want none", got)
	}
	long := "a\nb\n" + strings.Repeat("y", 81) + "\n"
	got := mtFindings(CheckGeometry, "a.go", long)
	mtWantLine(t, got, 3, "line is longer than 80 characters")
}

// TC-10: a line of exactly 80 characters passes.
func TestMutationTextGeometryEighty(t *testing.T) {
	body := strings.Repeat("z", 80) + "\n"
	if got := mtFindings(CheckGeometry, "a.go", body); len(got) != 0 {
		t.Fatalf("80 chars: got %+v; want none", got)
	}
}

// TC-01: a banned shell word at byte 0 is found on line 1.
func TestMutationTextShellAtStart(t *testing.T) {
	got := mtFindings(CheckShell, "a.go", cat("pw", "sh")+" x\n")
	mtWantLine(t, got, 1, "forbidden Windows shell reference")
}

// TC-115: structuredFinding returns empty text when nothing is found.
func TestMutationTextStructuredEmpty(t *testing.T) {
	cases := []Entry{
		{Path: "a.rs", Content: []byte("fn main() {}\n")},
		{Path: "a.yml", Content: []byte("name: x\n")},
		{Path: "a.sh", Content: []byte("#!/usr/bin/env bash\n")},
	}
	for _, e := range cases {
		line, msg, fix := structuredFinding(e)
		if line != 0 || msg != "" || fix != "" {
			t.Fatalf("%s: got %d %q %q; want 0 and empty",
				e.Path, line, msg, fix)
		}
	}
}

// TC-115: a variable name cannot start with any digit, and the name
// byte ranges include their end letters and digits.
func TestMutationTextNameBytes(t *testing.T) {
	if isPlainName("0X") || isPlainName("9X") {
		t.Fatal("a name starting with a digit was accepted")
	}
	if !isPlainName("X0") {
		t.Fatal("X0 was refused")
	}
	for _, c := range []byte("_azAZ09") {
		if !isNameByte(c) {
			t.Fatalf("%q should be a name byte", c)
		}
	}
	for _, c := range []byte("`{@[/:-") {
		if isNameByte(c) {
			t.Fatalf("%q should not be a name byte", c)
		}
	}
}

// TC-71: lowerByte folds the last capital letter.
func TestMutationTextLowerByte(t *testing.T) {
	if lowerByte('Z') != 'z' || lowerByte('A') != 'a' {
		t.Fatal("capital letters were not folded")
	}
	if lowerByte('[') != '[' || lowerByte('@') != '@' {
		t.Fatal("a non-letter was changed")
	}
}

// TC-71: a 200-byte name is allowed; 201 bytes and byte 0x80 are not.
func TestMutationTextDenyLimits(t *testing.T) {
	m, err := newDenyMatcher([]string{strings.Repeat("q", 200)})
	if err != nil || m == nil {
		t.Fatalf("200-byte name: got %v; want a matcher", err)
	}
	if _, err := newDenyMatcher(
		[]string{strings.Repeat("q", 201)}); err == nil {
		t.Fatal("201-byte name was accepted")
	}
	if _, err := newDenyMatcher([]string{"a\x80"}); err == nil {
		t.Fatal("byte 0x80 was accepted")
	}
	if _, err := newDenyMatcher([]string{"a\x7f"}); err != nil {
		t.Fatalf("byte 0x7f was refused: %v", err)
	}
}

// TC-68: a space is printable and stays unquoted; a control byte
// is quoted.
func TestMutationTextQuotePath(t *testing.T) {
	if got := quotePath("a b"); got != "a b" {
		t.Fatalf("got %q; want %q", got, "a b")
	}
	if got := quotePath("a\x1fb"); got != `"a\x1fb"` {
		t.Fatalf("got %q; want the quoted form", got)
	}
}

// TC-46: Print writes a fix line only when there is a fix.
func TestMutationTextPrintFix(t *testing.T) {
	r := &Report{}
	r.Fail("a.go", 0, "rule one", "")
	r.Fail("b.go", 2, "rule two", "do this")
	var buf bytes.Buffer
	r.Print(&buf)
	want := "GATE FAIL: a.go: rule one\n" +
		"GATE FAIL: b.go:2: rule two\n  fix: do this\n"
	if buf.String() != want {
		t.Fatalf("got %q; want %q", buf.String(), want)
	}
}

// TC-14: the literal prefilter is a lower-case byte test. A long s
// (U+017F) folds to s only inside the regular expression, so the
// prefilter passes over the pattern for a path and for content.
func TestMutationTextSecretPrefilter(t *testing.T) {
	word := string(rune(0x17f)) + "ecret_access_key=1"
	folds := false
	for _, p := range secretPatterns {
		folds = folds || (p.lit == "secret" && p.re.MatchString(word))
	}
	if !folds {
		t.Fatal("the secret pattern no longer folds the long s")
	}
	r := &Report{}
	CheckSecrets(Entry{Path: "docs/" + word + ".md"}, r)
	if len(r.Findings) != 0 {
		t.Fatalf("path: got %+v; want none", r.Findings)
	}
	r = &Report{}
	CheckSecrets(Entry{Path: "a.md", Content: []byte(word + "\n")}, r)
	if len(r.Findings) != 0 {
		t.Fatalf("content: got %+v; want none", r.Findings)
	}
}

// TC-71: the matcher follows its fail links. A name that only starts
// inside another name is found, and a broken run of a name is not.
func TestMutationTextDenyFailLinks(t *testing.T) {
	m, err := newDenyMatcher([]string{"aabq", "bz"})
	if err != nil {
		t.Fatal(err)
	}
	if got := m.find([]byte("aabz")); got != 2 {
		t.Fatalf("aabz: got %d; want 2", got)
	}
	one, err := newDenyMatcher([]string{"abc"})
	if err != nil {
		t.Fatal(err)
	}
	if got := one.find([]byte("abxc")); got != -1 {
		t.Fatalf("abxc: got %d; want -1", got)
	}
	if got := one.find([]byte("ababc")); got != 2 {
		t.Fatalf("ababc: got %d; want 2", got)
	}
}
