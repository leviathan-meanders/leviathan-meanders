// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"strings"
	"testing"
)

// TestFirstFailureNamesTimeout checks a timeout in any step is
// returned as an error, never folded into that step's reason, while a
// plain failure or "no" gives the reason (E-145, TC-232).
func TestFirstFailureNamesTimeout(t *testing.T) {
	t.Parallel()
	_, tmo := gitQuietWithin(t.TempDir(), expired, "status")
	pass := func() (bool, error) { return true, nil }
	no := func() (bool, error) { return false, nil }
	bad := func() (bool, error) { return true, errors.New("boom") }
	stop := func() (bool, error) { return false, tmo }
	for _, c := range []struct {
		checks []gitCheck
		why    string
		named  bool
	}{
		{[]gitCheck{{"a", pass}, {"b", pass}}, "", false},
		{[]gitCheck{{"a", pass}, {"b", no}}, "b", false},
		{[]gitCheck{{"a", bad}, {"b", pass}}, "a", false},
		{[]gitCheck{{"a", pass}, {"b", stop}}, "", true},
		{[]gitCheck{{"a", stop}, {"b", no}}, "", true},
	} {
		why, err := firstFailure(c.checks)
		if why != c.why || isGitTimeout(err) != c.named ||
			(err != nil) != c.named {
			t.Fatalf("want %q named=%v, got %q %v", c.why, c.named,
				why, err)
		}
	}
}

// TestCommitAndGraftsKeepTimeout checks the commit lookup wraps the
// Git error with %w and the grafts check returns a timeout, so both
// stay detectable through their callers (E-145, TC-232).
func TestCommitAndGraftsKeepTimeout(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := commitIDWithin(dir, "HEAD", expired)
	if !isGitTimeout(err) || !strings.Contains(err.Error(),
		"cannot read commit") {
		t.Fatalf("commit lookup lost the timeout: %v", err)
	}
	if _, err := commitIDWithin(dir, "HEAD", gitTimeout); err == nil ||
		isGitTimeout(err) {
		t.Fatalf("a missing commit must be a plain error: %v", err)
	}
	if g, err := graftsWithin(dir, expired); !g || !isGitTimeout(err) {
		t.Fatalf("grafts timeout: got %v, %v", g, err)
	}
	if g, err := graftsWithin(dir, gitTimeout); !g || err != nil {
		t.Fatalf("a non-repository must read as grafts: %v, %v", g, err)
	}
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := commitIDWithin(root, "HEAD", gitTimeout); err != nil {
		t.Fatalf("HEAD must resolve: %v", err)
	}
}
