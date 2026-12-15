// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// This file reads Rust cfg and cfg_attr attributes, which a regular
// expression cannot read safely: a ] or ) inside a string, a char, or
// a comment does not end the attribute. The rules run on the code
// view (rust_view.go), where comments and literal text are blanks, so
// counting brackets finds the real end of each attribute. An attribute
// that never closes is refused. Every attribute is scanned once, so
// the time is linear in the file size.
//
// Example: #[cfg_attr(feature = "]", allow(dead_code))] is refused,
// because the ] is inside a string and the allow is still there.

// rustCfgStart finds the start of a cfg or cfg_attr attribute.
var rustCfgStart = regexp.MustCompile(
	`#\s*!?\s*\[\s*(?:r#)?cfg(_attr)?\s*\(`)

// rustMacroAttr finds an attribute built from a macro fragment, such
// as #[$a] or #![$($t)*]. macro_rules can then emit a lint allowance
// without the text appearing in the file. A $ inside a cfg or cfg_attr
// body is refused too, so #[cfg_attr(c, $x(y))] cannot hide an allow.
// #[doc = $d] is fine: its name is not a fragment. A # followed by a
// $ is refused too, because "# $t" with m!([allow(x)]), or "$h [x]"
// with m!(#), builds the whole attribute from a tt fragment.
var rustMacroAttr = regexp.MustCompile(`#\s*!?\s*(?:\[\s*)?\$`)

// rustToolCfg finds the cfg names clippy and rustfmt. cfg(not(clippy))
// hides code from clippy alone, and cfg_attr(rustfmt, rustfmt::skip)
// hides it from rustfmt, so neither may appear in a cfg or cfg_attr.
var rustToolCfg = regexp.MustCompile(`\b(clippy|rustfmt)`)

// rustToolMsg is the finding for a cfg that names clippy or rustfmt.
var rustToolMsg = cat("a cfg or cfg_attr that names clippy or rustfmt ",
	"is not allowed")

// rustAttrAllow finds a lint allowance or an ignored test in a
// cfg_attr body. It reads the original text, strings and comments
// kept, so it is strict.
var rustAttrAllow = regexp.MustCompile(cat(`\b(allow|expect|ig`,
	`nore)\b`))

// rustFixedCfg finds a fixed condition: an empty any() or all(), or
// the word true or false. It reads the body with strings blanked, so
// "true" in a doc string is not a match.
var rustFixedCfg = regexp.MustCompile(
	`\b(any|all)\s*\(\s*\)|\b(true|false)\b`)

// rustFragMsg is the finding for an attribute a macro can rewrite.
var rustFragMsg = cat("an attribute built from a macro fragment is ",
	"not allowed")

// rustAttrFinding returns the 1-based line and message of the first
// refused cfg, cfg_attr, or macro-built attribute, or 0 and "". It
// reads the code view, so an attribute never starts inside a string
// or a comment. The original src is used for the strict allow check
// and for #[path] literals inside cfg_attr.
func rustAttrFinding(view, src string) (int, string) {
	if at := rustMacroAttr.FindStringIndex(view); at != nil {
		return lineOf(view, at[0]), rustFragMsg
	}
	next := 0
	for _, m := range rustCfgStart.FindAllStringSubmatchIndex(view, -1) {
		if m[0] < next {
			continue // inside the attribute read just before
		}
		end := rustAttrEnd(view, m[1])
		if end == -1 {
			return lineOf(view, m[0]),
				"a Rust cfg attribute is never closed"
		}
		next = end
		if msg := rustAttrBodyFinding(view, src, m, end); msg != "" {
			return lineOf(view, m[0]), msg
		}
	}
	return 0, ""
}

// rustAttrBodyFinding checks one cfg or cfg_attr attribute that spans
// m[0] to end. A $ fragment, a clippy or rustfmt name, an allow or
// ignore, a fixed condition, or a path item that does not name a .rs
// file is refused.
func rustAttrBodyFinding(view, src string, m []int, end int) string {
	code := view[m[1]:end]
	if strings.IndexByte(code, '$') >= 0 {
		return rustFragMsg
	}
	if rustToolCfg.MatchString(code) {
		return rustToolMsg
	}
	body := src[m[0]:end]
	isAttr := m[2] >= 0
	if (isAttr && rustAttrAllow.MatchString(body)) ||
		rustFixedCfg.MatchString(code) {
		return fmt.Sprintf("suppression %q is banned", clip40(body))
	}
	if !isAttr {
		return ""
	}
	for _, p := range rustPathItem.FindAllStringIndex(code, -1) {
		if rustLiteralEnd(view, src, m[1]+p[1]) == -1 {
			return rustOutsideMsg
		}
	}
	return ""
}

