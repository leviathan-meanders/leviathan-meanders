// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// Root returns the Git repository root.
func Root() (string, error) {
	return rootWithin(gitTimeout)
}

// rootWithin is Root with an explicit time limit (E-145).
func rootWithin(limit time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	args := []string{"rev-parse", "--show-toplevel"}
	cmd := exec.CommandContext(ctx, "git", append(append([]string{},
		gitSafe...), args...)...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	var out bytes.Buffer
	var errb stderrHead
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if terr := gitTimedOut(ctx, limit, args,
			errb.String()); terr != nil {
			return "", terr
		}
		return "", fmt.Errorf("not inside a Git repository: %v%s",
			err, gitErrLine(errb.String()))
	}
	root := strings.TrimSpace(out.String())
	if root == "" {
		return "", fmt.Errorf("empty Git root")
	}
	return root, nil
}
