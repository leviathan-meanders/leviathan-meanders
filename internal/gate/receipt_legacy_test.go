// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
)

// writeA1A5Receipt writes the receipt gate A1A5 wrote: all 43
// skills (without wordpress-connector-review), with tree and wave.
func writeA1A5Receipt(t *testing.T, dir string, idx *Index,
	recs []SkillRecord) {
	t.Helper()
	rec := Receipt{Tree: TreeHash(idx), Verdict: "PASS",
		Author: "author", Gate: gateA1A5, Platform: "x",
		Waves: []string{"r"}}
	for _, s := range recs {
		if s.Name == "wordpress-connector-review" {
			continue
		}
		rec.Skills = append(rec.Skills, s)
	}
	writeRawReceipt(t, dir, rec)
}

// writePreviousReceipt writes the receipt the previous gate wrote:
// A1A4, all 42 skills, with tree and wave on every record.
func writePreviousReceipt(t *testing.T, dir string, idx *Index,
	recs []SkillRecord) {
	t.Helper()
	rec := Receipt{Tree: TreeHash(idx), Verdict: "PASS",
		Author: "author", Gate: previousGate, Platform: "x",
		Waves: []string{"r"}}
	for _, s := range recs {
		if s.Name == "scalability-review" ||
			s.Name == "wordpress-connector-review" {
			continue
		}
		rec.Skills = append(rec.Skills, s)
	}
	writeRawReceipt(t, dir, rec)
}

// writePrevPrevReceipt writes the receipt the older gate wrote:
// A1A3, all 42 skills, and no tree or wave on any record.
func writePrevPrevReceipt(t *testing.T, dir string, idx *Index,
	recs []SkillRecord) {
	t.Helper()
	rec := Receipt{Tree: TreeHash(idx), Verdict: "PASS",
		Author: "author", Gate: prevPrevGate, Platform: "x",
		Waves: []string{"r"}}
	for _, s := range recs {
		if s.Name == "scalability-review" ||
			s.Name == "wordpress-connector-review" {
			continue
		}
		s.Tree, s.Wave = "", ""
		rec.Skills = append(rec.Skills, s)
	}
	writeRawReceipt(t, dir, rec)
}

// TC-171, E-102: an A1A3 receipt (prevPrevGate) holds the 42 skills
// and no tree or wave. It passes at the baseline and is stale after it.
func TestVerifyRefPreviousReceipt(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePrevPrevReceipt(t, dir, idx, allSkillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A3 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePrevPrevReceipt(t, dir, next, allSkillRecords(t, dir, next))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A3 receipt after the baseline is stale: %v", err)
	}
}

// TC-171, E-102: the A1A3 gate (prevPrevGate) did not ask for the
// MISRA review for a submodule alone, so an old commit that changed
// one still passes.
func TestVerifyRefPreviousSubmodule(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"commit.gpgSign=false", "-c", "user.email=t@example.com", "-c",
		"user.name=t", "commit", "-q", "-m", "sub")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(idx)[misraReview] == "" {
		t.Fatal("this commit must need the MISRA review today")
	}
	writePrevPrevReceipt(t, dir, idx, allSkillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the A1A3 rule must accept it: %v", err)
	}
}

// TC-167: a new or a removed submodule pointer may point at CUDA code,
// so signing needs the MISRA review record for both.
func TestReceiptNeedsMisraForSubmodule(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if idx.oldLinks["sub"] {
		t.Fatal("a new submodule is not an old link")
	}
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: skillRecords(t, dir, idx)}
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("a new submodule must need %s: %v", misraReview, err)
	}
	rev.Skills = append(rev.Skills, misraRecord(t, dir, idx))
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatalf("the MISRA review must make it signable: %v", err)
	}
	runGit(t, dir, "-c", "core.hooksPath=/dev/null", "-c",
		"commit.gpgSign=false", "-c", "user.email=t@example.com", "-c",
		"user.name=t", "commit", "-q", "-m", "sub")
	runGit(t, dir, "update-index", "--force-remove", "sub")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !idx.oldLinks["sub"] {
		t.Fatalf("a removed submodule must count as an old link: %v",
			idx.Changed)
	}
	rev.Skills = skillRecords(t, dir, idx)
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("a removed submodule must need %s: %v", misraReview, err)
	}
	rev.Skills = append(rev.Skills, misraRecord(t, dir, idx))
	if err := validateReviews(dir, idx, &rev); err != nil {
		t.Fatalf("the MISRA review must make it signable: %v", err)
	}
}

// A nil index fails closed: the change is not known.
func TestMisraWhyNilIndex(t *testing.T) {
	t.Parallel()
	if misraWhy(nil) != needAll {
		t.Fatal("a nil index must fail closed")
	}
	if previousMisraWhy(nil) != needAll {
		t.Fatal("a nil index must fail closed for the older gate")
	}
	if got := requiredFor(nil); len(got) != 45 ||
		got[misraReview] != needAll {
		t.Fatalf("a nil index needs 44 skills and the MISRA review, "+
			"got %d", len(got))
	}
}

