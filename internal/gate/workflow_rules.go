// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"regexp"
	"strings"
	"unicode"
)

var writeScopeRE = regexp.MustCompile(
	cat(`(?i)["']?([a-z-]+)["']?\s*:\s*`,
		`(?:[&!][^\s]*\s*)?["']?write["']?`))
var readScopeRE = regexp.MustCompile(
	cat(`(?i)["']?contents["']?\s*:\s*`,
		`(?:[&!][^\s]*\s*)?["']?read["']?`))

var exprRE = regexp.MustCompile(`\$\{\{[^}]*\}\}`)

// workflowSpacesOK rejects Unicode spaces and line separators that a
// YAML parser may read differently from this line scanner.
func workflowSpacesOK(body string) bool {
	for _, r := range body {
		if r > ' ' && unicode.IsSpace(r) {
			return false
		}
	}
	return !strings.ContainsAny(body, "\u0085\u2028\u2029")
}

func workflowOK(body string) bool {
	if !workflowSpacesOK(body) {
		return false
	}
	hasPR := false
	perms := workflowPerms{indent: -1}
	runs := runsState{}
	blockIndent := -1
	var blockSecret strings.Builder
	for _, line := range strings.Split(body, "\n") {
		raw := strings.TrimSuffix(line, "\r")
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if blockIndent >= 0 && indent > blockIndent {
			blockSecret.WriteString(compactYAML(
				strings.ToLower(strings.TrimSpace(raw))))
			continue
		}
		if blockIndent >= 0 {
			if blockHasSecret(blockSecret.String()) {
				return false
			}
			blockSecret.Reset()
		}
		blockIndent = -1
		code := stripYAMLComment(raw)
		trim := strings.TrimSpace(code)
		if trim == "" {
			continue
		}
		low := strings.ToLower(trim)
		if workflowLineBad(low) {
			return false
		}
		if perms.blockScalar(indent, low) {
			return false
		}
		if blockHeader(low) {
			blockIndent = indent
		}
		if strings.Contains(low, "pull_request") {
			hasPR = true
		}
		perms.visit(low, indent)
		if !runs.visit(low, indent) {
			return false
		}
		if !pinnedUse(code) {
			return false
		}
	}
	if blockIndent >= 0 && blockHasSecret(blockSecret.String()) {
		return false
	}
	if !perms.hasPerm || !perms.hasRead || perms.bad {
		return false
	}
	return prWritesOK(hasPR, perms.writes)
}

func prWritesOK(hasPR bool, writes []string) bool {
	if !hasPR {
		return true
	}
	for _, w := range writes {
		if w != "security-events" {
			return false
		}
	}
	return true
}

func quotedKey(low string) bool {
	t := strings.TrimSpace(low)
	t = strings.TrimPrefix(t, "-")
	t = strings.TrimSpace(t)
	if t == "" || (t[0] != '"' && t[0] != '\'') {
		return false
	}
	end := strings.IndexByte(t[1:], t[0])
	if end < 0 {
		return false
	}
	rest := strings.TrimSpace(t[2+end:])
	return strings.HasPrefix(rest, ":")
}

func flowStyle(low string) bool {
	t := exprRE.ReplaceAllString(low, "")
	return strings.ContainsAny(t, "{}[]")
}

type workflowPerms struct {
	indent  int
	top     bool
	bad     bool
	hasPerm bool
	hasRead bool
	writes  []string
}

func (p *workflowPerms) blockScalar(indent int, low string) bool {
	return p.indent >= 0 && indent > p.indent && blockHeader(low)
}

func (p *workflowPerms) visit(low string, indent int) {
	if p.indent >= 0 && indent <= p.indent {
		p.indent = -1
		p.top = false
	}
	if _, ok := yamlValue(low, "permissions"); ok {
		p.top = indent == 0
		p.hasPerm = p.hasPerm || p.top
		p.indent = indent
		return
	}
	// The block above reset p.indent for a line at or left of it, so a
	// line seen here is inside the permissions block.
	if p.indent >= 0 {
		if strings.HasSuffix(strings.TrimSpace(low), ":") {
			p.bad = true
		}
		p.hasRead = p.hasRead ||
			(p.top && readScopeRE.MatchString(low))
		p.writes = appendWrites(p.writes, low)
	}
}

func pinnedUse(code string) bool {
	v, ok := usesValue(code)
	if !ok {
		return true
	}
	at := strings.LastIndex(v, "@")
	return at >= 0 && isHexSHA(v[at+1:])
}

func workflowLineBad(low string) bool {
	if strings.HasSuffix(strings.TrimSpace(low), "\\") ||
		oddDoubleQuotes(low) {
		return true
	}
	return yamlPrefix(low) || strings.Contains(low, "\\") ||
		blockedBlockKey(low) || quotedKey(low) ||
		flowStyle(low) || matrixGroup(low) || workflowBanned(low)
}

func matrixGroup(low string) bool {
	t := strings.TrimSpace(low)
	if !strings.HasPrefix(t, "-") {
		return false
	}
	t = strings.TrimSpace(t[1:])
	return strings.HasPrefix(t, "group:") ||
		strings.HasPrefix(t, "labels:")
}

