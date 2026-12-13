// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"commit.gpgSign=false", "-c", "user.email=t@example.com", "-c",
		"user.name=t", "commit", "-q", "-m", msg)
}

// TC-169: a pushed commit's needed skills come from the paths it
// changed against its first parent; a root commit changes every path.
func TestLoadCommitChanged(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	writeAt(t, dir, "docs/b.md", "b\n")
	commitAll(t, dir, "two")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(idx.Changed, []string{"docs/b.md"}) {
		t.Fatalf("HEAD changed %v", idx.Changed)
	}
	if !idx.Paths["docs/a.md"] || !idx.Paths["docs/b.md"] {
		t.Fatal("the tree must hold both files")
	}
	root, err := LoadCommit(dir, "HEAD~1")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(root.Changed, []string{"docs/a.md"}) {
		t.Fatalf("the root commit changed %v", root.Changed)
	}
	if _, err := LoadCommit(dir, "nope"); err == nil {
		t.Fatal("a bad ref must fail")
	}
}

// TC-165, TC-170: signing and every receipt check refuse a receipt
// that lacks a needed skill, and name it.
func TestReceiptNeedsEverySkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeSkillPins(t, vaultPath(dir), dir)
	all := skillRecords(t, dir, idx)
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: all}
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatal(err)
	}
	var less []SkillRecord
	for _, s := range all {
		if s.Name != "security-review" {
			less = append(less, s)
		}
	}
	rev.Skills = less
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), "security-review") {
		t.Fatalf("signing must name the missing skill: %v", err)
	}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	err = Verify(dir, idx)
	if err == nil || !strings.Contains(err.Error(), "security-review") {
		t.Fatalf("the commit check must name the missing skill: %v",
			err)
	}
}

// TC-167: the MISRA review record counts as a reviewer with its own
// session, and it is pinned through the MISRA skill file. The change
// must trigger the MISRA review, since a record no gate needs is
// refused (spec 00 §3.3).
func TestReceiptMisraReviewRecord(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, dir, "engine_cuda/k.cu", "int x;\n")
	runGit(t, dir, "add", "engine_cuda/k.cu")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	writeSkillPins(t, vaultPath(dir), dir)
	recs := skillRecords(t, dir, idx)
	m := recs[0]
	for _, s := range recs {
		if s.Name == "misra-safety-rules" {
			m = s
		}
	}
	m.Name, m.Session, m.Wave = misraReview, "s-misra-review", "all"
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: append(recs, m)}
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatal(err)
	}
	rev.Skills[len(rev.Skills)-1].Session = "s-code-review"
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), "must be distinct") {
		t.Fatalf("the MISRA review must have its own session: %v", err)
	}
}

// TC-170: the push check reads each pushed commit's own change, so a
// receipt that lacks a needed skill blocks the push and names it.
func TestVerifyRefNeedsEverySkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeSkillPins(t, vaultPath(dir), dir)
	all := skillRecords(t, dir, idx)
	key := []byte(strings.Repeat("k", 32))
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: all[:len(all)-1]}
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	last := all[len(all)-1].Name
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), last) {
		t.Fatalf("the push check must name %s: %v", last, err)
	}
	rev.Skills = all
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatal(err)
	}
}

// drop returns the records without the named one.
func drop(all []SkillRecord, name string) []SkillRecord {
	var out []SkillRecord
	for _, s := range all {
		if s.Name != name {
			out = append(out, s)
		}
	}
	return out
}

// TC-133, TC-165: a docs change on top of a commit is signed and
// verified with its scoped skills (13: 6 builders, 6 canaries,
// documentation); missing a needed skill or adding an unneeded domain
// skill is refused by name.
func TestReceiptDocsOnlyChange(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "docs/a.md", "a\n")
	runGit(t, dir, "add", "docs/a.md")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	need := requiredFor(idx)
	if len(need) != 13 {
		t.Fatalf("a docs change needs 13 skills, got %d", len(need))
	}
	recs := skillRecords(t, dir, idx)
	rev := Reviews{Author: "author", Waves: []string{"r"}, Skills: recs}
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, rev, key); err != nil {
		t.Fatal(err)
	}
	if err := Verify(dir, idx); err != nil {
		t.Fatal(err)
	}
	commitAll(t, dir, "docs")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the push check must accept the scoped 13: %v", err)
	}
	for _, name := range []string{"documentation-review",
		"documentation"} {
		rev.Skills = drop(recs, name)
		err = validateReviews(dir, idx, &rev)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("signing must name %s: %v", name, err)
		}
	}
	for _, s := range allSkillRecords(t, dir, idx) {
		if s.Name == "database-review" {
			rev.Skills = append(slices.Clone(recs), s)
			break
		}
	}
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(),
		`"database-review" was not needed by gate A1A6`) {
		t.Fatalf("unneeded domain skill must be refused: %v", err)
	}
}

