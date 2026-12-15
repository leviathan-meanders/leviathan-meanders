// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strings"
)

// This file builds the "code view" of a Rust file and runs every Rust
// rule on it. rustc treats a comment as a blank between tokens, so
// #/**/[allow(x)] is a real allowance. The code view turns every
// comment into spaces and blanks the inside of every string and char
// literal, keeping the quotes. Newlines stay, so line numbers hold,
// and every byte keeps its offset. It is built in one left-to-right
// pass, so the time is linear in the file size.
//
// Example: `let s = "#[cfg("; // #[allow(x)]` becomes
// `let s = "      ";               ` so neither text is read as code.

// rustOpenMsg is the finding for a literal or comment that never ends.
const rustOpenMsg = "a Rust string, char, or comment is never closed"

// rustCodeView returns the code view of src and -1, or "" and the
// offset of a string, char, or comment that never ends.
func rustCodeView(src string) (string, int) {
	out := []byte(src)
	i := 0
	// Every pass moves i forward, so len(src) passes are enough.
	for range len(src) {
		if i >= len(src) {
			break
		}
		n := rustSkip(src, i)
		if n < 0 {
			return "", i
		}
		if n == 0 {
			i++
			continue
		}
		open, closeLen := rustDelims(src, i, n)
		for k := i + open; k < i+n-closeLen; k++ {
			if src[k] != '\n' {
				out[k] = ' '
			}
		}
		i += n
	}
	return string(out), -1
}

// rustDelims returns how many bytes open and close the literal or
// comment of length n at i. A comment keeps none, so all of it turns
// into spaces. A string or char keeps its quotes, and a raw string
// keeps r#" and "# as well.
func rustDelims(src string, i, n int) (int, int) {
	switch src[i] {
	case '"', '\'':
		return 1, 1
	case 'r':
		h := strings.IndexByte(src[i:i+n], '"') - 1
		return h + 2, h + 1
	}
	return 0, 0
}

// rustPathAttr finds a #[path = ...] attribute.
var rustPathAttr = regexp.MustCompile(
	`#\s*!?\s*\[\s*(?:r#)?path\s*=\s*`)

// rustPathItem finds a path = item inside a cfg_attr body, such as
// cfg_attr(windows, path = "win.rs").
var rustPathItem = regexp.MustCompile(`,\s*(?:r#)?path\s*=\s*`)

// rustInclude finds the word include. Only a direct include!("x.rs")
// call may use it, so use core::include as inc; is refused.
// include_str! and include_bytes! read data, not code, so they do not
// match: the _ after include is a name byte.
var rustInclude = regexp.MustCompile(`\binclude\b`)

// rustFragMacro finds a macro call whose name is a $ fragment, such as
// $m!("x.txt"), which m!(include) turns into an include. $a != $b is
// a comparison, not a call; rustMacroFinding lets it pass.
var rustFragMacro = regexp.MustCompile(`\$\s*[A-Za-z_][A-Za-z0-9_]*\s*!`)

// rustBareAttr finds an allow, expect, ignore, rustfmt::skip, or
// rustfmt_skip bracket group with no # before it. A macro can put
// the # in from a tt fragment, as in $h [ignore] with m!(#), so the
// group alone is refused.
var rustBareAttr = regexp.MustCompile(cat(`\[\s*(?:r#)?(?:`,
	`(?:allow|expect)\s*\(|ig`, `nore\b|rustfmt\s*::\s*skip\b|`,
	`rustfmt_skip\b)`))

// rustOutsideMsg is the finding for Rust read from a non-.rs file.
var rustOutsideMsg = cat("Rust code may only come from a .rs file; ",
	"#[path] and include! must name one plain \".rs\" string")

// rustOddSpace holds the whitespace rustc accepts beyond the ASCII
// blanks: vertical tab, NEL, the two direction marks, and the line and
// paragraph separators. The rules read only ASCII blanks, so these are
// refused outside strings, chars, and comments.
const rustOddSpace = "\v\u0085\u200e\u200f\u2028\u2029"

// Messages for the shebang and odd whitespace rules.
var (
	rustShebangMsg = cat("a Rust file may not start with #! unless it is ",
		"an inner attribute #![")
	rustSpaceMsg = cat("a Rust file may not use a vertical tab or a ",
		"Unicode space or direction mark outside strings and comments")
)

