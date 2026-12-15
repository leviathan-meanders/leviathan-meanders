// SPDX-License-Identifier: Apache-2.0
package gate

import "strings"

// hooksPathReadModes are the git config modes that read, list, or
// unset a value. None of them can point Git at another hook folder.
var hooksPathReadModes = map[string]bool{
	"get": true, "--get": true, "--get-all": true, "--get-regexp": true,
	"--get-urlmatch": true, "unset": true, "--unset": true,
	"--unset-all": true, "list": true, "-l": true, "--list": true,
}

// hooksPathBoolFlags are non-value git config flags allowed with
// read, list, or unset modes. Any unlisted token fails the check.
var hooksPathBoolFlags = map[string]bool{
	"--local": true, "--global": true, "--system": true, "--worktree": true,
	"--includes": true, "--no-includes": true, "--null": true, "-z": true,
	"--bool": true, "--int": true, "--bool-or-int": true, "--path": true,
	"--expiry-date": true, "--show-origin": true, "--show-scope": true,
	"--name-only": true, "--fixed-value": true, "--all": true,
}

// hooksPathValueFlags are git config flags whose next argument is a
// value (not a mode), so a flag like "--file get" skips "get".
var hooksPathValueFlags = map[string]bool{
	"--file": true, "-f": true, "--blob": true, "--default": true,
	"--value": true, "--type": true, "-t": true,
}

// hooksPathValuePrefixes are inline value flags allowed with reads.
var hooksPathValuePrefixes = []string{
	"--file=", "--blob=", "--default=", "--value=", "--type=",
}

// isStrictHooksPathRead validates raw before the key using quote-aware
// tokenization and a strict whitelist of read/unset/list flags.
func isStrictHooksPathRead(raw string, pos, loc []int, md, isGo bool) bool {
	start, end := pos[loc[0]], pos[loc[1]-1]+1
	if end-start != loc[1]-loc[0] {
		return false
	}
	if start > 0 && end < len(raw) &&
		(raw[start-1] == '"' || raw[start-1] == '\'') &&
		raw[end] == raw[start-1] &&
		!(start >= 2 && raw[start-2] == '\\') {
		start--
	}
	toks, ok := hpReadTokens(raw[:start], md, isGo)
	if !ok {
		return false
	}
	for i, tok := range toks {
		if tok == "config" {
			return hpValidReadFlags(toks[i+1:])
		}
	}
	return false
}

type hpFrame struct {
	tokens    []string
	cur       strings.Builder
	hasTok    bool
	quote     byte
	hasConfig bool
	sub       bool
}

type hpLexer struct {
	stack []hpFrame
	md    bool
	isGo  bool
	bad   bool
}

func (l *hpLexer) top() *hpFrame { return &l.stack[len(l.stack)-1] }

func (l *hpLexer) flush() {
	f := l.top()
	if !f.hasTok {
		return
	}
	tok := f.cur.String()
	f.tokens = append(f.tokens, tok)
	if tok == "config" {
		f.hasConfig = true
	}
	f.cur.Reset()
	f.hasTok = false
}

func (l *hpLexer) stepQuoted(s string, i int) int {
	f := l.top()
	c := s[i]
	if f.quote == '"' && c == '\\' && i+1 < len(s) {
		f.cur.WriteByte(s[i+1])
		f.hasTok = true
		return i + 1
	}
	if c == f.quote {
		f.quote = 0
		f.hasTok = true
		return i
	}
	if f.quote == '"' && c == '$' && i+1 < len(s) && s[i+1] == '(' {
		l.stack = append(l.stack, hpFrame{sub: true})
		return i + 1
	}
	f.cur.WriteByte(c)
	f.hasTok = true
	return i
}

func (l *hpLexer) popSub() {
	l.flush()
	if len(l.stack) > 1 {
		wasSub := l.top().sub
		l.stack = l.stack[:len(l.stack)-1]
		outer := l.top()
		if wasSub {
			outer.cur.WriteByte('x')
			outer.hasTok = true
		}
		return
	}
	l.top().tokens = nil
	l.top().hasConfig = false
}

func (l *hpLexer) stepPlain(s string, i int) int {
	f := l.top()
	c := s[i]
	switch {
	case c == '\\' && i+1 < len(s):
		f.cur.WriteByte(s[i+1])
		f.hasTok = true
		return i + 1
	case c == '\'' || c == '"':
		f.quote = c
		f.hasTok = true
	case c == '`':
		if l.isGo {
			f.quote = '`'
			f.hasTok = true
		} else if l.md || !f.hasConfig {
			l.flush()
			f.tokens = nil
			f.hasConfig = false
		} else {
			l.bad = true
			return len(s)
		}
	case c == '$' && i+1 < len(s) && s[i+1] == '(':
		l.flush()
		l.stack = append(l.stack, hpFrame{sub: true})
		return i + 1
	case c == '(':
		l.flush()
		l.stack = append(l.stack, hpFrame{})
	case c == ')':
		l.popSub()
	case c == ';' || c == '|' || c == '&':
		l.flush()
		l.top().tokens = nil
		l.top().hasConfig = false
	case c == ' ' || c == '\t' || c == ',':
		l.flush()
	default:
		f.cur.WriteByte(c)
		f.hasTok = true
	}
	return i
}

// hpReadTokens splits s into shell/Go argument tokens respecting quotes.
// Each step returns the last byte it used; the loop index comes from
// range and next is only compared, so no operator mutation in a step
// can stall the loop (L-036).
func hpReadTokens(s string, md, isGo bool) ([]string, bool) {
	l := hpLexer{stack: []hpFrame{{}}, md: md, isGo: isGo}
	next := 0
	for i := range len(s) {
		if i < next {
			continue
		}
		if l.top().quote != 0 {
			next = l.stepQuoted(s, i) + 1
		} else {
			next = l.stepPlain(s, i) + 1
		}
	}
	l.flush()
	if l.bad || l.top().quote != 0 {
		return nil, false
	}
	for i := range len(l.stack) - 1 {
		if l.stack[i].hasConfig {
			return nil, false
		}
	}
	return l.stack[len(l.stack)-1].tokens, true
}

func hpValuePrefix(tok string) bool {
	for _, p := range hooksPathValuePrefixes {
		if strings.HasPrefix(tok, p) {
			return true
		}
	}
	return false
}

// hpValidReadFlags checks that every token after "config" up to the
// key is an allowed read/unset/list mode or flag, with at least one.
func hpValidReadFlags(args []string) bool {
	read, skip := false, false
	for i, a := range args {
		if skip {
			skip = false
			continue
		}
		switch {
		case a == "--":
			return read && i == len(args)-1
		case hooksPathReadModes[a]:
			read = true
		case hooksPathBoolFlags[a], hpValuePrefix(a):
		case hooksPathValueFlags[a]:
			skip = true
		default:
			return false
		}
	}
	return read && !skip
}
