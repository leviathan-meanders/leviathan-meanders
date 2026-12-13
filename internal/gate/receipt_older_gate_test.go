// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"testing"
)

// An A1A3 receipt carries both fields or neither, never one; an A1A2
// receipt carries neither. Each is checked by its own gate's rule
// (spec 00 §3.3).
func TestVerifyBadRecordsPrevPrev(t *testing.T) {
	runBadRecords(t, []badRecord{
		{"older receipt with neither", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
				clearTreesWaves(r)
			}, ""},
		{"older receipt with only a wave", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
				clearTreesWaves(r)
				record(r, "code-review").Wave = "all"
			}, `skill "code-review" has only one of the reviewed ` +
				`tree and wave`},
		{"older receipt with only a tree", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
				clearTreesWaves(r)
				record(r, "code-review").Tree = "t"
			}, `skill "code-review" has only one of the reviewed ` +
				`tree and wave`},
		{"older receipt with both fields", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
			}, ""},
		{"older receipt with the wrong tree", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
				record(r, "code-review").Tree = "other"
			}, `skill "code-review" was reviewed on another tree`},
		{"older receipt with the wrong wave", prevPrevGate,
			func(r *Receipt) {
				dropNewSkill(r)
				record(r, "code-review").Wave = "other"
			}, `skill "code-review" is in the wrong review wave`},
		{"older receipt with an unneeded record", prevPrevGate,
			func(r *Receipt) {
			}, `skill "scalability-review" was not needed by gate ` +
				`A1A3`},
	})
}

func TestVerifyBadRecordsLegacy(t *testing.T) {
	runBadRecords(t, []badRecord{
		{"oldest gate with a tree and a wave", legacyGate,
			func(r *Receipt) {
				keepLegacySkills(r)
				for i := range r.Skills {
					if r.Skills[i].Name != "code-review" {
						r.Skills[i].Tree = ""
						r.Skills[i].Wave = ""
					}
				}
			}, `skill "code-review" has a reviewed tree or wave, ` +
				`which gate A1A2 never wrote`},
		{"oldest gate with only a tree", legacyGate,
			func(r *Receipt) {
				keepLegacySkills(r)
				for i := range r.Skills {
					if r.Skills[i].Name != "code-review" {
						r.Skills[i].Tree = ""
					}
					r.Skills[i].Wave = ""
				}
			}, `skill "code-review" has a reviewed tree or wave, ` +
				`which gate A1A2 never wrote`},
		{"oldest gate with no tree or wave", legacyGate,
			func(r *Receipt) {
				keepLegacySkills(r)
				clearTreesWaves(r)
			}, ""},
	})
}

// dropNewSkill removes the records the previous gates never wrote, so
// the receipt under test is faithful to its gate version.
func dropNewSkill(r *Receipt) {
	var keep []SkillRecord
	for _, s := range r.Skills {
		if s.Name != "scalability-review" &&
			s.Name != "wordpress-connector-review" {
			keep = append(keep, s)
		}
	}
	r.Skills = keep
}

// clearTreesWaves removes every reviewed tree and wave, as the older
// gates wrote them.
func clearTreesWaves(r *Receipt) {
	for i := range r.Skills {
		r.Skills[i].Tree = ""
		r.Skills[i].Wave = ""
	}
}

// keepLegacySkills keeps only the 18 records the oldest gate wrote.
func keepLegacySkills(r *Receipt) {
	var keep []SkillRecord
	for _, s := range r.Skills {
		if slices.Contains(skillNames, s.Name) {
			keep = append(keep, s)
		}
	}
	r.Skills = keep
}
