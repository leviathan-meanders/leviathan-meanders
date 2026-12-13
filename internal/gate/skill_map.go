// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"sort"
)

// This file is the one skill list (spec 00 §3.2, REQ-00-112). Every
// commit runs the 6 pin builders, the 6 core canaries, and path-scoped
// follow-on reviewers (Medium profile; owner decision, 2026-12-13),
// keeping all 44 skills required for releases or fail-closed paths.
// A change to CUDA code, a changed link, or a change whose paths cannot
// be trusted or read also needs the misra-safety-rules/review record.
//
// Example: a typo fix in docs/user-manual.md needs 14 skills (6
// builders, 6 canaries, documentation, operator-ux-review).

// processSkills run alongside domain skills (spec 00 §3.2).
var processSkills = []string{"separation-of-concerns", "documentation"}

// domainSkills are the other 24 skill folders in .opencode/skills/.
// TestSkillMapCoversEverySkill keeps the 44 equal to the folders.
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

// allSkills lists every skill the gate knows: the 18, the 2 process
// skills, and the 24 domain skills, 44 in all.
func allSkills() []string {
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
