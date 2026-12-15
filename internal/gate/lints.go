// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
)

// The TOML rules fail closed. A TOML file in this repository may not
// use backslash escapes or multi-line strings, so every string is one
// plain line and a small reader sees exactly what Cargo sees. Every
// Cargo lint level must be "forbid", "deny", or "warn"; anything else
// (allow, expect, a typo, an array) is refused. Flags in rustflags,
// rustdocflags, and [alias] values are checked like a command line.

// tomlFinding is one refused TOML statement.
type tomlFinding struct {
	Line int
	Rule string
	Fix  string
}

// plainFix tells a beginner how to write TOML the gate can read.
const plainFix = "write each string on one line, with no backslash"

// tomlStatement is one key = value or [header], joined across lines
// while an array or inline table is open.
type tomlStatement struct {
	line int
	text string
}

// tomlSuppressed returns the first refused statement, or Line 0. One
// shared path holds the table header and the statement key, so no key
// is copied per statement and the reader stays linear.
func tomlSuppressed(name string, content []byte) tomlFinding {
	stmts, bad := tomlStatements(string(content))
	if bad.Line > 0 {
		return bad
	}
	path := &tomlPath{fuzz: isFuzzManifest(name, stmts)}
	base := 0
	for _, st := range stmts {
		if name, ok := tomlHeader(st.text); ok {
			path.cut(0)
			for _, part := range name {
				path.push(part)
			}
			base = len(path.parts)
			continue
		}
		eq := indexOutsideQuotes(st.text, '=')
		if eq < 0 {
			continue
		}
		path.cut(base)
		for _, part := range tomlKey(st.text[:eq]) {
			path.push(part)
		}
		if f := tomlValueFinding(path, st.text[eq+1:]); f != "" {
			return tomlFinding{st.line, f, suppressFix}
		}
	}
	return tomlFinding{}
}

// tomlStatements splits the file into statements and refuses escapes,
// multi-line strings, and a value left open at the end of the file.
func tomlStatements(src string) ([]tomlStatement, tomlFinding) {
	var out []tomlStatement
	var parts []string // the lines of the statement being read
	start, depth := 0, 0
	for i, raw := range strings.Split(src, "\n") {
		code := strings.TrimSpace(cutComment(
			strings.TrimSuffix(raw, "\r")))
		if strings.ContainsRune(code, '\\') {
			return nil, tomlFinding{i + 1,
				"a TOML escape is not allowed in config", plainFix}
		}
		if strings.Contains(code, `"""`) ||
			strings.Contains(code, `'''`) {
			return nil, tomlFinding{i + 1,
				"a multi-line TOML string is not allowed in config",
				plainFix}
		}
		if code == "" {
			continue
		}
		if len(parts) == 0 {
			start = i + 1
		}
		parts = append(parts, code)
		depth += bracketDelta(code)
		if depth < 0 {
			return nil, tomlFinding{i + 1, "unbalanced TOML brackets",
				plainFix}
		}
		if depth == 0 {
			out = append(out,
				tomlStatement{start, strings.Join(parts, " ")})
			parts = parts[:0]
		}
	}
	if depth != 0 {
		return nil, tomlFinding{start,
			"a TOML array or inline table is never closed", plainFix}
	}
	return out, tomlFinding{}
}

// tomlHeader reports a [table] or [[array]] header and its key.
func tomlHeader(s string) ([]string, bool) {
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") ||
		indexOutsideQuotes(s, '=') >= 0 {
		return nil, false
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	inner = strings.TrimSuffix(strings.TrimPrefix(inner, "["), "]")
	return tomlKey(inner), true
}

// tomlKey splits a dotted key outside quotes, trims each segment, and
// removes its quotes, so `"lints" . rust` reads as [lints rust]. The
// range runs one step past the last byte to close the last segment;
// it is bounded by construction, so no mutated operator can make it
// loop forever (L-036).
func tomlKey(k string) []string {
	var segs []string
	start := 0
	var q byte
	for i := range len(k) + 1 {
		if i < len(k) {
			c := k[i]
			switch {
			case q != 0:
				if c == q {
					q = 0
				}
				continue
			case c == '"' || c == '\'':
				q = c
				continue
			case c != '.':
				continue
			}
		}
		seg := strings.TrimSpace(k[start:i])
		if len(seg) >= 2 && (seg[0] == '"' || seg[0] == '\'') &&
			seg[len(seg)-1] == seg[0] {
			seg = seg[1 : len(seg)-1]
		}
		segs = append(segs, seg)
		start = i + 1
	}
	return segs
}

// tomlValueFinding checks one statement's value at its full key path.
// A value that cannot be read is refused when it may hold a lint, a
// flag, a test switch, or a compiler wrapper. The path is put back as
// it was before the call.
func tomlValueFinding(p *tomlPath, value string) string {
	if p.isFlagKey() {
		if msg := flagValueFinding(p, value); msg != "" {
			return msg
		}
	}
	mark := len(p.parts)
	w := leafWalker{src: value, path: p,
		onLeaf: func(lf tomlLeaf) string { return tomlLeafFinding(p, lf) }}
	ok := w.walk()
	p.cut(mark)
	switch {
	case w.msg != "":
		return w.msg
	case !ok && riskyValue(p, value):
		return "a Cargo value cannot be read; write it plainly"
	}
	return ""
}

// tomlLeafFinding runs every rule on one leaf at the path p.
func tomlLeafFinding(p *tomlPath, lf tomlLeaf) string {
	if p.isFlagKey() {
		if msg := flagValueFinding(p, lf.text); msg != "" {
			return msg
		}
	}
	if msg := keyRuleFinding(p, lf); msg != "" {
		return msg
	}
	return lintLeafFinding(p, lf)
}

// lintLeafFinding refuses a lint level that is not forbid, deny, or
// warn. A level sits at lints.<tool>.<lint> or at its .level key.
func lintLeafFinding(p *tomlPath, lf tomlLeaf) string {
	rest := p.lintRest()
	if rest != 2 && (rest != 3 || p.last() != "level") {
		return ""
	}
	if lf.isString {
		switch lf.text {
		case "forbid", "deny", "warn":
			return ""
		}
	}
	return fmt.Sprintf("Cargo lint %q is set to %q; use forbid, "+
		"deny, or warn", p.String(), lf.text)
}

// cutComment removes a # comment that is outside quotes. Escapes are
// refused before this matters, so quotes always pair up.
func cutComment(line string) string {
	if i := indexOutsideQuotes(line, '#'); i >= 0 {
		return line[:i]
	}
	return line
}

// indexOutsideQuotes finds the first c that is not inside a string.
// The range loop is bounded by construction (L-036).
func indexOutsideQuotes(s string, c byte) int {
	var q byte
	for i := range len(s) {
		switch {
		case q != 0:
			if s[i] == q {
				q = 0
			}
		case s[i] == '"' || s[i] == '\'':
			q = s[i]
		case s[i] == c:
			return i
		}
	}
	return -1
}

// bracketDelta counts [ and { minus ] and } outside quotes. The range
// loop is bounded by construction (L-036).
func bracketDelta(s string) int {
	d := 0
	var q byte
	for i := range len(s) {
		switch {
		case q != 0:
			if s[i] == q {
				q = 0
			}
		case s[i] == '"' || s[i] == '\'':
			q = s[i]
		case s[i] == '[' || s[i] == '{':
			d++
		case s[i] == ']' || s[i] == '}':
			d--
		}
	}
	return d
}
