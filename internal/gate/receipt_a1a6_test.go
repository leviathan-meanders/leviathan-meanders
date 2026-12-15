// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"sort"
	"strings"
	"testing"
)

// writeA1A6Receipt writes the receipt gate A1A6 wrote for idx: a
// record for each skill its frozen path rules needed, minus drop.
func writeA1A6Receipt(t *testing.T, dir string, idx *Index,
	drop string) {
	t.Helper()
	var names []string
	for n := range gateA1A6Need(idx) {
		if n != misraReview && n != drop {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	writeRawReceipt(t, dir, Receipt{Tree: TreeHash(idx),
		Verdict: "PASS", Author: "author", Gate: gateA1A6,
		Platform: "x", Waves: []string{"r"},
		Skills: buildRecordsFor(t, dir, idx, names)})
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
	now := requiredSkills([]string{"internal/gate/x.go"})
	if len(now) >= len(old) {
		t.Errorf("A1A7 must need fewer skills: %d vs %d", len(now),
			len(old))
	}
}

// TC-223, E-102: an A1A6 receipt passes at the receipt-format
// baseline, names a missing record there, and is stale after it.
func TestVerifyRefGateA1A6Receipt(t *testing.T) {
	t.Parallel()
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
	writeA1A6Receipt(t, dir, idx, "policy-guardrail-review")
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), "policy-guardrail-review") {
		t.Fatalf("a missing A1A6 record must be named: %v", err)
	}
	writeA1A6Receipt(t, dir, idx, "")
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A6 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeA1A6Receipt(t, dir, next, "")
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A6 receipt after the baseline is stale: %v", err)
	}
}
