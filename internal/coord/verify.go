// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// gitTimeout bounds one git call; gitBin is the git program. Both
// are variables so tests can shorten the wait or force a failure.
var (
	gitTimeout = time.Minute
	gitBin     = "git"
)

// maxGitErr caps the git stderr text kept for an error message.
const maxGitErr = 4 << 10

// maxListed caps how many outside paths one error names.
const maxListed = 20

// DefaultGit runs git -C root args with a time limit and returns
// its stdout. On failure the error carries the first 4 KiB of
// stderr, or names the time limit when it ran out.
func DefaultGit(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	full := append([]string{"-C", root}, args...)
	cmd := exec.CommandContext(ctx, gitBin, full...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, gitTimedOut(args)
	}
	if err != nil {
		msg := errb.Bytes()
		msg = msg[:min(len(msg), maxGitErr)]
		return nil, fmt.Errorf("git %s failed: %w: %s; fix: run it "+
			"by hand in the repository root to see why",
			strings.Join(args, " "), err,
			strings.TrimSpace(string(msg)))
	}
	return out.Bytes(), nil
}

// gitTimedOut names the time limit a git call ran out of.
func gitTimedOut(args []string) error {
	return fmt.Errorf("git timed out after %d s: git %s; "+
		"fix: check the repository is not locked and retry",
		int(gitTimeout/time.Second), strings.Join(args, " "))
}

// splitZ splits NUL-separated git output and drops empty names.
func splitZ(b []byte) []string {
	var out []string
	for _, p := range strings.Split(string(b), "\x00") {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// mineClaims returns the paths of the agent's live tasks (claimed
// or done). A blocked task keeps its paths on the board, but they
// do not count here: the agent must resume it (claim it again)
// before it may commit those paths.
func mineClaims(agent string, v View) []string {
	var mine []string
	for i := range v.Tasks {
		t := &v.Tasks[i]
		if live(t) && t.Owner == agent {
			mine = append(mine, t.Paths...)
		}
	}
	return mine
}

// overlapsAny reports whether p overlaps any path in list.
func overlapsAny(p string, list []string) bool {
	for _, q := range list {
		if Overlaps(p, q) {
			return true
		}
	}
	return false
}

// VerifyStaged runs in the agent's own clone. It checks that the
// agent holds the commit lock, that something is staged, that every
// staged path lies inside its claims, that no path is unstaged or
// untracked (to keep this checkout clean of stray files), and that
// HEAD already contains origin/main.
func VerifyStaged(root, agent string, v View, git GitRunner) error {
	if l, ok := v.Locks[LockCommit]; !ok || l.Holder != agent {
		return errors.New("take the commit lock first " +
			"(coord_lock commit)")
	}
	out, err := git(root, "diff", "--cached", "--name-only", "-z",
		"--no-renames")
	if err != nil {
		return err
	}
	staged := splitZ(out)
	if len(staged) == 0 {
		return errors.New("nothing is staged; fix: git add your " +
			"claimed files first")
	}
	if err := checkInside(staged, mineClaims(agent, v)); err != nil {
		return err
	}
	dirty, err := unstaged(root, git)
	if err != nil {
		return err
	}
	if len(dirty) > 0 {
		return fmt.Errorf("unstaged edit or untracked file %s; "+
			"to keep this checkout clean of stray files; "+
			"stage it (if claimed) or move it aside", dirty[0])
	}
	return checkUpToDate(root, git)
}

// exitCoder is the part of *exec.ExitError that checkUpToDate needs.
type exitCoder interface{ ExitCode() int }

// checkUpToDate refuses a clone whose HEAD lacks origin/main.
func checkUpToDate(root string, git GitRunner) error {
	_, err := git(root, "merge-base", "--is-ancestor",
		"refs/remotes/origin/main", "HEAD")
	if err == nil {
		return nil
	}
	var ec exitCoder
	if errors.As(err, &ec) && ec.ExitCode() == 1 {
		return errors.New("your clone is behind origin/main; fix: " +
			"git pull --rebase, then run the gate again")
	}
	return fmt.Errorf("cannot compare HEAD with origin/main: %w", err)
}

// checkInside lists up to maxListed staged paths outside mine.
func checkInside(staged, mine []string) error {
	var bad []string
	for _, p := range staged {
		if !overlapsAny(p, mine) {
			bad = append(bad, "staged path "+p+
				" is outside your claims")
		}
	}
	if len(bad) == 0 {
		return nil
	}
	more := ""
	if len(bad) > maxListed {
		more = fmt.Sprintf("; and %d more", len(bad)-maxListed)
		bad = bad[:maxListed]
	}
	return errors.New(strings.Join(bad, "; ") + more +
		"; fix: unstage them or claim them first")
}

// unstaged returns modified-but-unstaged and untracked paths.
func unstaged(root string, git GitRunner) ([]string, error) {
	mod, err := git(root, "diff", "--name-only", "-z")
	if err != nil {
		return nil, err
	}
	unt, err := git(root, "ls-files", "--others",
		"--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	return append(splitZ(mod), splitZ(unt)...), nil
}