// rustFinding runs every Rust rule on the code view of src. It
// returns the 1-based line and message of the first finding, or 0.
func rustFinding(src string) (int, string) {
	if strings.HasPrefix(src, "#!") {
		if at := skipBlanks(src, 2); at >= len(src) || src[at] != '[' {
			return 1, rustShebangMsg
		}
	}
	view, bad := rustCodeView(src)
	if bad >= 0 {
		return lineOf(src, bad), rustOpenMsg
	}
	if at := strings.IndexAny(view, rustOddSpace); at >= 0 {
		return lineOf(view, at), rustSpaceMsg
	}
	if line, msg := rustAttrFinding(view, src); line > 0 {
		return line, msg
	}
	for _, re := range suppressionRust {
		if at := re.FindStringIndex(view); at != nil {
			tok := strings.Join(strings.Fields(view[at[0]:at[1]]), " ")
			return lineOf(view, at[0]),
				fmt.Sprintf("suppression %q is banned", clip40(tok))
		}
	}
	if at := rustBareAttr.FindStringIndex(view); at != nil {
		tok := strings.Join(strings.Fields(view[at[0]:at[1]]), " ")
		return lineOf(view, at[0]),
			fmt.Sprintf("suppression %q is banned", clip40(tok))
	}
	if line := rustMacroFinding(view); line > 0 {
		return line, rustOutsideMsg
	}
	return rustOutsideFinding(view, src)
}

// rustMacroFinding returns the line of the first macro call whose name
// is a $ fragment, or 0. A ! followed by = is the != operator.
func rustMacroFinding(view string) int {
	for _, m := range rustFragMacro.FindAllStringIndex(view, -1) {
		if m[1] >= len(view) || view[m[1]] != '=' {
			return lineOf(view, m[0])
		}
	}
	return 0
}

// rustOutsideFinding refuses #[path] and include unless each names
// exactly one plain string literal that ends in .rs. Anything else,
// such as include!(concat!(env!("OUT_DIR"), "/x.rs")) or a renamed
// include, is refused: the gate cannot see the file, so it fails
// closed.
func rustOutsideFinding(view, src string) (int, string) {
	for _, m := range rustPathAttr.FindAllStringIndex(view, -1) {
		if rustLiteralEnd(view, src, m[1]) == -1 {
			return lineOf(view, m[0]), rustOutsideMsg
		}
	}
	for _, m := range rustInclude.FindAllStringIndex(view, -1) {
		if !rustIncludeCallOK(view, src, m[1]) {
			return lineOf(view, m[0]), rustOutsideMsg
		}
	}
	return 0, ""
}

// rustIncludeCallOK reports the word include at i followed by !, an
// opening bracket, and one plain .rs string (rustIncludeOK).
func rustIncludeCallOK(view, src string, i int) bool {
	i = skipBlanks(view, i)
	if i >= len(view) || view[i] != '!' {
		return false
	}
	i = skipBlanks(view, i+1)
	if i >= len(view) || strings.IndexByte("([{", view[i]) < 0 {
		return false
	}
	return rustIncludeOK(view, src, i+1)
}

// rustIncludeOK reports an include! whose bracket, opened just before
// i, holds one plain .rs string and an optional trailing comma.
func rustIncludeOK(view, src string, i int) bool {
	closer := byte(')')
	switch view[i-1] {
	case '[':
		closer = ']'
	case '{':
		closer = '}'
	}
	end := rustLiteralEnd(view, src, skipBlanks(view, i))
	if end == -1 {
		return false
	}
	at := skipBlanks(view, end)
	if at < len(view) && view[at] == ',' {
		at = skipBlanks(view, at+1)
	}
	return at < len(view) && view[at] == closer
}

// rustLiteralEnd checks for a plain "..." string at i whose text in
// src ends in .rs, in any case. It returns the offset after the
// closing quote, or -1.
func rustLiteralEnd(view, src string, i int) int {
	if i >= len(view) || view[i] != '"' {
		return -1
	}
	n := strings.IndexByte(view[i+1:], '"')
	if n < 0 || !strings.HasSuffix(
		strings.ToLower(src[i+1:i+1+n]), ".rs") {
		return -1
	}
	return i + n + 2
}

// skipBlanks returns the first offset at or after i that is not a
// blank. The code view has turned comments into blanks already.
func skipBlanks(s string, i int) int {
	for i < len(s) && strings.IndexByte(" \t\r\n", s[i]) >= 0 {
		i++
	}
	return i
}
