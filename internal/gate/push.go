// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// VerifyPush checks every commit in every ref supplied by pre-push.
func VerifyPush(root string, r io.Reader) error {
	m, err := loadDeny(root)
	if err != nil {
		return err
	}
	sc := bufio.NewScanner(r)
	seen := false
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		if err := verifyPushLine(root, sc.Text(), m); err != nil {
			return err
		}
		seen = true
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if !seen {
		return fmt.Errorf("no refs were supplied")
	}
	return nil
}

func verifyPushLine(root, line string, m *denyMatcher) error {
	f := strings.Fields(line)
	if len(f) < 4 {
		return fmt.Errorf("bad pre-push input")
	}
	localRef, localSHA := f[0], f[1]
	remoteRef, remoteSHA := f[2], f[3]
	if !isObjectID(localSHA) || !isObjectID(remoteSHA) {
		return fmt.Errorf("bad pre-push input")
	}
	if localRef != "refs/heads/main" &&
		!strings.HasPrefix(localRef, "refs/tags/") {
		return fmt.Errorf("only main and tags may be pushed")
	}
	if remoteRef != localRef {
		return fmt.Errorf("the remote ref must match the local ref")
	}
	if allZero(localSHA) {
		return fmt.Errorf("branch and tag deletion is not allowed")
	}
	if err := scanMessage("a ref name", localRef, m); err != nil {
		return err
	}
	if g, err := graftsWithin(root, gitTimeout); err != nil {
		return err
	} else if g {
		return fmt.Errorf("a grafts or shallow file can change which " +
			"commits are checked; remove it before you push")
	}
	if strings.HasPrefix(localRef, "refs/tags/") {
		return verifyTag(root, localRef, localSHA, remoteSHA, m)
	}
	return verifyRange(root, localSHA, remoteSHA, m)
}

func verifyTag(root, ref, sha, remoteSHA string,
	m *denyMatcher) error {
	if remoteSHA != "" && !allZero(remoteSHA) && remoteSHA != sha {
		return fmt.Errorf("tag moves are not allowed")
	}
	if err := scanTagChain(root, sha, m); err != nil {
		return err
	}
	commit, err := peeled(root, sha)
	if err != nil {
		return err
	}
	if err := verifyTaggedRange(root, commit, m); err != nil {
		return err
	}
	main := localMain(root)
	origin := originMain(root)
	if main == "" {
		main = origin
	}
	if main == "" {
		return fmt.Errorf("cannot verify the tag is on main")
	}
	ok, err := isAncestor(root, commit, main)
	if err != nil {
		return err
	}
	if !ok && origin != "" {
		ok, err = isAncestor(root, commit, origin)
		if err != nil {
			return err
		}
	}
	if !ok {
		return fmt.Errorf("the tag is not on main")
	}
	return nil
}

func verifyTaggedRange(root, commit string, m *denyMatcher) error {
	b := receiptBaseline(root)
	if b == "" {
		return fmt.Errorf("the receipt baseline is missing")
	}
	if commit == b {
		return nil
	}
	old, err := isAncestor(root, commit, b)
	if err != nil {
		return err
	}
	if old {
		return nil
	}
	return verifyRange(root, commit, "", m)
}

func scanTagChain(root, sha string, m *denyMatcher) error {
	cur := sha
	for i := 0; i < 16; i++ {
		kind, err := git(root, "cat-file", "-t", cur)
		if err != nil {
			return err
		}
		if strings.TrimSpace(kind) != "tag" {
			return nil
		}
		if err := scanTag(root, cur, m); err != nil {
			return err
		}
		body, err := gitCapped(root, maxPushScan, "cat-file", "-p",
			cur)
		if err != nil {
			return err
		}
		next := ""
		for _, line := range strings.Split(body, "\n") {
			if strings.HasPrefix(line, "object ") {
				next = strings.TrimSpace(
					strings.TrimPrefix(line, "object "))
				break
			}
		}
		if next == "" {
			return fmt.Errorf("the tag object is malformed")
		}
		cur = next
	}
	return fmt.Errorf("the tag chain is too deep")
}

func verifyRange(root, localSHA, remoteSHA string,
	m *denyMatcher) error {
	args := []string{"rev-list", localSHA}
	if remoteSHA != "" && !allZero(remoteSHA) {
		ok, err := isAncestor(root, remoteSHA, localSHA)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("force-push is not allowed")
		}
		args = []string{"rev-list", remoteSHA + ".." + localSHA}
	}
	b := receiptBaseline(root)
	if b == "" && (remoteSHA == "" || allZero(remoteSHA)) {
		return fmt.Errorf("the receipt baseline is missing")
	}
	if b != "" {
		args = append(args, "--not", b)
	}
	out, err := git(root, args...)
	if err != nil {
		return err
	}
	commits := strings.Fields(out)
	if len(commits) == 0 {
		if remoteSHA != "" && !allZero(remoteSHA) {
			return nil
		}
		return fmt.Errorf("no commits to verify")
	}
	for _, c := range commits {
		if err := scanCommit(root, c, m); err != nil {
			return err
		}
		if err := VerifyRef(root, c); err != nil {
			return fmt.Errorf("commit %.12s: %v", c, err)
		}
	}
	return nil
}

// maxPushScan bounds a pushed message or tag body.
var maxPushScan = MaxScanBytes

func scanCommit(root, sha string, m *denyMatcher) error {
	msg, err := gitCapped(root, maxPushScan, "log", "-1",
		"--format=%B", sha)
	if err != nil {
		return err
	}
	return scanMessage("a commit message", msg, m)
}

func scanTag(root, ref string, m *denyMatcher) error {
	kind, err := git(root, "cat-file", "-t", ref)
	if err != nil {
		return err
	}
	if strings.TrimSpace(kind) != "tag" {
		return nil
	}
	body, err := gitCapped(root, maxPushScan, "cat-file", "-p", ref)
	if err != nil {
		return err
	}
	// The object ID and tagger lines are header metadata, and a random
	// object ID can look like a token. Scan the tag name and the full
	// message, including message lines that start with "object" or
	// "tagger".
	head, msg, _ := strings.Cut(body, "\n\n")
	var lines []string
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(line, "object ") ||
			strings.HasPrefix(line, "tagger ") {
			continue
		}
		lines = append(lines, line)
	}
	lines = append(lines, msg)
	return scanMessage("a tag message", strings.Join(lines, "\n"), m)
}

func scanMessage(what, body string, m *denyMatcher) error {
	if m != nil && m.match(body) {
		return fmt.Errorf("%s matches the private deny-list", what)
	}
	if secretText(body) {
		return fmt.Errorf("%s contains a possible secret", what)
	}
	return nil
}

func peeled(root, ref string) (string, error) {
	out, err := git(root, "rev-parse", ref+"^{commit}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func isAncestor(root, a, b string) (bool, error) {
	return gitQuiet(root, "merge-base", "--is-ancestor", a, b)
}

func originMain(root string) string {
	out, err := git(root, "rev-parse", "--verify",
		"refs/remotes/origin/main")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func localMain(root string) string {
	out, err := git(root, "rev-parse", "--verify",
		"refs/heads/main")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func allZero(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r != '0' {
			return false
		}
	}
	return true
}

func receiptBaseline(root string) string {
	p := filepath.Join(vaultPath(root), "policy",
		"receipt-baseline.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// isObjectID reports a full lowercase hex object ID: 40 characters
// for SHA-1 or 64 for SHA-256. Anything else never reaches git.
func isObjectID(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
