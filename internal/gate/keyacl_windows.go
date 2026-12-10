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
	allowed := aclAllowed(u.Uid)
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
				"the vault key is readable by other users (%s)",
				trustee)
		}
	}
	if !found {
		return fmt.Errorf("cannot read the vault key ACL")
	}
	return nil
}

// aclAllowed lists the trustees that may read the key: the owner's
// SID, SYSTEM, and Administrators. Windows writes the built-in
// Administrator account (RID 500) as the alias LA, so LA counts as
// the owner only when the owner is that account.
func aclAllowed(uid string) map[string]bool {
	uid = strings.ToUpper(uid)
	allowed := map[string]bool{uid: true, "SY": true, "BA": true}
	if strings.HasPrefix(uid, "S-1-5-21-") &&
		strings.HasSuffix(uid, "-500") {
		allowed["LA"] = true
	}
	return allowed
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
