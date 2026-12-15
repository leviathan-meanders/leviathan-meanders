// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"regexp"
	"strings"
)

// This file holds the hook folder rule (ADR-0005, owner decision of
// 2026-12-10). Git runs the hooks in the folder that the core setting
// "hooksPath" names, so a file that sets it points Git away from the
// hook files Lefthook wrote, and every hook is off. Only
// scripts/hooks/install.sh may change it. Git reads the setting from
// "git config" at any scope, from "git -c" and "--config-env", from
// the GIT_CONFIG_KEY_<n> and GIT_CONFIG_PARAMETERS variables, and from
// a [core] section in any config or include file. Key names have no
// letter case.
//
// Example: a script line that runs git config with the setting and
// the value /dev/null is refused; git config --get with the setting
// passes. This file never writes the setting whole, so it passes its
// own rule: outside Markdown, every use but a plain read is refused.

// hooksPathOwner is the one file that may change the setting.
const hooksPathOwner = "scripts/hooks/install.sh"

// hooksPathKey is the setting in lower case. cat keeps the gate's own
// source from naming it whole, so this file passes its own rule.
var hooksPathKey = cat("core.", "hookspath")

var (
	hooksPathMsg = cat("only scripts/hooks/install.sh may set core.",
		"hooksPath")
	hooksPathFix = cat("remove it; read the value with git config ",
		"--get, and run scripts/hooks/install.sh to set up the hooks")
)

var (
	hpKey = regexp.MustCompile(regexp.QuoteMeta(hooksPathKey))
	// hpConfigWord finds the config command word, not --config-env,
	// GIT_CONFIG_KEY, .gitconfig, or .git/config.
	hpConfigWord = regexp.MustCompile(
		`(^|[^a-z0-9_./-])config([^a-z0-9_./-]|$)`)
	// hpDashC finds "-c" or "--config-env" right before the key.
	hpDashC = regexp.MustCompile(`(^|[^a-z0-9_-])(-c|--config-env)[\s,=]*$`)
	// hpEnvKey finds GIT_CONFIG_KEY_<n> set to the key: "=" in a
	// script, ":" in YAML, and "," in a setenv call.
	hpEnvKey = regexp.MustCompile(`git_config_key_[a-z0-9_${}]*\s*[=:,]\s*$`)
	// hpSection finds one section header [name] or [name "sub"].
	hpSection = regexp.MustCompile(
		`^\s*\[\s*([a-z0-9._-]*)\s*(?:(\])|"(?:\\.|[^"\\])*"\s*\])`)
	// hpCoreKey finds the hooksPath key at the start of a line in a
	// [core] section, with a value, continuation, or bare (true).
	hpCoreKey = regexp.MustCompile(`^\s*hookspath\s*($|[=;#\\])`)
)

// How a line uses the setting.
const (
	hpRead  = iota // a plain read, a list, or an unset
	hpSet          // surely sets it
	hpOther        // names it in a way the gate cannot read
)

// hasOddTrailingBackslash reports whether s ends with 1, 3, 5... "\".
// It counts with TrimRight, not a hand-moved index, so no operator
// mutation can make it loop forever (L-036).
func hasOddTrailingBackslash(s string) bool {
	n := len(s) - len(strings.TrimRight(s, "\\"))
	return n%2 == 1
}

// isHashComment reports whether a line begins with a # comment.
func isHashComment(s string) bool {
	return strings.HasPrefix(strings.TrimLeft(s, " \t"), "#")
}

// CheckHooksPath refuses a text file that sets the hook folder. Code,
// scripts, workflows, and configs may name the setting only in a plain
// read; Markdown may also name it in prose. scripts/hooks/install.sh
// and the rule documents are the exceptions.
func CheckHooksPath(e Entry, r *Report) {
	if e.Path == hooksPathOwner || IsRuleDoc(e.Path) {
		return
	}
	low := strings.ToLower(string(e.Content))
	plainAll, _ := stripQuotesWithMap(low)
	if !strings.Contains(plainAll, "hookspath") && !strings.Contains(
		strings.ReplaceAll(plainAll, "\n", ""), "hookspath") {
		return
	}
	md, isGo := IsDoc(e.Path), strings.HasSuffix(strings.ToLower(e.Path),
		".go")
	lines := strings.Split(low, "\n")
	next := 0
	for n := range lines {
		if n < next {
			continue
		}
		raw, last := joinShellLine(lines, n)
		start := n + 1
		next = last + 1
		plain, pos := stripQuotesWithMap(raw)
		if hooksPathLine(raw, plain, pos, md, isGo) {
			r.Fail(e.Path, start, hooksPathMsg, hooksPathFix)
			return
		}
	}
	if n := hooksPathSection(lines); n > 0 {
		r.Fail(e.Path, n, hooksPathMsg, hooksPathFix)
	}
}