// clip40 cuts a token to 40 bytes for a message.
func clip40(s string) string {
	return s[:min(len(s), 40)]
}

// rustAttrEnd scans the code view from just after the opening ( of an
// attribute to the byte after its closing ). The view has no comment
// and no literal text left, so every bracket in it is code. It returns
// -1 when the attribute never closes. The loop ranges over the rest of
// the view, so it ends after at most len(view)-i passes.
func rustAttrEnd(view string, i int) int {
	if i > len(view) {
		return -1
	}
	rest := view[i:]
	depth := 1
	for k := range len(rest) {
		switch rest[k] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return i + k + 1
			}
		}
	}
	return -1
}

// rustSkip returns the length of a string, raw string, char, or
// comment that starts at i, 0 when none starts there, or -1 when one
// starts but never ends.
func rustSkip(src string, i int) int {
	switch {
	case strings.HasPrefix(src[i:], "//"):
		if j := strings.IndexByte(src[i:], '\n'); j >= 0 {
			return j
		}
		return len(src) - i
	case strings.HasPrefix(src[i:], "/*"):
		return blockCommentLen(src, i)
	case src[i] == '"':
		return quotedLen(src, i)
	case src[i] == 'r' && rawPrefixOK(src, i):
		return rawStringLen(src, i)
	case src[i] == '\'':
		return charLen(src, i)
	}
	return 0
}

// rawPrefixOK reports an r that starts a raw-string prefix: r, br, or
// cr as a whole token. The byte before the r (or before its b or c)
// must not be a name byte. Example: in xbr"\" " the r ends the name
// xbr, so the string after it is a plain string with escapes.
func rawPrefixOK(src string, i int) bool {
	if i == 0 || !rustNameByte(src[i-1]) {
		return true
	}
	if src[i-1] != 'b' && src[i-1] != 'c' {
		return false
	}
	return i == 1 || !rustNameByte(src[i-2])
}

// rustNameByte reports a byte that may be part of a Rust name. Every
// non-ASCII byte counts, because a Rust name may hold Unicode letters.
func rustNameByte(c byte) bool {
	return c >= 0x80 || isNameByte(c)
}

// blockCommentLen returns the length of a nested /* */ comment.
func blockCommentLen(src string, i int) int {
	depth := 0
	j := i
	// Every pass moves j forward, so len(src) passes are enough.
	for range len(src) {
		if j+1 >= len(src) {
			break
		}
		switch src[j : j+2] {
		case "/*":
			depth++
			j += 2
		case "*/":
			depth--
			j += 2
			if depth == 0 {
				return j - i
			}
		default:
			j++
		}
	}
	return -1
}

// quotedLen returns the length of a "..." string with escapes.
func quotedLen(src string, i int) int {
	j := i + 1
	// Every pass moves j forward, so len(src) passes are enough.
	for range len(src) {
		if j >= len(src) {
			break
		}
		switch src[j] {
		case '\\':
			j++
		case '"':
			return j + 1 - i
		}
		j++
	}
	return -1
}

// rawStringLen returns the length of r"..." or r#"..."# at i, 0 when
// the r does not start a raw string, or -1 when it never ends. The #
// run is counted with strings.TrimLeft, so no hand-moved loop index.
func rawStringLen(src string, i int) int {
	if i+1 > len(src) {
		return 0
	}
	rest := src[i+1:]
	j := i + 1 + len(rest) - len(strings.TrimLeft(rest, "#"))
	if j >= len(src) || src[j] != '"' {
		return 0
	}
	endText := "\"" + src[i+1:j]
	k := strings.Index(src[j+1:], endText)
	if k < 0 {
		return -1
	}
	return j + 1 + k + len(endText) - i
}

// charLen returns the length of a char literal such as 'a', '\n',
// or '\u{5d}', 0 for a lifetime such as 'a, or -1 when an escaped
// char never ends.
func charLen(src string, i int) int {
	if i+1 < len(src) && src[i+1] == '\\' {
		start := i + 3
		if start > len(src) {
			return -1
		}
		k := strings.IndexByte(src[start:min(len(src), start+12)], '\'')
		if k < 0 {
			return -1
		}
		return start + k + 1 - i
	}
	_, size := utf8.DecodeRuneInString(src[min(len(src), i+1):])
	if end := i + 1 + size; size > 0 && end < len(src) &&
		src[end] == '\'' {
		return end + 1 - i
	}
	return 0
}

// lineOf returns the 1-based line of byte at in src. It is called
// once, for the finding, so the scan stays linear.
func lineOf(src string, at int) int {
	return strings.Count(src[:at], "\n") + 1
}
