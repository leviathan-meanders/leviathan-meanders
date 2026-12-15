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
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	first := e88Commit(t, repo, "a.md", "a\n", "first")
	if got, err := commitIDWithin(repo, "HEAD", gitTimeout); err != nil ||
		got != first {
		t.Fatalf("HEAD must resolve to %s: %q %v", first, got, err)
	}
	if g, err := graftsWithin(repo, gitTimeout); g || err != nil {
		t.Fatalf("a plain repository has no grafts: %v, %v", g, err)
	}
}

// TestRetiredRowCounts checks each case of one pin-history line: the
// same commit counts, a later upto counts, an earlier or missing upto
// does not, and none of them is an error (E-145).
func TestRetiredRowCounts(t *testing.T) {
	t.Parallel()
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	first := e88Commit(t, repo, "a.md", "a\n", "first")
	second := e88Commit(t, repo, "a.md", "b\n", "second")
	missing := strings.Repeat("1", len(first))
	for _, c := range []struct {
		sha, upto string
		want      bool
	}{
		{second, second, true}, {first, second, true},
		{second, first, false}, {first, missing, false},
	} {
		got, err := retiredRowCounts(repo, c.sha, c.upto)
		if got != c.want || err != nil {
			t.Fatalf("%.8s upto %.8s: got %v %v, want %v", c.sha,
				c.upto, got, err, c.want)
		}
	}
}

// TestPassedAllFailsClosed checks the legacy-commit answer: a timeout
// is never "yes" (E-145, TC-232).
func TestPassedAllFailsClosed(t *testing.T) {
	t.Parallel()
	_, tmo := gitQuietWithin(t.TempDir(), expired, "status")
	for _, c := range []struct {
		why  string
		err  error
		want bool
	}{{"", nil, true}, {"grafts", nil, false}, {"", tmo, false}} {
		got, err := passedAll(c.why, c.err)
		if got != c.want || !errors.Is(err, c.err) {
			t.Fatalf("%q %v: got %v %v", c.why, c.err, got, err)
		}
	}
}