// E-102: the older gate needed the 42 skills and the MISRA review
// for the triggers it had, but not for a 160000 submodule alone.
func TestVerifyRefPrevPrevNeed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		idx   *Index
		want  bool
		wantN int
	}{
		{"docs change", &Index{Changed: []string{"docs/a.md"}},
			false, 42},
		{"unknown paths", &Index{}, true, 43},
		{"too many paths",
			&Index{Changed: make([]string, maxNeedPaths+1)}, true,
			43},
		{"cuda path",
			&Index{Changed: []string{"engine_cuda/k.cu"}}, true, 43},
		{"doubtful path",
			&Index{Changed: []string{"ENGINE~1/k.cu"}}, true, 43},
		{"new link", &Index{Changed: []string{"docs/l"},
			Modes: map[string]string{"docs/l": "120000"}}, true,
			43},
		{"old link", &Index{Changed: []string{"docs/l"},
			Entries: []Entry{{Path: "docs/l",
				OldMode: "120000"}}}, true, 43},
		{"new submodule", &Index{Changed: []string{"sub"},
			Modes: map[string]string{"sub": "160000"}}, false, 42},
		{"old submodule", &Index{Changed: []string{"sub"},
			Entries: []Entry{{Path: "sub",
				OldMode: "160000"}}}, false, 42},
	} {
		need := prevPrevNeed(c.idx)
		if len(need) != c.wantN {
			t.Fatalf("%s: %d skills, want %d", c.name, len(need),
				c.wantN)
		}
		got := need[misraReview] != ""
		if got != c.want {
			t.Errorf("%s: MISRA need is %v, want %v (%q)",
				c.name, got, c.want, need[misraReview])
		}
	}
}

// E-102: an A1A3 receipt (prevPrevGate) that lacks one of the 42
// skills names that skill, not "stale".
func TestVerifyRefPreviousNamesSkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	recs := drop(allSkillRecords(t, dir, idx), "tdd-review")
	writePrevPrevReceipt(t, dir, idx, recs)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "tdd-review") {
		t.Fatalf("want the missing skill named, not stale: %v", err)
	}
}

// E-102: the A1A3 gate (prevPrevGate) needed the MISRA review for
// CUDA code, so an old receipt without that record is refused and
// names it.
func TestVerifyRefPreviousCuda(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "engine_cuda/k.cu", "int x;\n")
	commitAll(t, dir, "cuda")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(idx)[misraReview] == "" {
		t.Fatal("this commit must need the MISRA review today")
	}
	recs := allSkillRecords(t, dir, idx)
	writePrevPrevReceipt(t, dir, idx, recs)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("an A1A3 receipt without %s must be refused: %v",
			misraReview, err)
	}
	writePrevPrevReceipt(t, dir, idx,
		append(recs, misraRecord(t, dir, idx)))
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the MISRA record must make it pass: %v", err)
	}
}

// E-102: the A1A3 gate (prevPrevGate) needed the MISRA review for
// a 120000 link, for a new one and for one that was a link before.
// git plumbing builds the symlink, so the test also runs on Windows.
func TestVerifyRefPreviousSymlink(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	blob := hashBlob(t, dir, "docs/a.md\n")
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"120000,"+blob+",docs/link")
	commitTree(t, dir, "link")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if idx.Modes["docs/link"] != "120000" {
		t.Fatalf("the new link mode is %q", idx.Modes["docs/link"])
	}
	checkPreviousLink(t, dir, idx, "an A1A3 receipt for a new link")
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"100644,"+hashBlob(t, dir, "plain\n")+",docs/link")
	commitTree(t, dir, "unlink")
	idx, err = LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	checkPreviousLink(t, dir, idx, "an A1A3 receipt for an old link")
}

// checkPreviousLink proves one A1A3 receipt for a 120000 link: refused
// without the MISRA review, and accepted with it.
func checkPreviousLink(t *testing.T, dir string, idx *Index, what string) {
	t.Helper()
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	recs := allSkillRecords(t, dir, idx)
	writePrevPrevReceipt(t, dir, idx, recs)
	err := VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("%s without %s must be refused: %v", what,
			misraReview, err)
	}
	writePrevPrevReceipt(t, dir, idx,
		append(recs, misraRecord(t, dir, idx)))
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the MISRA record must make %s pass: %v", what, err)
	}
}

// commitTree commits the current index on top of HEAD through git
// plumbing, so a cached entry no checkout would create, such as a
// 120000 link, can still be committed on Windows.
func commitTree(t *testing.T, dir, msg string) {
	t.Helper()
	tree := strings.TrimSpace(gitOut(t, dir, "write-tree"))
	parent := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	commit := strings.TrimSpace(gitOut(t, dir, "commit-tree", tree,
		"-p", parent, "-m", msg))
	runGit(t, dir, "update-ref", "HEAD", commit)
}

// hashBlob writes body as a blob and returns its object ID.
func hashBlob(t *testing.T, dir, body string) string {
	t.Helper()
	cmd := exec.Command("git", "-C", dir, "hash-object", "-w",
		"--stdin")
	cmd.Stdin = strings.NewReader(body)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git hash-object: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}

// misraRecord is the MISRA review record for the staged tree.
func misraRecord(t *testing.T, dir string, idx *Index) SkillRecord {
	t.Helper()
	for _, s := range allSkillRecords(t, dir, idx) {
		if s.Name == "misra-safety-rules" {
			s.Name, s.Session = misraReview, "s-misra-review"
			s.Wave = expectedWave(misraReview)
			return s
		}
	}
	t.Fatal("misra-safety-rules is missing")
	return SkillRecord{}
}