func compactYAML(low string) string {
	return strings.NewReplacer(" ", "", "\t", "",
		`"`, "", "'", "").Replace(low)
}

func blockHasSecret(s string) bool {
	return strings.Contains(s, "secrets.") ||
		strings.Contains(s, "secrets[") ||
		strings.Contains(s, "secrets)")
}

func oddDoubleQuotes(low string) bool {
	n := 0
	esc := false
	for i := 0; i < len(low); i++ {
		c := low[i]
		if esc {
			esc = false
			continue
		}
		if c == '\\' {
			esc = true
			continue
		}
		if c == '"' {
			n++
		}
	}
	return n%2 == 1
}

func yamlPrefix(low string) bool {
	t := strings.TrimSpace(low)
	t = strings.TrimPrefix(t, "-")
	t = strings.TrimSpace(t)
	if t == "" {
		return false
	}
	switch t[0] {
	case '&', '*', '!', '?':
		return true
	}
	return false
}

func blockedBlockKey(low string) bool {
	if !blockHeader(low) {
		return false
	}
	for _, key := range []string{"on", "runs-on", "permissions"} {
		if _, ok := yamlValue(low, key); ok {
			return true
		}
	}
	return false
}

func yamlValue(line, key string) (string, bool) {
	t := strings.TrimSpace(line)
	if strings.HasPrefix(t, "-") {
		t = strings.TrimSpace(t[1:])
	}
	if !strings.HasPrefix(strings.ToLower(t), key) {
		return "", false
	}
	t = strings.TrimSpace(t[len(key):])
	if !strings.HasPrefix(t, ":") {
		return "", false
	}
	return strings.TrimSpace(t[1:]), true
}

func blockHeader(low string) bool {
	at := strings.LastIndex(low, ":")
	if at < 0 {
		return false
	}
	v := strings.TrimSpace(low[at+1:])
	if v == "" || (v[0] != '|' && v[0] != '>') {
		return false
	}
	chomp := false
	digit := false
	for i := 1; i < len(v); i++ {
		c := v[i]
		switch {
		case c == '+' || c == '-':
			if chomp {
				return false
			}
			chomp = true
		case c >= '1' && c <= '9':
			if digit || chomp {
				return false
			}
			digit = true
		default:
			return false
		}
	}
	return true
}

type runsState struct{}

func (r *runsState) visit(low string, indent int) bool {
	if rest, ok := yamlValue(low, "runs-on"); ok {
		compact := strings.NewReplacer(" ", "", "\t", "",
			`"`, "", "'", "").Replace(rest)
		if strings.Contains(compact, "group:") ||
			strings.Contains(compact, "labels:") {
			return false
		}
		if rest == "" || strings.HasPrefix(rest, "{") ||
			strings.HasPrefix(rest, "&") ||
			strings.HasPrefix(rest, "!") {
			return false
		}
	}
	return true
}

func appendWrites(dst []string, line string) []string {
	for _, m := range writeScopeRE.FindAllStringSubmatch(line, -1) {
		dst = append(dst, m[1])
	}
	return dst
}

func workflowBanned(low string) bool {
	compact := compactYAML(low)
	return strings.Contains(low, "pull_request_target") ||
		strings.Contains(low, "workflow_run") ||
		strings.Contains(low, "issue_comment") ||
		strings.Contains(low, "self-hosted") ||
		strings.Contains(compact, "secrets:inherit") ||
		strings.Contains(compact, "secrets.") ||
		strings.Contains(compact, "secrets[") ||
		strings.Contains(compact, "secrets)") ||
		strings.Contains(compact, "container:") ||
		strings.Contains(compact, "services:") ||
		strings.Contains(compact, "write-all") ||
		strings.Contains(compact, "{uses:") ||
		strings.Contains(compact, ",uses:") ||
		strings.Contains(compact, ":!!") ||
		strings.Contains(compact, ":!") ||
		strings.Contains(compact, ":&") ||
		strings.Contains(compact, ":*")
}

func stripYAMLComment(line string) string {
	var single, double bool
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '\'' && !double {
			single = !single
			continue
		}
		if c == '"' && !single {
			double = !double
			continue
		}
		if c == '#' && !single && !double {
			if i == 0 || line[i-1] == ' ' || line[i-1] == '\t' {
				return line[:i]
			}
		}
	}
	return line
}

func usesValue(line string) (string, bool) {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "-")
	t = strings.TrimSpace(t)
	if strings.HasPrefix(t, `"uses"`) || strings.HasPrefix(t, `'uses'`) {
		return "", true
	}
	if !strings.HasPrefix(t, "uses") {
		return "", false
	}
	rest := strings.TrimSpace(t[4:])
	if !strings.HasPrefix(rest, ":") {
		return "", false
	}
	v := strings.TrimSpace(rest[1:])
	return strings.Trim(v, `"'`), true
}

func isHexSHA(s string) bool {
	if len(s) != 40 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') ||
			(c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
