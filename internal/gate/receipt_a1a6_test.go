// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"sort"
	"strings"
	"testing"
)

// receiptSpec describes a signed gate receipt built for tests.
type receiptSpec struct {
	dir     string
	idx     *Index
	gateVer string
	need    map[string]string
	drop    string
	add     string
	edit    func([]SkillRecord)
}

// writeGateReceipt writes a receipt for spec.idx under spec.gateVer
// covering spec.need minus spec.drop plus spec.add. When spec.edit is
// set, it mutates the built records before signing.
func writeGateReceipt(t *testing.T, spec receiptSpec) {
	t.Helper()
	var names []string
	for n := range spec.need {
		if n != misraReview && n != spec.drop {
			names = append(names, n)
		}
	}
	if spec.add != "" {
		names = append(names, spec.add)
	}
	sort.Strings(names)
	recs := buildRecordsFor(t, spec.dir, spec.idx, names)
	if spec.edit != nil {
		spec.edit(recs)
	}
	writeRawReceipt(t, spec.dir, Receipt{Tree: TreeHash(spec.idx),
		Verdict: "PASS", Author: "author", Gate: spec.gateVer,
		Platform: "x", Waves: []string{"r"}, Skills: recs})
}

// legacyBaselineFixture commits a gate-code change and sets the
// receipt-format baseline at it, placing legacy receipts in window.
func legacyBaselineFixture(t *testing.T) (string, *Index) {
	t.Helper()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "internal/gate/x.go", "package gate\n")
	commitAll(t, dir, "old")
	idx, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-format-baseline.txt",
		head+"\n")
	return dir, idx
}

// TC-223: gate A1A6's frozen rules keep their old counts, and gate
// A1A7 needs fewer reviewers for the same gate-code path.
func TestGateA1A6NeedFrozen(t *testing.T) {
	t.Parallel()
	for p, want := range map[string]int{
		"docs/user-manual.md":   14,
		"README.md":             13,
		"internal/gate/text.go": 21,
	} {
		got := len(gateA1A6Need(&Index{Changed: []string{p}}))
		if got != want {
			t.Errorf("A1A6 %s: got %d skills, want %d", p, got, want)
		}
	}
	old := gateA1A6Need(&Index{Changed: []string{"internal/gate/x.go"}})
	now := gateA1A7Need(&Index{Changed: []string{"internal/gate/x.go"}})
	if len(now) >= len(old) {
		t.Errorf("A1A7 must need fewer skills: %d vs %d", len(now),
			len(old))
	}
}

// TC-223, E-102: an A1A6 receipt passes at the receipt-format
// baseline, names a missing record there, and is stale after it.
func TestVerifyRefGateA1A6Receipt(t *testing.T) {
	t.Parallel()
	dir, idx := legacyBaselineFixture(t)
	need := gateA1A6Need(idx)
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A6, need: need,
		drop: "policy-guardrail-review"})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "policy-guardrail-review") {
		t.Fatalf("a missing A1A6 record must be named: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A6, need: need})
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A6 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: next,
		gateVer: gateA1A6, need: gateA1A6Need(next)})
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A6 receipt after the baseline is stale: %v", err)
	}
}
