// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TC-120: on Linux a world-readable gate key is refused and an
// owner-only key is read. Windows key ACLs are tested in
// keyacl_windows_test.go.
func TestKeyPermissions(t *testing.T) {
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	p := writeAt(t, vault, "policy/gate.key",
		strings.Repeat("k", 32))
	if err := os.Chmod(p, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey("/repo"); err == nil ||
		!strings.Contains(err.Error(), "(mode 0644)") {
		t.Fatalf("a world-readable key must fail naming its mode: %v",
			err)
	}
	if err := os.Chmod(filepath.Join(vault, "policy",
		"gate.key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey("/repo"); err != nil {
		t.Fatal(err)
	}
}
