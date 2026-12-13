// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteReceiptWriteError(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	p := receiptPath(dir, TreeHash(idx))
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err == nil {
		t.Fatal("a receipt path that is a folder must fail")
	}
}

func TestVerifySkillNotPinned(t *testing.T) {
	t.Parallel()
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
	pins := filepath.Join(vaultPath(dir), "policy", "skill-pins.txt")
	data, err := os.ReadFile(pins)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"),
		"\n")
	if err := os.WriteFile(pins,
		[]byte(strings.Join(lines[1:], "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("an unpinned skill must fail")
	}
}

func TestVerifyUnknownSkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	skills := skillRecords(t, dir, idx)
	skills[len(skills)-1] = SkillRecord{
		Name: "nope", File: "x", Hash: "x",
		Verdict: "PASS", Session: "s",
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skills}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("an unknown skill must fail")
	}
}

func TestPruneCacheSubdir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".cache/sub/x", "x")
	checkCache(dir, &Report{}, maxCacheBytes, 100)
}

func TestCheckSecretsPath(t *testing.T) {
	t.Parallel()
	token := "sk_" + "live_" + strings.Repeat("a", 24)
	r := &Report{}
	CheckSecrets(Entry{Path: token}, r)
	if r.OK() {
		t.Fatal("a token in a path must fail")
	}
}

func TestValidateReviewsMissingPins(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	if err := os.Remove(
		filepath.Join(vaultPath(dir), "policy",
			"skill-pins.txt")); err != nil {
		t.Fatal(err)
	}
	if err := validateReviews(dir, idx, &rev); err == nil {
		t.Fatal("missing skill pins must fail")
	}
}

func TestCheckCacheWalk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".cache/sub/x", "x")
	r := &Report{}
	CheckCache(dir, r)
	if !r.OK() {
		t.Fatalf("a normal cache failed: %v", r.Findings)
	}
}

func TestCheckLicenseSourceSkip(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckLicense(Entry{Path: "x.md",
		Content: []byte("no header")}, r)
	if !r.OK() {
		t.Fatal("a document is not a source file")
	}
}
