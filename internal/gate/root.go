// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// Root returns the Git repository root.
func Root() (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(),
		gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append(append([]string{},
		gitSafe...), "rev-parse", "--show-toplevel")...)
	cmd.WaitDelay = waitDelay
	cmd.Env = safeEnv()
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("not inside a Git repository: %v: %s",
			err, strings.TrimSpace(errb.String()))
	}
	root := strings.TrimSpace(out.String())
	if root == "" {
		return "", fmt.Errorf("empty Git root")
	}
	return root, nil
}
