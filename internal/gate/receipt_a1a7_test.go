// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"strings"
	"testing"
)

// TC-223, E-102: an A1A7 receipt passes at the receipt-format
// baseline, names a missing record there, refuses a canary record
// that only A1A8 needs and a record with no tree or wave, and is
// stale after the baseline.
func TestVerifyRefGateA1A7Receipt(t *testing.T) {
	t.Parallel()
	dir, idx := legacyBaselineFixture(t)
	need := gateA1A7Need(idx)
	drop := "code-review"
	if _, ok := need[drop]; !ok {
		t.Fatalf("gate A1A7 must need %s here", drop)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A7, need: need, drop: drop})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		errors.Is(err, errStale) ||
		!strings.Contains(err.Error(), drop) {
		t.Fatalf("a missing A1A7 record must be named: %v", err)
	}
	extra := "best-practices-review"
	if _, ok := need[extra]; ok {
		t.Fatalf("gate A1A7 must not need %s", extra)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A7, need: need, add: extra})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		!strings.Contains(err.Error(), extra) ||
		!strings.Contains(err.Error(), "gate "+gateA1A7) {
		t.Fatalf("an A1A8-only record must be refused: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A7, need: need,
		edit: func(r []SkillRecord) {
			r[0].Tree, r[0].Wave = "", ""
		}})
	if err := VerifyRef(dir, "HEAD"); err == nil ||
		!strings.Contains(err.Error(), "no reviewed tree or wave") {
		t.Fatalf("a record with no tree or wave must fail: %v", err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: idx,
		gateVer: gateA1A7, need: need})
	if err := VerifyRef(dir, "HEAD"); err != nil {
		t.Fatalf("an A1A7 receipt at the baseline must pass: %v", err)
	}
	writeAt(t, dir, "docs/c.md", "c\n")
	commitAll(t, dir, "new")
	next, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	writeGateReceipt(t, receiptSpec{dir: dir, idx: next,
		gateVer: gateA1A7, need: gateA1A7Need(next)})
	if err := VerifyRef(dir, "HEAD"); !errors.Is(err, errStale) {
		t.Fatalf("an A1A7 receipt after the baseline is stale: %v", err)
	}
}
