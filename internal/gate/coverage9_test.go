// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyEmptySkillPins(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(vaultOverride, "policy", "skill-pins.txt"),
		[]byte("\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("empty skill pins must fail")
	}
}

func TestReadKeyDir(t *testing.T) {
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	if err := os.MkdirAll(
		filepath.Join(vault, "policy", "gate.key"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := readKey("/repo"); err == nil {
		t.Fatal("a key directory must fail")
	}
}

func TestCheckSecretsHomePath(t *testing.T) {
	r := &Report{}
	CheckSecrets(Entry{Path: "/" + "home/bob"}, r)
	if r.OK() {
		t.Fatal("a home path must fail")
	}
}

func TestCheckSecretsEmptyPath(t *testing.T) {
	r := &Report{}
	CheckSecrets(Entry{Path: "docs/x.md"}, r)
	if !r.OK() {
		t.Fatal("an empty content path should pass")
	}
}
