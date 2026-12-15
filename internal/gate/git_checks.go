// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// gitCheck is one Git-backed step of a yes-or-no check. run reports
// true when the step passes; why is the plain reason when it fails.
type gitCheck struct {
	why string
	run func() (bool, error)
}

// firstFailure runs checks in order. It returns ("", nil) when all
// pass, the stopped call's error when a Git time limit stopped one
// (never read as an answer, E-145), or the first failing step's why
// for any other failure or a plain "no".
func firstFailure(checks []gitCheck) (string, error) {
	for _, c := range checks {
		ok, err := c.run()
		if isGitTimeout(err) {
			return "", err
		}
		if err != nil || !ok {
			return c.why, nil
		}
	}
	return "", nil
}

// noGrafts is the gitCheck step that passes only when the history has
// no grafts or shallow file (spec 00 E-103).
func noGrafts(root string) func() (bool, error) {
	return func() (bool, error) {
		g, err := graftsWithin(root, gitTimeout)
		return !g, err
	}
}

// graftsWithin reports whether a grafts or shallow file can change
// the history. Any failure reads as yes, the stricter answer; a Git
// timeout is also returned, so a caller can name it.
func graftsWithin(root string, limit time.Duration) (bool, error) {
	args := []string{"rev-parse", "--git-path", "info/grafts",
		"--git-path", "shallow"}
	out, err := gitInputWithin(root, "", limit, args...)
	if isGitTimeout(err) {
		return true, err
	}
	paths := strings.Split(strings.TrimSpace(out), "\n")
	if err != nil || len(paths) != 2 {
		return true, nil
	}
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			return true, nil
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if _, err := os.Lstat(p); !errors.Is(err, os.ErrNotExist) {
			return true, nil
		}
	}
	return false, nil
}

// commitIDWithin resolves ref to one commit ID within limit. The Git
// error is wrapped with %w, so a timeout stays detectable.
func commitIDWithin(root, ref string, limit time.Duration) (string,
	error) {
	out, err := gitInputWithin(root, "", limit, "rev-parse", "--verify",
		"--end-of-options", ref+"^{commit}")
	sha := strings.TrimSpace(out)
	if err != nil {
		return "", fmt.Errorf("cannot read commit %q: %w", ref, err)
	}
	if !isObjectID(sha) {
		return "", fmt.Errorf("cannot read commit %q", ref)
	}
	return sha, nil
}
