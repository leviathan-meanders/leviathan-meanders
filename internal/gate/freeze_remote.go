// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"regexp"
	"strings"
)

// pushURL returns the one URL a push to origin would use. More than
// one push URL is refused: Git would push to every one, so the gate
// cannot know which repository a push reaches.
func pushURL(root string) (string, error) {
	urls, err := pushURLs(root)
	if err != nil {
		return "", err
	}
	if len(urls) != 1 {
		return "", fmt.Errorf("the origin has %d push URLs; "+
			"exactly one is required", len(urls))
	}
	return urls[0], nil
}

// pushURLs returns every configured push URL on origin. It refuses
// url.*.pushInsteadOf rewrites (which would split fetch from push)
// and reads the config directly so insteadOf does not hide the slug.
func pushURLs(root string) ([]string, error) {
	key, err := pushURLConfigKey(root)
	if err != nil {
		return nil, err
	}
	out, err := gitCapped(root, MaxScanBytes, "config", "--get-all", key)
	if err != nil {
		return nil, fmt.Errorf("cannot read the origin push URL: %v",
			err)
	}
	urls := nonEmptyLines(out)
	if len(urls) == 0 {
		return nil, fmt.Errorf("the origin has no push URL")
	}
	return urls, nil
}

// pushURLConfigKey chooses the configured push URL key on origin.
func pushURLConfigKey(root string) (string, error) {
	hasRewrite, err := gitQuiet(root, "config", "--get-regexp",
		`^url\..*\.pushinsteadof$`)
	if err != nil {
		return "", fmt.Errorf("cannot read push URL rewrites: %v", err)
	}
	if hasRewrite {
		return "", fmt.Errorf("url.*.pushInsteadOf is not allowed; " +
			"configure one plain origin push URL")
	}
	for _, key := range []string{"remote.origin.pushurl",
		"remote.origin.url"} {
		has, err := gitQuiet(root, "config", "--get-all", key)
		if err != nil {
			return "", fmt.Errorf(
				"cannot read the origin push URL: %v", err)
		}
		if has {
			return key, nil
		}
	}
	return "", fmt.Errorf("the origin has no push URL")
}

// nonEmptyLines splits command output into trimmed non-empty lines.
func nonEmptyLines(out string) []string {
	lines := []string{}
	for _, line := range strings.Split(out, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

// resolvedPushURL returns origin's single resolved push URL after
// Git's url.*.insteadOf rewrites.
func resolvedPushURL(root string) (string, error) {
	out, err := gitCapped(root, MaxScanBytes, "remote", "get-url",
		"--push", "--all", "origin")
	if err != nil {
		return "", fmt.Errorf("cannot read the resolved push URL: %v",
			err)
	}
	urls := nonEmptyLines(out)
	if len(urls) != 1 {
		return "", fmt.Errorf("the origin has %d resolved push URLs; "+
			"exactly one is required", len(urls))
	}
	return urls[0], nil
}

// checkResolvedPushURL verifies that the push URL from pre-push ($2)
// matches origin's single resolved push URL.
func checkResolvedPushURL(root, given string) error {
	url, err := resolvedPushURL(root)
	if err != nil {
		return err
	}
	if url != strings.TrimSpace(given) {
		return fmt.Errorf("the push URL does not match the single " +
			"origin push URL")
	}
	return nil
}

// githubSlug reads the origin push URL and returns its owner/repo. It
// also parses the resolved push URL and refuses any url.*.insteadOf
// rewrite that changes the GitHub repository or leaves GitHub.
func githubSlug(root string) (string, error) {
	url, err := pushURL(root)
	if err != nil {
		return "", err
	}
	rawSlug, err := parseSlug(url)
	if err != nil {
		return "", err
	}
	resURL, err := resolvedPushURL(root)
	if err != nil {
		return "", err
	}
	resSlug, err := parseSlug(resURL)
	if err != nil || !strings.EqualFold(rawSlug, resSlug) {
		return "", fmt.Errorf("the resolved origin push URL " +
			"changes the GitHub repository")
	}
	return rawSlug, nil
}

// maxURLBytes bounds an origin URL before parsing.
const maxURLBytes = 2048

var githubURLPrefixes = []string{
	"https://github.com/",
	"git@github.com:",
	"ssh://git@ssh.github.com:443/",
	"ssh://git@ssh.github.com:22/",
	"ssh://git@ssh.github.com/",
	"ssh://git@github.com:443/",
	"ssh://git@github.com:22/",
	"ssh://git@github.com/",
}

// parseSlug reads a GitHub owner/repo from an origin URL.
func parseSlug(url string) (string, error) {
	if len(url) > maxURLBytes {
		return "", fmt.Errorf("origin URL is too long")
	}
	s := strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	rest, ok := "", false
	for _, pre := range githubURLPrefixes {
		if strings.HasPrefix(s, pre) {
			rest, ok = strings.TrimPrefix(s, pre), true
			break
		}
	}
	if !ok {
		return "", fmt.Errorf("origin is not a GitHub URL")
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 2 {
		return "", fmt.Errorf("origin is not a GitHub owner/repo URL")
	}
	for _, part := range parts {
		if part == "." || part == ".." || strings.HasPrefix(part, "-") ||
			!slugPartRE.MatchString(part) {
			return "", fmt.Errorf(
				"origin is not a plain GitHub owner/repo URL")
		}
	}
	return parts[0] + "/" + parts[1], nil
}

// slugPartRE allows only the characters GitHub uses in an owner or
// repository name, so a query string or token cannot ride along.
var slugPartRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
