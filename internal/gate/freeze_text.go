// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"regexp"
	"strconv"
	"strings"
)

// strictRefPat matches GitHub's real auto-close issue references:
// #N (no leading zero), owner/repo#N, or https://github.com/o/r/issues/N.
var strictRefPat = cat(
	`(?:(?:https://github\.com/([A-Za-z0-9_.-]+/`,
	`[A-Za-z0-9_.-]+)/issues/|([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#|`,
	`#)([1-9][0-9]{0,8})\b)`)

// refPat matches broader issue references (including http:// and
// leading zeros) so held-issue protection stays conservative.
var refPat = cat(
	`(?:(?:https?://github\.com/([A-Za-z0-9_.-]+/`,
	`[A-Za-z0-9_.-]+)/issues/|([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#|`,
	`#)([0-9]{1,9})\b)`)

// strictClosingRE matches GitHub's real closing syntax: one closing
// keyword directly before one issue reference.
var strictClosingRE = regexp.MustCompile(cat(
	`(?i)\b(?:close[sd]?|fix(?:es|ed)?|resolve[sd]?):?[ \t]+`,
	strictRefPat))

// broadClosingRE also catches comma-separated lists after a closing
// keyword, used conservatively to forbid closing a held issue.
var broadClosingRE = regexp.MustCompile(cat(
	`(?i)\b(?:close[sd]?|fix(?:es|ed)?|resolve[sd]?):?\s+`,
	refPat, `(?:\s*,\s*`, refPat, `)*`))

// singleRefRE extracts every issue reference inside a broad clause.
var singleRefRE = regexp.MustCompile(cat(`(?i)`, refPat))

// cutScissors drops a Git scissors line and everything after it.
func cutScissors(message, prefix string) string {
	cut := prefix + " ------------------------ >8 ------------------------"
	var b strings.Builder
	for _, line := range strings.Split(message, "\n") {
		trim := strings.TrimRight(line, " \t\r")
		if trim == cut || strings.HasPrefix(trim, cut+" ") {
			break
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

// extractRefNum returns the issue number if the matched ref targets
// this repository (or has no explicit repo qualifier).
func extractRefNum(m []string, repo string) (int, bool) {
	qual := m[1]
	if qual == "" {
		qual = m[2]
	}
	if qual != "" && repo != "" && !strings.EqualFold(qual, repo) {
		return 0, false
	}
	n, err := strconv.Atoi(m[3])
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// closingNumbers returns the issue numbers in the closing clauses.
func closingNumbers(message, repo string) []int {
	out := []int{}
	for _, m := range strictClosingRE.FindAllStringSubmatch(message, -1) {
		if n, ok := extractRefNum(m, repo); ok {
			out = append(out, n)
		}
	}
	return out
}

// broadClosingNumbers returns every issue number in a closing clause
// or list, scanning all lines so a held issue cannot be auto-closed.
func broadClosingNumbers(message, repo string) []int {
	out := []int{}
	for _, clause := range broadClosingRE.FindAllString(message, -1) {
		for _, m := range singleRefRE.FindAllStringSubmatch(clause, -1) {
			if n, ok := extractRefNum(m, repo); ok {
				out = append(out, n)
			}
		}
	}
	return out
}
