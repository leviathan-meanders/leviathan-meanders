// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"fmt"
	"strings"
)

var lefthookBannedKeys = wordSet("skip only extends remotes")

func checkLefthookConfig(p, body string, r *Report) {
	switch extOf(p) {
	case "toml":
		checkLefthookTOML(p, body, r)
	case "json":
		checkLefthookJSON(p, body, r)
	default:
		checkLefthookYAML(p, body, r)
	}
}

func checkLefthookYAML(p, body string, r *Report) {
	for n, raw := range strings.Split(body, "\n") {
		code := stripYAMLComment(strings.TrimSuffix(raw, "\r"))
		if strings.TrimSpace(code) == "" {
			continue
		}
		if hasUnquotedAny(code, "{}[]") || hasYAMLAnchorOrAlias(code) {
			r.Fail(p, n+1, "lefthook flow/anchor banned (REQ-00-093)", "block")
			return
		}
		for k := range lefthookBannedKeys {
			if _, ok := yamlKeyValue(code, k); ok {
				r.Fail(p, n+1, "lefthook "+k+" banned (REQ-00-093)", "rm "+k)
				return
			}
		}
	}
}

func checkLefthookTOML(p, body string, r *Report) {
	stmts, bad := tomlStatements(body)
	if bad.Line > 0 {
		r.Fail(p, bad.Line, bad.Rule, bad.Fix)
		return
	}
	for _, st := range stmts {
		if hdr, ok := tomlHeader(st.text); ok {
			if k := firstBannedTOMLPart(hdr); k != "" {
				r.Fail(p, st.line, fmt.Sprintf("lefthook %q banned "+
					"(REQ-00-093)", k), "remove "+k)
				return
			}
		} else if !checkTOMLStmt(p, st, r) {
			return
		}
	}
}

func checkTOMLStmt(p string, st tomlStatement, r *Report) bool {
	eq := indexOutsideQuotes(st.text, '=')
	if eq < 0 {
		r.Fail(p, st.line, "invalid TOML in lefthook (REQ-00-093)", "fix")
		return false
	}
	parts := tomlKey(st.text[:eq])
	if k := firstBannedTOMLPart(parts); len(parts) == 0 || k != "" {
		r.Fail(p, st.line, "lefthook key "+k+" banned (REQ-00-093)", "rm")
		return false
	}
	val := st.text[eq+1:]
	if k := bannedInlineTOMLKey(val); k != "" {
		r.Fail(p, st.line, "lefthook "+k+" banned (REQ-00-093)", "rm "+k)
		return false
	}
	tp := &tomlPath{}
	if !(&leafWalker{src: val, path: tp, onLeaf: func(tomlLeaf) string {
		if k := firstBannedTOMLPart(tp.low); k != "" {
			return "lefthook " + k + " banned (REQ-00-093)"
		}
		return ""
	}}).walk() {
		r.Fail(p, st.line, "banned/invalid lefthook TOML (REQ-00-093)", "fix")
		return false
	}
	return true
}

func firstBannedTOMLPart(parts []string) string {
	for _, part := range parts {
		if low := strings.ToLower(part); lefthookBannedKeys[low] {
			return low
		}
	}
	return ""
}

func bannedInlineTOMLKey(val string) string {
	hit, start := "", 0
	scanUnquoted(val, true, true, func(i int, c byte) (int, bool) {
		switch c {
		case '{', '}', '[', ']', ',':
			start = i + 1
		case '=':
			if k := firstBannedTOMLPart(tomlKey(val[start:i])); k != "" {
				hit = k
				return 0, true
			}
			start = i + 1
		}
		return 0, false
	})
	return hit
}

func checkLefthookJSON(p, body string, r *Report) {
	var doc any
	if err := json.Unmarshal([]byte(body), &doc); err != nil {
		r.Fail(p, 1, "invalid JSON in lefthook (REQ-00-093)", "fix JSON")
		return
	}
	for queue := []any{doc}; len(queue) > 0; queue = queue[1:] {
		switch v := queue[0].(type) {
		case map[string]any:
			for k, sub := range v {
				if low := strings.ToLower(k); lefthookBannedKeys[low] {
					r.Fail(p, 1, "lefthook "+low+" banned (REQ-00-093)", "rm")
					return
				}
				queue = append(queue, sub)
			}
		case []any:
			queue = append(queue, v...)
		}
	}
}

