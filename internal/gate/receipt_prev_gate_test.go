// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// The previous gate needs the frozen 42 skills whatever changes, and
// the MISRA review for its triggers, including a submodule alone.
func TestVerifyRefPreviousNeed(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		idx   *Index
		want  bool
		wantN int
	}{
		{"docs change", &Index{Changed: []string{"docs/a.md"}},
			false, 42},
		{"new submodule", &Index{Changed: []string{"sub"},
			Modes: map[string]string{"sub": "160000"}}, true, 43},
		{"old submodule", &Index{Changed: []string{"sub"},
			Entries: []Entry{{Path: "sub",
				OldMode: "160000"}},
			oldLinks: map[string]bool{"sub": true}}, true, 43},
	} {
		need := previousNeed(c.idx)
		if len(need) != c.wantN {
			t.Fatalf("%s: %d skills, want %d", c.name, len(need),
				c.wantN)
		}
		if scalability := need["scalability-review"]; scalability != "" {
			t.Fatalf("%s: the previous gate needs no %s",
				c.name, "scalability-review")
		}
		got := need[misraReview] != ""
		if got != c.want {
			t.Errorf("%s: MISRA need is %v, want %v (%q)",
				c.name, got, c.want, need[misraReview])
		}
	}
}

// prevSkills stays frozen at the 42 skills the A1A4 gate needed: every
// current skill except scalability-review and wordpress-connector-review.
func TestPrevSkillsFrozen(t *testing.T) {
	t.Parallel()
	have := prevSkills()
	if len(have) != 42 {
		t.Fatalf("the previous gate needs 42 skills, got %d", len(have))
	}
	seen := map[string]bool{}
	for _, s := range have {
		if s == "scalability-review" ||
			s == "wordpress-connector-review" || seen[s] {
			t.Fatalf("bad previous skill list: %q", s)
		}
		seen[s] = true
		if !knownSkill(s) {
			t.Fatalf("unknown previous skill: %q", s)
		}
	}
	var missing []string
	for _, s := range gateA1A7Skills() {
		if !seen[s] {
			missing = append(missing, s)
		}
	}
	if !slices.Equal(missing, []string{"scalability-review",
		"wordpress-connector-review"}) {
		t.Fatalf("the frozen list must omit only A1A5/A1A6 additions: %v",
			missing)
	}
}

// gateA1A5Skills stays frozen at the 43 skills gate A1A5 needed.
func TestGateA1A5SkillsFrozen(t *testing.T) {
	t.Parallel()
	have := gateA1A5Skills()
	if len(have) != 43 {
		t.Fatalf("gate A1A5 needs 43 skills, got %d", len(have))
	}
	seen := map[string]bool{}
	for _, s := range have {
		if s == "wordpress-connector-review" || seen[s] {
			t.Fatalf("bad A1A5 skill list: %q", s)
		}
		seen[s] = true
	}
}

// TestVerifyRefGateA1A5Receipt verifies an A1A5 receipt at the
// baseline passes and one after the baseline is stale.
func TestVerifyRefGateA1A5Receipt(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeA1A5Receipt(t, dir, idx, oldSkillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A5 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeA1A5Receipt(t, dir, next, oldSkillRecords(t, dir, next))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A5 receipt after baseline is stale: %v", err)
	}
}

