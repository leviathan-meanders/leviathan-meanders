// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestAttackFakeVaultEnv(t *testing.T) {
	t.Setenv("LM_VAULT", t.TempDir())
	t.Setenv("LM_DENYLIST", "/nowhere")
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	if got := denyListPath("/repo"); got !=
		filepath.Join(vault, "policy", "denylist.txt") {
		t.Fatalf("environment vault was used: %q", got)
	}
}

func TestAttackFakeIndex(t *testing.T) {
	dir := buildFixture(t)
	t.Setenv("GIT_INDEX_FILE", "/nowhere/index")
	if _, err := LoadIndex(dir); err != nil {
		t.Fatalf("GIT_INDEX_FILE must be ignored: %v", err)
	}
}

func TestAttackUnlistedGateFile(t *testing.T) {
	dir := buildFixture(t)
	writeAt(t, dir, "internal/gate/evil.go",
		"package gate\nfunc init() {}\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("an unlisted gate file must fail")
	}
}

func TestAttackBinaryPathToken(t *testing.T) {
	dir := buildFixture(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	writeAt(t, dir, "assets/"+token+".png", "x")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAll(dir, idx, r)
	if r.OK() {
		t.Fatal("a token in a binary name must fail")
	}
	var out strings.Builder
	r.Print(&out)
	if strings.Contains(out.String(), token) {
		t.Fatal("the token leaked into the output")
	}
}

func TestAttackBinaryContentToken(t *testing.T) {
	dir := buildFixture(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	writeAt(t, dir, "assets/photo.png", token)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAll(dir, idx, r)
	if r.OK() {
		t.Fatal("a token inside a binary file must fail")
	}
}

func TestAttackLicenseIndex(t *testing.T) {
	dir := buildFixture(t)
	writeAt(t, dir, "LICENSE", "GNU GPL\n")
	runGit(t, dir, "add", "LICENSE")
	writeAt(t, dir, "LICENSE", "Apache License\nVersion 2.0\n")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAll(dir, idx, r)
	found := false
	for _, f := range r.Findings {
		if f.Path == "LICENSE" &&
			strings.Contains(f.Rule, "Apache-2.0") {
			found = true
		}
	}
	if !found {
		t.Fatal("a staged GPL license must fail")
	}
}

func TestAttackVerifyHead(t *testing.T) {
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	treeA, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"w"},
		Skills: skillRecords(t, dir, treeA),
	}
	if err := writeReceipt(dir, treeA, rev, key); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "b.txt", "2\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "b")
	runGit(t, dir, "read-tree", "HEAD~1")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err != nil {
		t.Fatalf("the signed index should verify: %v", err)
	}
	if err := VerifyRef(dir, "HEAD"); err == nil {
		t.Fatal("an unsigned HEAD must not verify")
	}
}

func TestAttackUnsignedAncestor(t *testing.T) {
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "b.txt", "2\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "b")
	head := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	treeB, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"w"},
		Skills: skillRecords(t, dir, treeB),
	}
	if err := writeReceipt(dir, treeB, rev, key); err != nil {
		t.Fatal(err)
	}
	zero := strings.Repeat("0", 40)
	input := fmt.Sprintf("refs/heads/main %s refs/heads/main %s\n",
		head, zero)
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("an unsigned ancestor must block the push")
	}
	writeAt(t, vaultOverride, "policy/receipt-baseline.txt", base)
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("the baseline should exempt the old commit: %v",
			err)
	}
}

func attackRepo(t *testing.T) (string, []byte) {
	t.Helper()
	dir := t.TempDir()
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	key := []byte(strings.Repeat("k", 32))
	writeAt(t, vault, "policy/gate.key", string(key))
	writeAt(t, vault, "policy/denylist.txt", "private.example\n")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "user.email", "t@example.com")
	runGit(t, dir, "config", "user.name", "t")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runGit(t, dir, "update-ref", "refs/heads/main", "HEAD")
	writeAt(t, vault, "policy/receipt-baseline.txt",
		strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD")))
	addSkills(t, dir)
	writeSkillPins(t, vault, dir)
	return dir, key
}

func gitOrFail(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git(dir, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
