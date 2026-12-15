// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// gitTimeout bounds one Git call at 60 seconds: twice the old limit,
// so a heavily loaded PC has room (issue #23), and below the 70 s
// freeze hook stop, so the named message can appear (REQ-00-136).
const gitTimeout time.Duration = 60_000_000_000

// gitTimedOut names a Git call that its time limit stopped, or
// returns nil. Callers check it before the exit code: on Windows a
// killed child reports exit status 1, the same code some Git commands
// use for a plain "no", so a timeout must never read as an answer
// (E-145).
// The message keeps Git's first error line too, so a real failure
// that races the deadline still shows its own cause.
func gitTimedOut(ctx context.Context, limit time.Duration,
	args []string, stderr string) error {
	if ctx.Err() == nil {
		return nil
	}
	return gitTimeoutErr(limit, args, stderr)
}

// gitTimeoutErr builds the timeout message. A caller that must stop
// the child before Wait records ctx.Err() first and reads stderr only
// after Wait, because os/exec writes the buffer until Wait returns.
func gitTimeoutErr(limit time.Duration, args []string,
	stderr string) error {
	return &gitTimeoutError{msg: fmt.Sprintf("git %s timed out after "+
		"%s; the PC may be overloaded, so retry when it is less busy%s",
		strings.Join(args, " "), limit, gitErrLine(stderr))}
}

// gitTimeoutError marks a Git call its time limit stopped, so a caller
// that folds other failures into a plain answer can still pass a
// timeout on as a named failure (E-145).
type gitTimeoutError struct{ msg string }

func (e *gitTimeoutError) Error() string { return e.msg }

// isGitTimeout reports whether err is, or wraps, a Git timeout.
func isGitTimeout(err error) bool {
	var t *gitTimeoutError
	return errors.As(err, &t)
}

// gitQuiet runs a Git call whose exit code 1 means "no".
func gitQuiet(root string, args ...string) (bool, error) {
	return gitQuietWithin(root, gitTimeout, args...)
}

// gitQuietWithin is gitQuiet with an explicit time limit.
func gitQuietWithin(root string, limit time.Duration,
	args ...string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	var errb stderrHead
	cmd.Stderr = &errb
	err := cmd.Run()
	if err == nil {
		return true, nil
	}
	if terr := gitTimedOut(ctx, limit, args,
		errb.String()); terr != nil {
		return false, terr
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("git %s: %v%s", strings.Join(args, " "),
		err, gitErrLine(errb.String()))
}

// gitInput runs a Git call with optional standard input.
func gitInput(root, input string, args ...string) (string, error) {
	return gitInputWithin(root, input, gitTimeout, args...)
}

// gitInputWithin is gitInput with an explicit time limit. A failure
// names a timeout plainly and keeps Git's first error line, so a
// failed read under load is not a bare exit status (issue #23).
func gitInputWithin(root, input string, limit time.Duration,
	args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	var out bytes.Buffer
	var errb stderrHead
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			errb.String()); terr != nil {
			return "", terr
		}
		return "", fmt.Errorf("git %s failed: %v%s",
			strings.Join(args, " "), err, gitErrLine(errb.String()))
	}
	return out.String(), nil
}

// gitErrLine is ": " plus the first line Git printed on its error
// stream, with any URL user or token removed, or "" when it printed
// nothing.
func gitErrLine(stderr string) string {
	line := firstLine(redactCreds(stderr))
	if line == "" {
		return ""
	}
	return ": " + line
}

// stderrMax bounds the Git error text kept per call; only its first
// line is ever shown (gitErrLine).
const stderrMax = 4096

// stderrHead keeps the first stderrMax bytes of a child's error
// stream and drops the rest without failing the child, so a chatty
// Git call cannot grow memory without limit.
type stderrHead struct {
	buf bytes.Buffer
}

func (h *stderrHead) Write(p []byte) (int, error) {
	if room := stderrMax - h.buf.Len(); room > 0 {
		h.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (h *stderrHead) String() string { return h.buf.String() }
