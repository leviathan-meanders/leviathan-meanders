// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"strings"
	"testing"
)

// TC-226, E-102: an A1A8 receipt passes at the receipt-format
// baseline, names a missing record there, refuses a record only A1A9
// needs, and is stale after the baseline.
func TestVerifyRefGateA1A8Receipt(t *testing.T) {
	t.Parallel()
	dir, idx := legacyBaselineFixture(t)
	need := gateA1A8Need(idx)
	if _, ok := need[specDepthSkill]; ok {
		t.Fatalf("gate A1A8 must not need %s", specDepthSkill)
	}
	drop := "code-review"
	if _, ok := need[drop]; !ok {
		t.Fatalf("gate A1A8 must need %s here", drop)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A8, need: need, drop: drop})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), drop) {
		t.Fatalf("a missing A1A8 record must be named: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A8, need: need, add: specDepthSkill})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		!strings.Contains(err.Error(), specDepthSkill) ||
		!strings.Contains(err.Error(), "gate "+gateA1A8) {
		t.Fatalf("an A1A9-only record must be refused: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A8, need: need})
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A8 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: next,
		gateVer: gateA1A8, need: gateA1A8Need(next)})
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A8 receipt after the baseline is stale: %v", err)
	}
}

// An A1A9 receipt missing spec-depth-review is refused and names it;
// the same receipt with every needed record passes.
func TestA1A9ReceiptNeedsSpecDepth(t *testing.T) {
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
	if need[specDepthSkill] == "" {
		t.Fatalf("a docs change must need %s", specDepthSkill)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateVersion, need: need})
	if err := Verify(dir, idx); err != nil {
		t.Fatalf("a full A1A9 receipt must pass: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateVersion, need: need, drop: specDepthSkill})
	err = Verify(dir, idx)
	if err == nil || errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), specDepthSkill) {
		t.Fatalf("an A1A9 receipt without %s must be named: %v",
			specDepthSkill, err)
	}
}

// The frozen skill lists keep their old sizes: gate A1A7 knew 44
// skills, gate A1A8 knew 48, and the current gate knows 52.
func TestSkillListsFrozen(t *testing.T) {
	t.Parallel()
	if n := len(gateA1A7Skills()); n != 44 {
		t.Errorf("gate A1A7 knew 44 skills, got %d", n)
	}
	if n := len(gateA1A8Skills()); n != 48 {
		t.Errorf("gate A1A8 knew 48 skills, got %d", n)
	}
	if n := len(allSkills()); n != 52 {
		t.Errorf("the current gate knows 52 skills, got %d", n)
	}
}