func checkBuck2LocalOnly(p, body string, r *Report) {
	for n, raw := range strings.Split(body, "\n") {
		low := strings.ToLower(stripYAMLComment(strings.TrimSuffix(raw, "\r")))
		for _, kw := range buck2RemoteIdents {
			if hasBounded(low, kw, isNameByte) {
				r.Fail(p, n+1, "Buck2 "+kw+" banned (REQ-00-089)", "rm "+kw)
				return
			}
		}
	}
}

const grRelMsg = "release must disable: true (ADR-0006)"
const grBldMsg = "builds need builder: prebuilt (ADR-0006)"

type grState struct {
	sawRel, inRel, relOff, inBld, curPre, sawPre bool
	relInd, relChildInd, relLine                 int
	bInd, bLine, bItem, bKeyInd, bCt             int
}

func checkGoReleaserConfig(p, body string, r *Report) {
	// stepLine sets every index when it opens its block, before a read.
	st := grState{}
	banned := strings.Fields("dockers docker_manifests kos snapcrafts " +
		"publishers announce blobs")
	for n, raw := range strings.Split(body, "\n") {
		code := stripYAMLComment(strings.TrimSuffix(raw, "\r"))
		trim := strings.TrimSpace(code)
		if trim == "" {
			continue
		}
		if hasUnquotedAny(code, "{}[]") || hasYAMLAnchorOrAlias(code) {
			r.Fail(p, n+1, "GoReleaser flow/anchor banned (ADR-0006)", "block")
			return
		}
		ind := len(code) - len(strings.TrimLeft(code, " \t"))
		item := trim == "-" || strings.HasPrefix(trim, "- ") ||
			strings.HasPrefix(trim, "-\t")
		if !st.close(p, ind, item, r) {
			return
		}
		for _, k := range banned {
			if _, ok := yamlKeyValue(trim, k); ok {
				r.Fail(p, n+1, "GoReleaser "+k+" banned (ADR-0006)", "rm "+k)
				return
			}
		}
		if !st.stepLine(p, n+1, code, ind, trim, item, r) {
			return
		}
	}
	if st.close(p, -1, false, r) && (!st.sawRel || !st.relOff) {
		r.Fail(p, max(st.relLine, 1), grRelMsg, "set release: disable: true")
	}
}

func (st *grState) stepLine(p string, line int, code string, ind int,
	trim string, item bool, r *Report) bool {
	if _, ok := yamlKeyValue(trim, "release"); ok && ind == 0 && !item {
		if st.sawRel {
			r.Fail(p, line, "duplicate release block (ADR-0006)", "keep one")
			return false
		}
		st.sawRel, st.inRel, st.relInd, st.relLine = true, true, ind, line
		st.relChildInd, st.relOff = -1, false
		return true
	}
	if st.inRel {
		if st.relChildInd < 0 && item {
			r.Fail(p, line, grRelMsg, "disable")
			return false
		}
		if st.relChildInd < 0 {
			st.relChildInd = ind
		}
		if v, ok := yamlKeyValue(trim, "disable"); ok &&
			ind == st.relChildInd && !item {
			st.relOff = strings.ToLower(unquoteYAML(v)) == "true"
		}
		return true
	}
	if _, ok := yamlKeyValue(trim, "builds"); ok && ind == 0 && !item {
		st.inBld, st.bInd, st.bLine = true, ind, line
		st.bItem, st.bKeyInd, st.bCt = -1, -1, 0
		st.curPre, st.sawPre = false, false
		return true
	}
	return !st.inBld || st.stepBuild(p, code, ind, trim, item, r)
}

func (st *grState) stepBuild(p, code string, ind int, trim string, item bool,
	r *Report) bool {
	if item && (ind == st.bItem || st.bItem < 0) {
		if st.bItem < 0 {
			st.bItem = ind
		}
		if st.bCt > 0 && !st.curPre {
			r.Fail(p, st.bLine, grBldMsg, "set builder: prebuilt")
			return false
		}
		st.bCt, st.curPre, st.bKeyInd = st.bCt+1, false, -1
		if trim != "-" {
			st.bKeyInd = ind + len(trim) - len(strings.TrimLeft(trim[1:], " \t"))
		}
	} else if !item && st.bCt > 0 && st.bKeyInd < 0 && ind > st.bItem {
		st.bKeyInd = ind
	}
	onKey := (item && ind == st.bItem) ||
		(!item && st.bKeyInd >= 0 && ind == st.bKeyInd)
	if v, ok := yamlKeyValue(trim, "builder"); onKey && ok {
		st.curPre = strings.ToLower(unquoteYAML(v)) == "prebuilt"
		st.sawPre = st.sawPre || st.curPre
	}
	return true
}

