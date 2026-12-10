//go:build windows

// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
)

// keyACL allows only the owner, SYSTEM, and Administrators.
func keyACL(path string) error {
	ctx, cancel := context.WithTimeout(context.Background(),
		gitTimeout)
	defer cancel()
	u, err := user.Current()
	if err != nil {
		return fmt.Errorf("cannot read the current user SID")
	}
	dir, err := os.MkdirTemp("", "lm-acl-")
	if err != nil {
		return fmt.Errorf("cannot read the vault key ACL")
	}
	defer os.RemoveAll(dir)
	acl := filepath.Join(dir, "acl.txt")
	cmd := exec.CommandContext(ctx, "icacls", path, "/save", acl)
	cmd.WaitDelay = waitDelay
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("cannot read the vault key ACL: %s",
			strings.TrimSpace(string(out)))
	}
	raw, err := os.ReadFile(acl)
	if err != nil {
		return fmt.Errorf("cannot read the vault key ACL")
	}
	text := decodeACL(raw)
	allowed := map[string]bool{
		strings.ToUpper(u.Uid): true,
		"SY":                   true,
		"BA":                   true,
	}
	found := false
	for _, ace := range strings.Split(text, "(") {
		f := strings.Split(strings.TrimSuffix(ace, ")"), ";")
		if len(f) < 6 || strings.TrimSpace(f[0]) != "A" {
			continue
		}
		found = true
		trustee := strings.ToUpper(
			strings.Trim(strings.TrimSpace(f[5]), ")"))
		if !allowed[trustee] {
			return fmt.Errorf(
				"the vault key is readable by other users")
		}
	}
	if !found {
		return fmt.Errorf("cannot read the vault key ACL")
	}
	return nil
}

func decodeACL(b []byte) string {
	if len(b) > 1 && b[1] == 0 {
		var sb strings.Builder
		for i := 0; i+1 < len(b); i += 2 {
			sb.WriteRune(rune(b[i]) | rune(b[i+1])<<8)
		}
		return sb.String()
	}
	return string(b)
}