// TC-183, E-102: a failing A1A5 receipt at the baseline is refused and
// names the missing or extra skill (never errStale); CUDA needs MISRA.
func TestVerifyRefGateA1A5Failures(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	all := oldSkillRecords(t, dir, idx)
	var missingScal []SkillRecord
	var extraWP []SkillRecord
	for _, s := range all {
		if s.Name != "wordpress-connector-review" {
			extraWP = append(extraWP, s)
			if s.Name != "scalability-review" {
				missingScal = append(missingScal, s)
			}
		}
	}
	writeA1A5Receipt(t, dir, idx, missingScal)
	err = VerifyRef(dir, "HEAD")
	if err == nil || errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "scalability-review") {
		t.Fatalf("missing scalability-review refusal = %v", err)
	}
	for _, s := range all {
		if s.Name == "wordpress-connector-review" {
			extraWP = append(extraWP, s)
		}
	}
	writeRawReceipt(t, dir, Receipt{Tree: TreeHash(idx),
		Verdict: "PASS", Author: "author", Gate: gateA1A5,
		Platform: "x", Waves: []string{"r"}, Skills: extraWP})
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(),
		"wordpress-connector-review") ||
		!strings.Contains(err.Error(), gateA1A5) {
		t.Fatalf("extra WP record under A1A5 refusal = %v", err)
	}
}

func TestVerifyRefGateA1A5Cuda(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "engine_cuda/k.cu", "int x;\n")
	commitAll(t, dir, "cuda")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	recs := oldSkillRecords(t, dir, idx)
	writeA1A5Receipt(t, dir, idx, recs)
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("A1A5 CUDA without MISRA must refuse: %v", err)
	}
	writeA1A5Receipt(t, dir, idx, append(recs, misraRecord(t, dir, idx)))
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("A1A5 CUDA with MISRA must pass: %v", err)
	}
}

func TestVerifyRefGateA1A5TreeWave(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	var base []SkillRecord
	for _, s := range oldSkillRecords(t, dir, idx) {
		if s.Name != "wordpress-connector-review" {
			base = append(base, s)
		}
	}
	for _, mod := range []func(*SkillRecord){
		func(s *SkillRecord) { s.Tree = "" },
		func(s *SkillRecord) { s.Wave = "" },
		func(s *SkillRecord) { s.Tree, s.Wave = "", "" },
	} {
		recs := slices.Clone(base)
		for i := range recs {
			if recs[i].Name == "code-review" {
				mod(&recs[i])
			}
		}
		writeRawReceipt(t, dir, Receipt{Tree: TreeHash(idx),
			Verdict: "PASS", Author: "author", Gate: gateA1A5,
			Platform: "x", Waves: []string{"r"}, Skills: recs})
		err := VerifyRef(dir, "HEAD")
		if err == nil || !strings.Contains(err.Error(),
			"has no reviewed tree or wave") {
			t.Fatalf("A1A5 missing tree/wave must refuse: %v", err)
		}
	}
}

// TC-171, E-102: an A1A4 receipt holds the 42 skills with tree and
// wave. It passes at the baseline and is stale after it.
func TestVerifyRefPrevGateReceipt(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePreviousReceipt(t, dir, idx, oldSkillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A4 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writePreviousReceipt(t, dir, next, oldSkillRecords(t, dir, next))
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A4 receipt after the baseline is stale: %v", err)
	}
}

// E-102: an A1A4 receipt that lacks one of the 42 skills names that
// skill, not "stale".
func TestVerifyRefPrevGateNamesSkill(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	recs := drop(oldSkillRecords(t, dir, idx), "tdd-review")
	writePreviousReceipt(t, dir, idx, recs)
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "tdd-review") {
		t.Fatalf("want the missing skill named, not stale: %v", err)
	}
}

// E-102: the A1A4 gate needed the MISRA review for a new submodule,
// so an old receipt without that record is refused and names it; with
// the record it passes.
func TestVerifyRefPrevGateSubmodule(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	commitTree(t, dir, "sub")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if requiredFor(idx)[misraReview] == "" {
		t.Fatal("this commit must need the MISRA review today")
	}
	writePreviousReceipt(t, dir, idx, oldSkillRecords(t, dir, idx))
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	err = VerifyRef(dir, "HEAD")
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("an A1A4 receipt without %s must be refused: %v",
			misraReview, err)
	}
	writePreviousReceipt(t, dir, idx,
		append(oldSkillRecords(t, dir, idx),
			misraRecord(t, dir, idx)))
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("the MISRA record must make it pass: %v", err)
	}
}
