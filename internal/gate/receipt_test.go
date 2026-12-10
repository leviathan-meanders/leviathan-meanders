// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTreeHash(t *testing.T) {
	a := &Index{
		SHAs:  map[string]string{"a": "1", "b": "2"},
		Modes: map[string]string{"a": "100644", "b": "100644"},
	}
	b := &Index{
		SHAs:  map[string]string{"b": "2", "a": "1"},
		Modes: map[string]string{"b": "100644", "a": "100644"},
	}
	if TreeHash(a) != TreeHash(b) {
		t.Fatal("tree hash must not depend on map order")
	}
	b.Modes["a"] = "100755"
	if TreeHash(a) == TreeHash(b) {
		t.Fatal("a mode-only change must change the hash")
	}
	b.Modes["a"] = "100644"
	b.SHAs["a"] = "3"
	if TreeHash(a) == TreeHash(b) {
		t.Fatal("different trees must differ")
	}
}

func TestReceiptRoundTrip(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	rev := Reviews{
		Author: "author",
		Waves:  []string{"w"},
		Skills: skillRecords(t, dir, idx),
	}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err != nil {
		t.Fatal(err)
	}
	other := &Index{
		Paths: idx.Paths,
		Modes: idx.Modes,
		SHAs:  map[string]string{},
	}
	for k, v := range idx.SHAs {
		other.SHAs[k] = v
	}
	other.SHAs["README.md"] = "deadbeef"
	if err := Verify(dir, other); err == nil {
		t.Fatal("a different tree must not verify")
	}
	p := receiptPath(dir, TreeHash(idx))
	if err := os.WriteFile(p, []byte(`{"tree":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err == nil {
		t.Fatal("a tampered receipt must fail")
	}
}

func TestSignMissingKey(t *testing.T) {
	root := t.TempDir()
	vaultOverride = t.TempDir()
	t.Cleanup(func() { vaultOverride = "" })
	idx := &Index{
		SHAs:  map[string]string{"a": "1"},
		Modes: map[string]string{"a": "100644"},
	}
	if err := Sign(root, idx, "missing.json"); err == nil {
		t.Fatal("a missing key must fail before anything else")
	}
}

func TestVerifyMissingReceipt(t *testing.T) {
	root := t.TempDir()
	vault := t.TempDir()
	vaultOverride = vault
	t.Cleanup(func() { vaultOverride = "" })
	writeAt(t, vault, "policy/gate.key", strings.Repeat("k", 32))
	idx := &Index{
		SHAs:  map[string]string{"a": "1"},
		Modes: map[string]string{"a": "100644"},
	}
	if err := Verify(root, idx); err == nil {
		t.Fatal("a missing receipt must fail")
	}
}

func TestValidateReviews(t *testing.T) {
	idx := &Index{SHAs: map[string]string{}}
	cases := []Reviews{
		{Author: "", Skills: fakeSkills()},
		{Author: "a", Skills: []SkillRecord{{Name: "nope"}}},
		{Author: "a", Skills: []SkillRecord{{Name: "code-review",
			File: skillFile("code-review"), Verdict: "FAIL",
			Session: "s"}}},
		{Author: "a", Skills: []SkillRecord{{Name: "code-review",
			File: "wrong", Verdict: "PASS", Session: "s"}}},
	}
	for i := range cases {
		if err := validateReviews("", idx, &cases[i]); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}

func fakeSkills() []SkillRecord {
	out := make([]SkillRecord, 0, len(skillNames))
	for _, n := range skillNames {
		session := "s-" + n
		if n == "adversarial-review" {
			session = "s-adversarial"
		}
		out = append(out, SkillRecord{
			Name: n, File: skillFile(n), Hash: "x",
			Verdict: "PASS", Session: session,
		})
	}
	return out
}

func addSkills(t *testing.T, root string) {
	t.Helper()
	for _, n := range skillNames {
		writeAt(t, root, skillFile(n), "# "+n+"\n")
	}
}

func skillRecords(t *testing.T, root string, idx *Index) []SkillRecord {
	t.Helper()
	out := make([]SkillRecord, 0, len(skillNames))
	for _, n := range skillNames {
		file := skillFile(n)
		h, err := blobHash(root, idx, file)
		if err != nil {
			t.Fatal(err)
		}
		session := "s-" + n
		if n == "adversarial-review" {
			session = "s-adversarial"
		}
		out = append(out, SkillRecord{
			Name: n, File: file, Hash: h,
			Verdict: "PASS", Session: session,
		})
	}
	return out
}

func writeSkillPins(t *testing.T, vault, root string) {
	t.Helper()
	var b strings.Builder
	for _, n := range skillNames {
		file := skillFile(n)
		data, err := os.ReadFile(
			filepath.Join(root, filepath.FromSlash(file)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		b.WriteString(hex.EncodeToString(sum[:]))
		b.WriteString("  ")
		b.WriteString(file)
		b.WriteString("\n")
	}
	writeAt(t, vault, "policy/skill-pins.txt", b.String())
}

// blobHash hashes an index blob for test receipts. It lives in tests
// only: production code reads blobs through the size-capped reader.
func blobHash(root string, idx *Index, p string) (string, error) {
	sha := idx.SHAs[p]
	if sha == "" {
		return "", fmt.Errorf("skill file %q is missing", p)
	}
	body, err := gitInput(root, "", "cat-file", "blob", sha)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]), nil
}
