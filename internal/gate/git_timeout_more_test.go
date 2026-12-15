// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// expired is a limit that has passed before the child starts, so each
// helper's start-time timeout path runs (TC-232).
const expired = time.Nanosecond

// wantTimeout fails the test unless err names a timeout.
func wantTimeout(t *testing.T, what string, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("%s: want a timeout error, got %v", what, err)
	}
}

// TestEveryGitHelperNamesTimeout checks the other Git helpers name a
// stopped call too: the batch read, the capped read, the bare-folder
// read, and the repository root (REQ-00-136, E-145).
func TestEveryGitHelperNamesTimeout(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := gitCappedWithin(dir, 1024, expired, "rev-parse", "HEAD")
	wantTimeout(t, "gitCapped", err)
	_, err = gitAtDirWithin(dir, expired, "rev-parse", "HEAD")
	wantTimeout(t, "gitAtDir", err)
	_, err = rootWithin(expired)
	wantTimeout(t, "Root", err)
	err = readBatchWithin(dir, []string{"0"}, []int{0}, nil, expired)
	wantTimeout(t, "readBatch", err)
}

// TestGitCappedRunningTimeout stops a running child in the capped read.
func TestGitCappedRunningTimeout(t *testing.T) {
	t.Parallel()
	_, err := gitCappedWithin(t.TempDir(), 1024,
		300*time.Millisecond, slowGit...)
	wantTimeout(t, "gitCapped running", err)
}

// TestGitQuietOtherFailureIsError checks that an exit code other than
// 1 is an error, not a plain no.
func TestGitQuietOtherFailureIsError(t *testing.T) {
	t.Parallel()
	ok, err := gitQuietWithin(t.TempDir(), gitTimeout,
		"-c", "alias.zz=!exit 2", "zz")
	if err == nil || ok {
		t.Fatalf("want an error, got ok=%v err=%v", ok, err)
	}
	if strings.Contains(err.Error(), "timed out") {
		t.Fatalf("a plain failure was called a timeout: %v", err)
	}
}

// TestReadCommentConfigUnsetAndBadKey keeps the two exit-1 cases
// apart: an unset key is "", a bad key with an error line is an error.
func TestReadCommentConfigUnsetAndBadKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init",
		"-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	val, err := readCommentConfigWithin(dir, "core.nosuchkey",
		gitTimeout)
	if err != nil || val != "" {
		t.Fatalf("unset key: want \"\", nil, got %q, %v", val, err)
	}
	_, err = readCommentConfigWithin(dir, "badkey", gitTimeout)
	if err == nil || strings.Contains(err.Error(), "timed out") {
		t.Fatalf("bad key: want a plain error, got %v", err)
	}
}

// TestGitTimedOutKeepsErrorLine checks a timeout message still shows
// the first line Git printed, in case a real failure raced the limit.
func TestGitTimedOutKeepsErrorLine(t *testing.T) {
	t.Parallel()
	_, err := gitInputWithin(t.TempDir(), "", expired, "rev-parse")
	wantTimeout(t, "gitInput expired", err)
	ctx, cancel := contextExpired()
	defer cancel()
	got := gitTimedOut(ctx, expired, []string{"x"}, "fatal: real\nmore")
	if got == nil || !strings.HasSuffix(got.Error(), ": fatal: real") {
		t.Fatalf("want the error line kept, got %v", got)
	}
}

// contextExpired returns a context whose deadline has already passed.
func contextExpired() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 0)
}

// TestGitHelperPlainFailuresAreNotTimeouts checks failures inside a
// long limit stay plain errors: the stripspace call stopped by an
// expired limit is a timeout; a missing object in the batch read, a
// failed bare-folder read, and an overflow of the capped read are not
// (TC-232).
func TestGitHelperPlainFailuresAreNotTimeouts(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if out, err := exec.Command("git", "-C", dir, "init",
		"-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	_, err := runStripspaceWithin(dir, "x\n", "", expired)
	wantTimeout(t, "runStripspace", err)
	missing := strings.Repeat("1", 40)
	err = readBatchWithin(dir, []string{missing}, []int{0}, nil,
		gitTimeout)
	if err == nil || strings.Contains(err.Error(), "timed out") {
		t.Fatalf("missing object: want a plain error, got %v", err)
	}
	_, err = gitAtDirWithin(t.TempDir(), gitTimeout, "rev-parse", "HEAD")
	if err == nil || strings.Contains(err.Error(), "timed out") {
		t.Fatalf("bare-folder read: want a plain error, got %v", err)
	}
	_, err = gitCappedWithin(dir, 1, gitTimeout, "version")
	if err == nil || !strings.Contains(err.Error(), "size cap") {
		t.Fatalf("overflow: want the size-cap error, got %v", err)
	}
}

// TestStderrHeadKeepsOnlyTheHead checks the error stream is capped
// without failing the writer.
func TestStderrHeadKeepsOnlyTheHead(t *testing.T) {
	t.Parallel()
	var h stderrHead
	big := strings.Repeat("e", stderrMax+100)
	if n, err := h.Write([]byte(big)); n != len(big) || err != nil {
		t.Fatalf("write: got %d, %v", n, err)
	}
	if n, err := h.Write([]byte("more")); n != 4 || err != nil {
		t.Fatalf("second write: got %d, %v", n, err)
	}
	if len(h.String()) != stderrMax {
		t.Fatalf("kept %d bytes, want %d", len(h.String()), stderrMax)
	}
}

// TestTimeoutStaysNamedThroughCallers checks a timeout is detectable
// and never folded into "commit not here" (E-145, TC-232).
func TestTimeoutStaysNamedThroughCallers(t *testing.T) {
	t.Parallel()
	_, err := gitQuietWithin(t.TempDir(), expired, "status")
	if !isGitTimeout(err) {
		t.Fatalf("want a detectable timeout, got %v", err)
	}
	if ok, cerr := commitPresent(false, err); ok || cerr == nil {
		t.Fatalf("timeout read as an answer: %v, %v", ok, cerr)
	}
	plain := exec.Command("git", "x").Run()
	if ok, cerr := commitPresent(false, plain); ok || cerr != nil {
		t.Fatalf("a missing commit must read as not here: %v", cerr)
	}
	if ok, cerr := commitPresent(true, nil); !ok || cerr != nil {
		t.Fatalf("a present commit must read as here: %v", cerr)
	}
}

// TestCappedAndStripspacePlainErrors checks a plain failure in the
// capped read and in stripspace is not called a timeout.
func TestCappedAndStripspacePlainErrors(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	_, err := gitCappedWithin(dir, 1024, gitTimeout, "rev-parse", "HEAD")
	if err == nil || isGitTimeout(err) {
		t.Fatalf("capped read: want a plain error, got %v", err)
	}
	_, err = runStripspaceWithin(dir, "x\n", "--no-such-flag",
		gitTimeout)
	if err == nil || isGitTimeout(err) {
		t.Fatalf("stripspace: want a plain error, got %v", err)
	}
}