func (st *grState) close(p string, ind int, item bool, r *Report) bool {
	if st.inRel && ind <= st.relInd {
		if !st.relOff {
			r.Fail(p, st.relLine, grRelMsg, "set disable: true")
			return false
		}
		st.inRel = false
	}
	if st.inBld && (ind < st.bInd || (ind == st.bInd && !item)) {
		if (st.bCt > 0 && !st.curPre) || (st.bCt == 0 && !st.sawPre) {
			r.Fail(p, st.bLine, grBldMsg, "set builder: prebuilt")
			return false
		}
		st.inBld = false
	}
	return true
}

func yamlKeyValue(line, key string) (string, bool) {
	t := strings.TrimSpace(line)
	if t == "-" || strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "-\t") {
		t = strings.TrimSpace(t[1:])
	}
	low, n, rest := strings.ToLower(t), len(key), ""
	if strings.HasPrefix(low, key) {
		rest = low[n:]
	} else if len(low) >= n+2 && (low[0] == '\'' || low[0] == '"') &&
		low[1:1+n] == key && low[1+n] == low[0] {
		rest = low[n+2:]
	} else {
		return "", false
	}
	if rest = strings.TrimLeft(rest, " \t"); !strings.HasPrefix(rest, ":") ||
		strings.HasPrefix(rest, "::") {
		return "", false
	}
	return strings.TrimSpace(rest[1:]), true
}

func unquoteYAML(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
		return v[1 : len(v)-1]
	}
	return v
}

func scanUnquoted(code string, escDouble, triple bool,
	fn func(i int, c byte) (int, bool)) bool {
	next := 0
	for i := range len(code) {
		if i < next {
			continue
		}
		if code[i] == '\'' || code[i] == '"' {
			next = skipQuoted(code, i, escDouble, triple) + 1
		} else if adv, stop := fn(i, code[i]); stop {
			return true
		} else {
			next = i + max(adv, 0) + 1
		}
	}
	return false
}

func skipQuoted(s string, i int, escDouble, triple bool) int {
	q, esc := s[i], false
	tri := triple && i+2 < len(s) && s[i+1] == q && s[i+2] == q
	for k := range len(s) - i - 1 {
		switch j := i + 1 + k; {
		case esc || (tri && k < 2):
			esc = false
		case q == '"' && escDouble && s[j] == '\\':
			esc = true
		case s[j] == q && !tri:
			return j
		case tri && strings.HasPrefix(s[j:], s[i:i+3]):
			ex := s[j+3 : min(j+5, len(s))]
			return j + 2 + len(ex) - len(strings.TrimLeft(ex, s[i:i+1]))
		}
	}
	return len(s) - 1
}

func hasUnquotedAny(code, chars string) bool {
	return scanUnquoted(code, true, false, func(_ int, c byte) (int, bool) {
		return 0, strings.IndexByte(chars, c) >= 0
	})
}

func hasYAMLAnchorOrAlias(code string) bool {
	posOK, prev := true, -1
	return scanUnquoted(code, true, false, func(i int, c byte) (int, bool) {
		if i > prev+1 {
			posOK = false
		}
		prev = i
		switch {
		case c == ' ' || c == '\t':
		case (c == '&' || c == '*') && posOK:
			return 0, true
		case c == ':':
			posOK = true
		case c == '-' && posOK && (i+1 == len(code) ||
			strings.IndexByte(" \t&*", code[i+1]) >= 0):
		case c == '!' && posOK:
			prev = i + strings.IndexAny(code[i+1:]+" ", " \t")
			return prev - i, false
		default:
			posOK = false
		}
		return 0, false
	})
}

func wordSet(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

func hasBounded(s, tok string, isWord func(byte) bool) bool {
	next := 0
	for at := range len(s) {
		if end := at + len(tok); at >= next && strings.HasPrefix(s[at:], tok) {
			if (at == 0 || !isWord(s[at-1])) &&
				(end == len(s) || !isWord(s[end])) {
				return true
			}
			next = end
		}
	}
	return false
}

func isASCIILetter(c byte) bool { return c >= 'a' && c <= 'z' }

func hasGHDownload(norm string) bool {
	return hasBounded(norm, "gh", isNameByte) &&
		hasBounded(norm, "release", isNameByte) &&
		hasBounded(norm, "download", isNameByte)
}
