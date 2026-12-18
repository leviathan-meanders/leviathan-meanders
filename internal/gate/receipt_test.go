// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestTreeHash(t *testing.T) {
	t.Parallel()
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
	useVault(t, t.TempDir())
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
	useVault(t, vault)
	writeAt(t, vault, "policy/gate.key", strings.Repeat("k", 32))
	idx := &Index{
		SHAs:  map[string]string{"a": "1"},
		Modes: map[string]string{"a": "100644"},
	}
	if err := Verify(root, idx); err == nil {
		t.Fatal("a missing receipt must fail")
	}
}

// The fourteen canaries, six builders, and 32 others have fixed waves.
func TestExpectedWave(t *testing.T) {
	t.Parallel()
	canaries := []string{"spec-compliance-review", "code-review",
		"jit-tests-review", "lessons-review", "documentation-review",
		"adversarial-review", "best-practices-review",
		"reuse-before-build", "stability-review", "tech-debt-review",
		"spec-depth-review", "consistency-review",
		"unfinished-work-review", "worked-example-review"}
	isCanary := map[string]bool{}
	for _, n := range canaries {
		isCanary[n] = true
		if got := expectedWave(n); got != "canary" {
			t.Errorf("%s wave = %q, want canary", n, got)
		}
	}
	for _, n := range allSkills() {
		want := "all"
		if builderNames[n] {
			want = "pin"
		} else if isCanary[n] {
			want = "canary"
		}
		if got := expectedWave(n); got != want {
			t.Errorf("%s wave = %q, want %q", n, got, want)
		}
	}
}

// A record from another tree, or a canary in the wrong wave, is
// refused at signing.
func TestReviewTreeAndWave(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "a", Waves: []string{"w"},
		Skills: skillRecords(t, dir, idx)}
	for i := range rev.Skills {
		if rev.Skills[i].Name != "code-review" {
			continue
		}
		rev.Skills[i].Tree = "other"
		if err := validateReviews(dir, idx, &rev); err == nil {
			t.Fatal("a record from another tree must be refused")
		}
		rev.Skills[i].Tree = TreeHash(idx)
		rev.Skills[i].Wave = "all"
		if err := validateReviews(dir, idx, &rev); err == nil {
			t.Fatal("a canary in the wrong wave must be refused")
		}
		return
	}
	t.Fatal("code-review is missing")
}

func fakeSkills() []SkillRecord {
	out := make([]SkillRecord, 0, len(allSkills()))
	for _, n := range allSkills() {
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
	for _, n := range allSkills() {
		writeAt(t, root, skillFile(n), "# "+n+"\n")
	}
}

func skillRecords(t *testing.T, root string, idx *Index) []SkillRecord {
	t.Helper()
	need := requiredFor(idx)
	var names []string
	for n := range need {
		if n != misraReview {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return buildRecordsFor(t, root, idx, names)
}

func allSkillRecords(t *testing.T, root string,
	idx *Index) []SkillRecord {
	t.Helper()
	return buildRecordsFor(t, root, idx, allSkills())
}

// oldSkillRecords is every record an older gate (A1A7 or before)
// could need: the 44 skills before the A1A8 canaries.
func oldSkillRecords(t *testing.T, root string,
	idx *Index) []SkillRecord {
	t.Helper()
	return buildRecordsFor(t, root, idx, gateA1A7Skills())
}

func buildRecordsFor(t *testing.T, root string, idx *Index,
	names []string) []SkillRecord {
	t.Helper()
	out := make([]SkillRecord, 0, len(names))
	tree := TreeHash(idx)
	files := make([]string, 0, len(names))
	for _, n := range names {
		files = append(files, skillFile(n))
	}
	// One cat-file batch for every skill file, not one git per file.
	bodies, err := readBlobs(root, idx, files)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		file := skillFile(n)
		sum := sha256.Sum256(bodies[file])
		h := hex.EncodeToString(sum[:])
		session := "s-" + n
		if n == "adversarial-review" {
			session = "s-adversarial"
		}
		out = append(out, SkillRecord{
			Name: n, File: file, Hash: h,
			Verdict: "PASS", Session: session,
			Tree: tree, Wave: expectedWave(n),
		})
	}
	return out
}

func writeSkillPins(t *testing.T, vault, root string) {
	t.Helper()
	var b strings.Builder
	for _, n := range allSkills() {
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

func TestMechanicalErrorRedactionAndFormatting(t *testing.T) {
	t.Parallel()
	const pfx = "mechanical checks failed; fix them before signing: "
	isPriv := func(p string) bool {
		return strings.Contains(p, "private.example")
	}
	cases := []struct {
		name string
		sens func(string) bool
		f    Finding
		want string
		bad  []string
	}{
		{
			"sensitive-line-and-fix", isPriv,
			Finding{"docs/private.example.md", 42, "bad", "edit priv"},
			pfx + "{PATH}:42: bad. fix: redacted",
			[]string{"private.example", "edit priv"},
		},
		{
			"sensitive-no-line-no-fix", isPriv,
			Finding{Path: "docs/private.example.md", Rule: "bad"},
			pfx + "{PATH}: bad",
			[]string{":0", ". fix:", "private.example"},
		},
		{
			"plain-no-line-no-fix", isPriv,
			Finding{Path: "docs/ok.md", Rule: "plain"},
			pfx + "docs/ok.md: plain",
			nil,
		},
		{
			"plain-line-and-fix", nil,
			Finding{"docs/ok.md", 7, "plain", "wrap the line"},
			pfx + "docs/ok.md:7: plain. fix: wrap the line",
			nil,
		},
	}
	for _, tc := range cases {
		r := &Report{Sensitive: tc.sens, Findings: []Finding{tc.f}}
		got := mechanicalError(r).Error()
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
		for _, s := range tc.bad {
			if strings.Contains(got, s) {
				t.Errorf("%s: %q leaked %q", tc.name, got, s)
			}
		}
	}
	t.Run("sign", checkSignRedactsSensitive)
}

func checkSignRedactsSensitive(t *testing.T) {
	dir := buildFixture(t)
	deny := filepath.Join(vaultPath(dir), "policy", "denylist.txt")
	writeFile(t, deny, "private.example\n")
	writeAt(t, dir, "private.example.txt", "\xEF\xBB\xBFhi\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{
		Author: "author",
		Waves:  []string{"w"},
		Skills: skillRecords(t, dir, idx),
	}
	raw, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	revPath := filepath.Join(t.TempDir(), "reviews.json")
	writeFile(t, revPath, string(raw))
	err = Sign(dir, idx, revPath)
	if err == nil {
		t.Fatal("Sign must fail on a sensitive mechanical finding")
	}
	msg := err.Error()
	for _, want := range []string{"{PATH}:1: ", ". fix: redacted"} {
		if !strings.Contains(msg, want) {
			t.Fatalf("Sign error %q missing %q", msg, want)
		}
	}
	for _, leak := range []string{"private.example", "remove the BOM"} {
		if strings.Contains(msg, leak) {
			t.Fatalf("Sign error %q leaked %q", msg, leak)
		}
	}
}
