// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"sort"
)

// This file is the one skill list (spec 00 §3.2, REQ-00-112). Every
// commit runs the 6 pin builders, the 14 canaries, and path-scoped
// follow-on reviewers (Medium profile; owner decision, 2026-12-13),
// keeping all 52 skills required for releases or fail-closed paths.
// A change to CUDA code, a changed link, or a change whose paths cannot
// be trusted or read also needs the misra-safety-rules/review record.
//
// Example: a typo fix in docs/user-manual.md needs 22 skills (6
// builders, 14 canaries, documentation, operator-ux-review).

// processSkills run alongside domain skills (spec 00 §3.2).
var processSkills = []string{"separation-of-concerns", "documentation"}

// specDepthSkill is the spec reviewer gate A1A9 added (owner,
// 2026-12-16): it reads every spec file in full on every change.
const specDepthSkill = "spec-depth-review"

// qualityCanaries are the three mandatory canaries the owner added
// later on 2026-12-16 to catch messy agent work (spec 00 REQ-00-167):
// drift between files, wrong worked examples, and unfinished work.
var qualityCanaries = []string{
	"consistency-review", "unfinished-work-review",
	"worked-example-review",
}

// canaryAddSkills are the four mandatory canaries the owner added on
// 2026-12-15 (spec 00 §3.2): woken on every change, strong model.
var canaryAddSkills = []string{
	"best-practices-review", "reuse-before-build",
	"stability-review", "tech-debt-review",
}

// domainSkills are the other 24 skill folders in .opencode/skills/.
// TestSkillMapCoversEverySkill keeps the 52 equal to the folders.
var domainSkills = []string{
	"accessibility-i18n-review", "api-contract-review",
	"caching-consistency-review", "candidate-evolution",
	"concurrency-idempotency-review", "database-review",
	"documentation-review", "frontend-state-review",
	"fuzz-parser-review", "jit-tests-review", "lessons-review",
	"ml-ranking-eval-review", "observability-review",
	"operator-ux-review", "policy-guardrail-review",
	"privacy-redaction-review", "qa-review", "scalability-review",
	"storage-backup-review",
	"supply-chain-license-review", "tdd-review",
	"web-app-runtime-review", "wordpress-connector-review",
	"xenforo-connector-review",
}

// misraReview is the one allowed second record for a skill (§3.3).
const misraReview = "misra-safety-rules/review"

// allSkills lists every skill the gate knows: the 48 of gate A1A8 and
// spec-depth-review and the three quality canaries, 52 in all. A
// release or fail-closed change needs every one (spec 00 REQ-00-005,
// REQ-00-024, REQ-00-026).
func allSkills() []string {
	out := append(gateA1A8Skills(), specDepthSkill)
	return append(out, qualityCanaries...)
}

// gateA1A8Skills is the 48 skills gate A1A8 knew: the 44 skills of
// gate A1A7 plus the four canaries added for A1A8. A test keeps it at
// 48.
func gateA1A8Skills() []string {
	return append(gateA1A7Skills(), canaryAddSkills...)
}

// gateA1A7Skills is the 44 skills gates A1A6 and A1A7 knew: every
// skill except the eight canaries added after gate A1A7 (the four
// for A1A8, spec-depth-review, and the three quality canaries). A
// test keeps it at 44.
func gateA1A7Skills() []string {
	out := append([]string{}, skillNames...)
	return append(append(out, processSkills...), domainSkills...)
}

// missingSkill names the first needed skill, in a fixed order, that
// has no PASS record, with the reason it is needed. It returns nil
// when every needed skill passed.
func missingSkill(need map[string]string, seen map[string]bool) error {
	names := make([]string, 0, len(need))
	for n := range need {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !seen[n] {
			return fmt.Errorf("skill %q has no PASS record; it is "+
				"needed because %s", n, need[n])
		}
	}
	return nil
}

// knownSkill reports whether the gate knows a skill record name.
func knownSkill(name string) bool {
	if name == misraReview {
		return true
	}
	for _, n := range allSkills() {
		if n == name {
			return true
		}
	}
	return false
}
