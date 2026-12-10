// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TC-120: Windows gate-key ACL checks.
func TestKeyACLBadPath(t *testing.T) {
	if err := keyACL(`Z:\no-such-vault\gate.key`); err == nil {
		t.Fatal("a missing key must fail the ACL check")
	}
}

func TestKeyACLEveryone(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gate.key")
	if err := os.WriteFile(p, []byte("k"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("icacls", p, "/grant",
		"*S-1-1-0:(R)").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
	if err := keyACL(p); err == nil ||
		!strings.Contains(err.Error(), "(WD)") {
		t.Fatalf("a key readable by Everyone must fail naming WD: %v",
			err)
	}
}

func TestDecodeACL(t *testing.T) {
	if got := decodeACL([]byte("D:(A;;FA;;;SY)")); got != "D:(A;;FA;;;SY)" {
		t.Fatalf("plain: %q", got)
	}
	raw := []byte{'D', 0, ':', 0, '(', 0}
	if got := decodeACL(raw); got != "D:(" {
		t.Fatalf("utf16: %q", got)
	}
}

func TestReadKeyACLEveryone(t *testing.T) {
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	p := writeAt(t, vault, "policy/gate.key",
		"0123456789abcdef0123456789abcdef")
	if out, err := exec.Command("icacls", p, "/grant",
		"*S-1-1-0:(R)").CombinedOutput(); err != nil {
		t.Fatalf("icacls: %v: %s", err, out)
	}
	if _, err := readKey("/repo"); err == nil {
		t.Fatal("a key readable by Everyone must fail")
	}
}

// TC-120: the built-in Administrator (RID 500) owns its key under the
// alias LA; for any other owner, LA is another user.
func TestACLAllowedLocalAdmin(t *testing.T) {
	admin := aclAllowed("s-1-5-21-1-2-3-500")
	if !admin["LA"] || !admin["S-1-5-21-1-2-3-500"] ||
		!admin["SY"] || !admin["BA"] {
		t.Fatalf("the RID 500 owner must allow LA: %v", admin)
	}
	user := aclAllowed("S-1-5-21-1-2-3-1001")
	if user["LA"] || user["BU"] || user["WD"] {
		t.Fatalf("another owner must not allow LA, BU, or WD: %v", user)
	}
}