// joinShellLine joins lines[i] with the lines its odd trailing "\"
// continues, as a shell does, unless it is a # comment. It returns
// the joined line and the index of the last line it used. The loop
// ranges over a finite slice, so it always ends (L-036).
func joinShellLine(lines []string, i int) (string, int) {
	raw, last := lines[i], i
	for _, nl := range lines[i+1:] {
		if isHashComment(raw) || !hasOddTrailingBackslash(raw) {
			break
		}
		raw = strings.TrimSuffix(raw, "\\") + nl
		last++
	}
	return raw, last
}

// joinConfigLine strips Git config comments from lines[i] and joins
// the lines its odd trailing "\" continues, carrying quote state. It
// returns the joined line and the index of the last line it used.
func joinConfigLine(lines []string, i int) (string, int) {
	line, inQ := stripConfigComment(lines[i], false)
	last := i
	for _, nl := range lines[i+1:] {
		if !hasOddTrailingBackslash(line) {
			break
		}
		next, nextQ := stripConfigComment(nl, inQ)
		line = strings.TrimSuffix(line, "\\") + next
		inQ = nextQ
		last++
	}
	return line, last
}

// stripQuotesWithMap drops quotes and backslashes so a key split by
// quotes reads whole, and maps each plain byte back to low.
func stripQuotesWithMap(low string) (string, []int) {
	var b strings.Builder
	b.Grow(len(low))
	pos := make([]int, 0, len(low))
	for i := range len(low) {
		c := low[i]
		if c == '"' || c == '\'' || c == '\\' {
			continue
		}
		b.WriteByte(c)
		pos = append(pos, i)
	}
	return b.String(), pos
}

// hooksPathLine reports a line, in lower case and with no quotes, that
// sets the setting. In Markdown only a sure set counts; elsewhere
// every use but a plain read counts, so a key kept in a variable is
// refused too.
func hooksPathLine(raw, plain string, pos []int, md, isGo bool) bool {
	for _, loc := range hpKey.FindAllStringIndex(plain, -1) {
		switch hooksPathUse(raw, plain, pos, loc, md, isGo) {
		case hpSet:
			return true
		case hpOther:
			if !md {
				return true
			}
		}
	}
	return false
}

// hooksPathUse tells how the key at plain[loc[0]:loc[1]] is used.
// Only a quote-aware whitelist check returns hpRead.
func hooksPathUse(raw, plain string, pos, loc []int, md, isGo bool) int {
	before := plain[:loc[0]]
	if hpDashC.MatchString(before) || hpEnvKey.MatchString(before) ||
		strings.Contains(plain, "git_config_parameters") {
		return hpSet
	}
	seg := lastHooksPathSeg(before)
	if !hpConfigWord.MatchString(seg) {
		return hpOther
	}
	if isStrictHooksPathRead(raw, pos, loc, md, isGo) {
		return hpRead
	}
	return hpSet
}

// lastHooksPathSeg returns the slice of before after the last shell
// command separator, subshell marker $(, or closing call paren ).
func lastHooksPathSeg(before string) string {
	cut := strings.LastIndexAny(before, ";|&)") + 1
	if sub := strings.LastIndex(before, "$("); sub >= 0 && sub+2 > cut {
		cut = sub + 2
	}
	return before[cut:]
}

// stripConfigComment removes a trailing # or ; comment outside double
// quotes, carrying quote state across backslash-continued lines.
// The index comes from range and an escaped byte is skipped by a flag,
// so no operator mutation can stall the loop (L-036).
func stripConfigComment(line string, inQ bool) (string, bool) {
	skip := false
	for i := range len(line) {
		if skip {
			skip = false
			continue
		}
		c := line[i]
		if inQ && c == '\\' && i+1 < len(line) {
			skip = true
			continue
		}
		if c == '"' {
			inQ = !inQ
			continue
		}
		if !inQ && (c == '#' || c == ';') {
			return line[:i], false
		}
	}
	return line, inQ
}

// hooksPathSection returns the 1-based line that sets hooksPath inside
// a [core] section of a Git config or include file, or 0. Git also
// reads chained headers, keys on the header line, or odd-\ wraps.
// Each header match is at least "[]", so the header loop always
// shrinks rest and ends.
func hooksPathSection(lines []string) int {
	inCore, next := false, 0
	for n := range lines {
		if n < next {
			continue
		}
		line, last := joinConfigLine(lines, n)
		start := n + 1
		next = last + 1
		rest := line
		for m := hpSection.FindStringSubmatchIndex(rest); m != nil; m =
			hpSection.FindStringSubmatchIndex(rest) {
			inCore = rest[m[2]:m[3]] == "core" && m[4] >= 0
			rest = rest[m[1]:]
		}
		if inCore && hpCoreKey.MatchString(rest) {
			return start
		}
	}
	return 0
}