// writeOldReceipt writes a receipt the older gate would have written:
// gate version A1A2, the 18 skills only, and no tree or wave on any
// record (spec 00 §3.3).
func writeOldReceipt(t *testing.T, dir string, idx *Index,
	recs []SkillRecord) {
	t.Helper()
	rec := Receipt{Tree: TreeHash(idx), Verdict: "PASS",
		Author: "author", Gate: legacyGate, Platform: "x",
		Waves: []string{"r"}}
	for _, s := range recs {
		s.Tree, s.Wave = "", ""
		if slices.Contains(skillNames, s.Name) {
			rec.Skills = append(rec.Skills, s)
		}
	}
	rec.MAC = macHex([]byte(strings.Repeat("k", 32)), rec.canonical())
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, filepath.Dir(receiptPath(dir, rec.Tree)),
		filepath.Base(receiptPath(dir, rec.Tree)), string(data))
}

// TC-171, E-102: a commit at or before the receipt-format baseline is
// checked by the older gate's rule; a later one is stale.
func TestVerifyRefOldReceipt(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeOldReceipt(t, dir, idx, allSkillRecords(t, dir, idx))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("no baseline: want stale, got %v", err)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an old commit must pass by the old rule: %v", err)
	}
	writeAt(t, dir, "docs/b.md", "b\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeOldReceipt(t, dir, next, allSkillRecords(t, dir, next))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("a commit after the baseline must be stale: %v", err)
	}
	head = strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD~1"); err != nil {
		t.Fatalf("a commit before the baseline is old: %v", err)
	}
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt", "x")
	if err := VerifyRef(dir, "HEAD~1"); !errors.Is(err, errStale) {
		t.Fatalf("a bad baseline must not count: %v", err)
	}
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	writeAt(t, dir, ".git/info/grafts", "\n")
	if err := VerifyRef(dir, "HEAD~1"); !errors.Is(err, errStale) {
		t.Fatalf("with grafts, no commit counts as old: %v", err)
	}
}

// E-102: an old receipt still needs every one of the 18 skills.
func TestVerifyRefOldReceiptIncomplete(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeOldReceipt(t, dir, idx, drop(allSkillRecords(t, dir, idx),
		skillNames[0]))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), skillNames[0]) {
		t.Fatalf("an old receipt with 17 skills must be refused: %v", err)
	}
}

// E-104: an amend that adds a docs edit to a CUDA commit is judged at
// push against the real parent, so it still needs the MISRA review.
func TestLoadCommitAmend(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "engine_cuda/k.cu", "int x;\n")
	commitAll(t, dir, "cuda")
	writeAt(t, dir, "docs/a.md", "a\n")
	runGit(t, dir, "add", "docs/a.md")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(idx)[misraReview] != "" {
		t.Fatal("the staged edit alone does not touch engine_cuda/")
	}
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"user.email=t@example.com", "-c", "user.name=t", "commit", "-q",
		"--amend", "--no-edit")
	pushed, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(pushed)[misraReview] == "" {
		t.Fatalf("the push check must see the CUDA file: %v",
			pushed.Changed)
	}
}

// E-105: a local diff.ignoreSubmodules setting cannot hide a submodule
// pointer change from the push check. A bad ref is an error.
func TestLoadCommitSubmoduleAndBadRef(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"user.email=t@example.com", "-c", "user.name=t", "commit", "-q",
		"-m", "sub")
	runGit(t, dir, "config", "diff.ignoreSubmodules", "all")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(idx.Changed, "sub") {
		t.Fatalf("the submodule change must be listed: %v", idx.Changed)
	}
	if _, err := LoadCommit(dir, "no-such-ref"); err == nil {
		t.Fatal("a bad ref must be an error")
	}
}

// E-103: a grafts file can change a commit's parents, so the change is
// not known and every skill and the MISRA review are needed.
func TestLoadCommitGrafts(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	writeAt(t, dir, ".git/info/grafts", "\n")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Changed != nil || len(requiredFor(idx)) != 45 {
		t.Fatalf("grafts must make the change unknown: %v", idx.Changed)
	}
}

func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git",
		append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}
