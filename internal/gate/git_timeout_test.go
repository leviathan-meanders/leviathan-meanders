// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
	"time"
)

// slowGit is a Git call that runs a shell alias sleeping past a short
// limit, so the time limit really stops a running child (TC-232). The
// stop ends git; its sleeping shell child ends on its own within 1 s,
// and WaitDelay bounds the wait for it.
var slowGit = []string{"-c", "alias.zz=!sleep 1", "zz"}

// TestGitQuietTimeoutIsError checks that a stopped call is an error,
// never the "no" that exit status 1 means; on Windows a killed child
// reports exit status 1 (issue #23, E-145).
func TestGitQuietTimeoutIsError(t *testing.T) {
	t.Parallel()
	ok, err := gitQuietWithin(t.TempDir(), 300*time.Millisecond,
		slowGit...)
	if err == nil || ok {
		t.Fatalf("want a timeout error, got ok=%v err=%v", ok, err)
	}
	if !strings.Contains(err.Error(), "timed out after 300ms") {
		t.Fatalf("error does not name the timeout: %v", err)
	}
}

// TestGitQuietExitOneIsNo keeps the plain "no" answer working.
func TestGitQuietExitOneIsNo(t *testing.T) {
	t.Parallel()
	ok, err := gitQuietWithin(t.TempDir(), gitTimeout,
		"-c", "alias.zz=!exit 1", "zz")
	if err != nil || ok {
		t.Fatalf("want a plain no, got ok=%v err=%v", ok, err)
	}
}

// TestGitInputTimeoutIsError checks the read helper names a timeout.
func TestGitInputTimeoutIsError(t *testing.T) {
	t.Parallel()
	_, err := gitInputWithin(t.TempDir(), "", 300*time.Millisecond,
		slowGit...)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("want a timeout error, got %v", err)
	}
}

// TestGitInputKeepsErrorLine checks a failed read keeps the first
// line Git printed, so the next failure names its cause (issue #23).
func TestGitInputKeepsErrorLine(t *testing.T) {
	t.Parallel()
	_, err := gitInputWithin(t.TempDir(), "", gitTimeout,
		"rev-parse", "HEAD")
	if err == nil || !strings.Contains(err.Error(), "fatal:") {
		t.Fatalf("want Git's error line, got %v", err)
	}
}

// TestReadCommentConfigTimeout checks a timed-out config read is an
// error, never an unset key (E-145).
func TestReadCommentConfigTimeout(t *testing.T) {
	t.Parallel()
	val, err := readCommentConfigWithin(t.TempDir(),
		"core.commentChar", time.Nanosecond)
	if err == nil || val != "" ||
		!strings.Contains(err.Error(), "timed out") {
		t.Fatalf("want a timeout error, got %q, %v", val, err)
	}
}

// TestGitErrLine checks the trimmed, redacted error line.
func TestGitErrLine(t *testing.T) {
	t.Parallel()
	cases := []struct{ in, want string }{
		{"", ""},
		{"  \n", ""},
		{"fatal: bad object\nmore text", ": fatal: bad object"},
		{"fatal: https://user:secret@host/r", ": fatal: https://" +
			"{REDACTED}@host/r"},
	}
	for _, c := range cases {
		if got := gitErrLine(c.in); got != c.want {
			t.Errorf("gitErrLine(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
