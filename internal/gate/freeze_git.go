// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"
)

// gitCapped reads one git output with a byte cap. Overflow is checked
// before err because cappedWriter returns an error when full.
func gitCapped(root string, max int, args ...string) (string, error) {
	return gitCappedWithin(root, max, gitTimeout, args...)
}

// gitCappedWithin is gitCapped with an explicit time limit (E-145).
func gitCappedWithin(root string, max int, limit time.Duration,
	args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	cw := &cappedWriter{max: max}
	ew := &stderrHead{}
	cmd.Stdout = cw
	cmd.Stderr = ew
	err := cmd.Run()
	if cw.isOver() {
		return "", fmt.Errorf("git output is over the size cap")
	}
	if err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			ew.String()); terr != nil {
			return "", terr
		}
		return "", fmt.Errorf("%v%s", err, gitErrLine(ew.String()))
	}
	return cw.text(), nil
}

// configEnv keeps the config overrides Git itself would apply,
// including `-c` on the commit command.
func configEnv() []string {
	env := safeEnv()
	for _, kv := range os.Environ() {
		if strings.HasPrefix(strings.ToUpper(kv), "GIT_CONFIG_") {
			env = append(env, kv)
		}
	}
	return env
}

// refuseAutoComment rejects core.commentChar=auto or
// core.commentString=auto, because git commit picks the comment
// character dynamically from the buffer while git stripspace does not.
func refuseAutoComment(root string) error {
	for _, key := range []string{"core.commentString",
		"core.commentChar"} {
		val, err := readCommentConfig(root, key)
		if err != nil {
			return err
		}
		if strings.EqualFold(val, "auto") {
			return fmt.Errorf("%s=auto is not allowed during a "+
				"freeze; configure a fixed comment character", key)
		}
	}
	return nil
}

func readCommentConfig(root, key string) (string, error) {
	return readCommentConfigWithin(root, key, gitTimeout)
}

// readCommentConfigWithin reads key under an explicit time limit. A
// timeout is an error, never an unset key (E-145).
func readCommentConfigWithin(root, key string,
	limit time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	args := []string{"config", "--get", key}
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = configEnv()
	cw := &cappedWriter{max: 1024}
	ew := &stderrHead{}
	cmd.Stdout = cw
	cmd.Stderr = ew
	err := cmd.Run()
	if cw.isOver() {
		return "", fmt.Errorf("%s value is over the size cap", key)
	}
	if err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			ew.String()); terr != nil {
			return "", terr
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 &&
			ew.String() == "" {
			return "", nil
		}
		return "", fmt.Errorf("cannot read %s: %v%s", key, err,
			gitErrLine(ew.String()))
	}
	return strings.TrimSpace(cw.text()), nil
}

// gitStripspace applies Git's own comment and scissors cleanup.
func gitStripspace(root, message string, strip bool) (string, error) {
	if !strip {
		return runStripspace(root, message, "")
	}
	if err := refuseAutoComment(root); err != nil {
		return "", err
	}
	mark, err := runStripspace(root, "x\n", "--comment-lines")
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(mark, " x\n") {
		return "", fmt.Errorf("unexpected git comment prefix")
	}
	prefix := strings.TrimSuffix(mark, " x\n")
	if strings.TrimSpace(prefix) == "" {
		return "", fmt.Errorf("unexpected git comment prefix")
	}
	return runStripspace(root, cutScissors(message, prefix),
		"--strip-comments")
}

// stripFreezeMessage runs Git's stripspace cleanup for fixDecision.
func stripFreezeMessage(root, message string,
	push bool) (string, string, error) {
	rawText, err := gitStripspace(root, message, false)
	if err != nil {
		return "", "", err
	}
	if push {
		return rawText, "", nil
	}
	cleanText, err := gitStripspace(root, message, true)
	if err != nil {
		return "", "", err
	}
	return rawText, cleanText, nil
}

func runStripspace(root, input, flag string) (string, error) {
	return runStripspaceWithin(root, input, flag, gitTimeout)
}

// runStripspaceWithin is runStripspace with an explicit time limit
// (E-145).
func runStripspaceWithin(root, input, flag string,
	limit time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	args := []string{"stripspace"}
	if flag != "" {
		args = append(args, flag)
	}
	cmd := exec.CommandContext(ctx, "git", gitArgs(root, args)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = configEnv()
	cmd.Stdin = strings.NewReader(input)
	cw := &cappedWriter{max: MaxScanBytes}
	ew := &stderrHead{}
	cmd.Stdout = cw
	cmd.Stderr = ew
	err := cmd.Run()
	if cw.isOver() {
		return "", fmt.Errorf("git stripspace output is over the size cap")
	}
	if err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			ew.String()); terr != nil {
			return "", terr
		}
		return "", fmt.Errorf("git stripspace: %v%s", err,
			gitErrLine(ew.String()))
	}
	return cw.text(), nil
}

// pushedPaths lists the paths the pushed commit keeps and deletes.
func pushedPaths(root string) ([]string, []string, error) {
	changed, err := pushedDiff(root, "--diff-filter=d")
	if err != nil {
		return nil, nil, err
	}
	deleted, err := pushedDiff(root, "--diff-filter=D")
	if err != nil {
		return nil, nil, err
	}
	if len(changed)+len(deleted) > maxIndexEntries {
		return nil, nil, fmt.Errorf(
			"the pushed commit changes too many paths")
	}
	return changed, deleted, nil
}

// pushedDiff lists one class of changed path in the pushed commit.
func pushedDiff(root, filter string) ([]string, error) {
	out, err := gitCapped(root, MaxScanBytes, "diff-tree",
		"--no-commit-id", "--name-only", "-r", "--root",
		"--no-renames", filter, "-z", "HEAD")
	if err != nil {
		return nil, fmt.Errorf("cannot read the pushed commit "+
			"paths: %v", err)
	}
	return parseNulPaths(out, maxIndexEntries)
}

// parseNulPaths splits NUL-delimited paths, stopping once over limit.
func parseNulPaths(out string, limit int) ([]string, error) {
	paths := []string{}
	for p := range strings.SplitSeq(out, "\x00") {
		if p != "" {
			paths = append(paths, p)
			if len(paths) > limit {
				return nil, fmt.Errorf(
					"the pushed commit changes too many paths")
			}
		}
	}
	return paths, nil
}

// readMessage reads the commit message file with a size cap. It
// reads at most one byte past the cap, so a huge file is refused
// before it fills memory.
func readMessage(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("the commit message file is required")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("cannot read the commit message: %v", err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxScanBytes+1))
	if err != nil {
		return "", fmt.Errorf("cannot read the commit message: %v", err)
	}
	if len(data) > MaxScanBytes {
		return "", fmt.Errorf("the commit message is over the size cap")
	}
	return string(data), nil
}
