// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"errors"
	"regexp"
	"slices"
	"strings"
)

var (
	slugOtherRule = "the public repository slug may appear only in README.md"
	slugOtherFix  = "replace it with {OWNER}/{REPO} or a placeholder"
	slugReadRule  = cat("the public repository slug in README.md ",
		"must be inside a badge or link URL")
	slugReadFix = "replace prose slug with {OWNER}/{REPO}"
)

const slugSeg = `([^/\s?#&)\]"'<>]+)`

var badgeSlugREs = []*regexp.Regexp{
	regexp.MustCompile(cat(
		`(?i)https://(?:`,
		`img\.shields\.io/github/(?:`,
		`actions/workflow/status|v/release|v/tag|`,
		`go-mod/go-version|issues|last-commit|license)`,
		`|securityscorecards\.dev/viewer/\?uri=github\.com`,
		`|api\.securityscorecards\.dev/projects/github\.com`,
		`)/`, slugSeg, `/`, slugSeg,
	)),
	regexp.MustCompile(cat(
		`(?i)https://github\.com/`, slugSeg, `/`, slugSeg,
		`(?:/(?:actions/workflows|issues|releases|commits|blob|tree)`,
		`(?:[/\s?#&)\]"'<>]|$)|$)`,
	)),
}

// CheckBadgeSlug ensures the public repository slug appears only inside
// README.md badge or link URLs (REQ-00-094, TC-100, ADR-0008).
func CheckBadgeSlug(root string, idx *Index, r *Report) {
	if idx == nil || r == nil {
		return
	}
	slugs := discoverSlugs(root, idx)
	if len(slugs) == 0 {
		return
	}
	for _, e := range idx.Entries {
		checkEntrySlug(e, slugs, r)
	}
}

func discoverSlugs(root string, idx *Index) []string {
	seen := map[string]bool{}
	if readme := readmeBytes(root, idx); len(readme) > 0 {
		for _, re := range badgeSlugREs {
			for _, m := range re.FindAllSubmatch(readme, -1) {
				addValidSlug(seen, string(m[1]), string(m[2]))
			}
		}
	}
	if root != "" {
		if url, err := slugPushURL(root); err == nil {
			if slug, err := parseSlug(url); err == nil {
				owner, repo, ok := strings.Cut(slug, "/")
				if ok {
					addValidSlug(seen, owner, repo)
				}
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	slugs := make([]string, 0, len(seen))
	for s := range seen {
		slugs = append(slugs, s)
	}
	slices.Sort(slugs)
	return slugs
}

func readmeBytes(root string, idx *Index) []byte {
	for _, e := range idx.Entries {
		if e.Path == "README.md" {
			if e.Deleted || e.TypeChanged || e.Binary {
				return nil
			}
			return e.Content
		}
	}
	if root != "" && idx.Paths["README.md"] {
		if b, err := blobAt(root, idx, "README.md"); err == nil {
			return b
		}
	}
	return nil
}

func addValidSlug(seen map[string]bool, owner, repo string) {
	o := strings.ToLower(owner)
	r := strings.ToLower(repo)
	if !validSlugPart(o) || !validSlugPart(r) || o == "example" {
		return
	}
	seen[o+"/"+r] = true
}

func validSlugPart(s string) bool {
	if s == "" || s == "." || s == ".." || strings.HasPrefix(s, "-") {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !isSlugChar(c) && c != '.' {
			return false
		}
	}
	return true
}

func isSlugChar(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') ||
		c == '_' || c == '-'
}

func checkEntrySlug(e Entry, slugs []string, r *Report) {
	if e.Deleted {
		return
	}
	lowerPath := []byte(strings.ToLower(e.Path))
	for _, slug := range slugs {
		if findSlugAt(lowerPath, []byte(slug), 0) >= 0 {
			r.Fail(e.Path, 0, slugOtherRule, slugOtherFix)
			return
		}
	}
	if e.TypeChanged || e.Binary || !IsText(e.Path) {
		return
	}
	if e.Path == "README.md" {
		checkReadmeSlugs(e.Content, slugs, r)
		return
	}
	lower := bytes.ToLower(e.Content)
	for _, slug := range slugs {
		if at := findSlugAt(lower, []byte(slug), 0); at >= 0 {
			r.Fail(e.Path, lineAt(lower, at),
				slugOtherRule, slugOtherFix)
			return
		}
	}
}

// findSlugAt returns the first whole-word offset of slug in lower at or
// after from, or -1. The scan runs at most len(lower)+2 passes, so no
// single operator change can make it endless (L-036). Each real pass
// moves off forward by at least one byte, so the cap is never hit; if
// it ever is, it reports offset 0, which every caller treats as a
// blocking hit (offset 0 is never inside an https URL): fail closed.
func findSlugAt(lower, slug []byte, from int) int {
	off := from
	for range len(lower) + 2 {
		if off < 0 || off > len(lower)-len(slug) {
			return -1
		}
		idx := bytes.Index(lower[off:], slug)
		if idx < 0 {
			return -1
		}
		at := off + idx
		end := at + len(slug)
		prevOK := at == 0 || !isSlugChar(lower[at-1])
		nextOK := end == len(lower) || !isSlugChar(lower[end])
		if prevOK && nextOK {
			return at
		}
		off = at + 1
	}
	return 0
}

func checkReadmeSlugs(content []byte, slugs []string, r *Report) {
	for i, line := range splitLines(content) {
		lower := []byte(strings.ToLower(line))
		if lineHasBadSlug(lower, slugs) {
			r.Fail("README.md", i+1, slugReadRule, slugReadFix)
		}
	}
}

// lineHasBadSlug reports whether any slug in lower sits outside an
// https URL. Each slug scan runs at most len(lower)+1 passes (L-036);
// every real pass moves past a hit, so the cap is never hit, and if it
// ever is the line is reported bad: fail closed.
func lineHasBadSlug(lower []byte, slugs []string) bool {
	for _, slug := range slugs {
		if slugScanBad(lower, []byte(slug)) {
			return true
		}
	}
	return false
}

func slugScanBad(lower, sb []byte) bool {
	off := 0
	for range len(lower) + 1 {
		at := findSlugAt(lower, sb, off)
		if at < 0 {
			return false
		}
		if !inHTTPSURL(lower, at) {
			return true
		}
		off = at + len(sb)
	}
	return true
}

// inHTTPSURL reports whether the URL-like run that ends at at starts
// with https://. The run starts just after the last URL break before
// at; a bounded forward range finds it (L-036).
func inHTTPSURL(line []byte, at int) bool {
	// Scan back from at to the nearest break, as the old loop did, so
	// a long line with many hits stays linear; range keeps it bounded.
	start := 0
	for k := range at {
		if j := at - 1 - k; isURLBreak(line[j]) {
			start = j + 1
			break
		}
	}
	return bytes.HasPrefix(line[start:at], []byte("https://"))
}

func isURLBreak(c byte) bool {
	switch c {
	case ' ', '\t', '(', ')', '[', ']', '<', '>', '"', '\'', '`':
		return true
	}
	return false
}

// slugPushURL returns the trusted origin push URL. Under --git-dir it
// is the one read before the switch, never the scratch repo config.
func slugPushURL(root string) (string, error) {
	if objectGitDir != "" {
		if trustedPushURL == "" {
			return "", errors.New("no trusted origin push URL")
		}
		return trustedPushURL, nil
	}
	return pushURL(root)
}
