// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// ccSubject is a Conventional Commits subject: a known type, an
// optional lowercase scope, an optional "!", a colon, one space, and
// text (rulebook section 13; spec 00 REQ-00-147).
var ccSubject = regexp.MustCompile(strings.Join([]string{
	`^(feat|fix|docs|style|refactor|`,
	`perf|test|build|ci|chore|revert)(\([a-z0-9._/-]+\))?!?: \S`}, ""))

// signOff is a Signed-off-by trailer with a name and an address.
var signOff = regexp.MustCompile(`(?m)^Signed-off-by: \S.* <[^<>\s]+>$`)

// maxSubject is the longest subject, in characters.
const maxSubject = 72

// CheckCommitMessageFile reads a commit message file and checks it
// (TC-249, E-163).
func CheckCommitMessageFile(path string) error {
	text, err := readMessage(path)
	if err != nil {
		return err
	}
	return CheckCommitMessage(text)
}

// CheckCommitMessage refuses a message whose subject is not a
// Conventional Commits subject of at most 72 characters, or that has
// no Signed-off-by trailer (git commit -s adds it). Comment lines
// (starting with #) after the subject are ignored, as the editor's
// strip cleanup drops them. A message whose first non-blank line is a
// comment is refused: with git commit -m, Git's whitespace cleanup
// keeps that line, so it would become the real subject. Example:
// "fix(gate): name Git timeouts" with a sign-off passes; "Update
// files" and "#Update stuff" followed by "fix: x" are refused.
func CheckCommitMessage(text string) error {
	var lines []string
	first := ""
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if first == "" && strings.TrimSpace(l) != "" {
			first = l
		}
		if !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	subject := ""
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			subject = l
			break
		}
	}
	switch {
	case subject == "":
		return fmt.Errorf("the commit message is empty")
	case strings.HasPrefix(first, "#"):
		return fmt.Errorf("the first line starts with #; Git may keep " +
			"it as the subject, so start with type(scope): text")
	case !ccSubject.MatchString(subject):
		return fmt.Errorf("the subject is not a Conventional Commits " +
			"subject (type(scope): text)")
	case utf8.RuneCountInString(subject) > maxSubject:
		return fmt.Errorf("the subject has %d characters; the limit "+
			"is %d", utf8.RuneCountInString(subject), maxSubject)
	case !signOff.MatchString(strings.Join(lines, "\n")):
		return fmt.Errorf("the Signed-off-by line is missing; " +
			"commit with git commit -s")
	}
	return nil
}
