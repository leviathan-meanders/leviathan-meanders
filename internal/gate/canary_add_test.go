// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// TC-243, TC-277, REQ-00-141, REQ-00-167: a receipt missing a PASS
// from any of the eight canaries added after gate A1A7
// (best-practices-review, reuse-before-build, stability-review,
// tech-debt-review, spec-depth-review, consistency-review,
// unfinished-work-review, worked-example-review) is refused, naming
// the skill; with all of them the same review set is accepted. Gate
// A1A7 stays at 44 skills and gate A1A8 stays at 48.
func TestAddedCanariesRequired(t *testing.T) {
	t.Parallel()
	dir, idx, recs := reviewFixture(t)
	ok := Reviews{Author: "author", Waves: []string{"r"}, Skills: recs}
	if err := validateReviews(dir, idx, &ok); err != nil {
		t.Fatalf("the full review set must pass: %v", err)
	}
	added := append(append([]string{}, canaryAddSkills...),
		specDepthSkill)
	added = append(added, qualityCanaries...)
	for _, name := range added {
		if !canaryNames[name] || modelTier(name) != "strong" {
			t.Errorf("%s must be a strong-model canary", name)
		}
		rev := Reviews{Author: "author", Waves: []string{"r"},
			Skills: drop(recs, name)}
		err := validateReviews(dir, idx, &rev)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("a receipt without %s must be refused, "+
				"naming it: %v", name, err)
		}
	}
	if n := len(gateA1A7Skills()); n != 44 {
		t.Errorf("gate A1A7 knew 44 skills, got %d", n)
	}
	if n := len(gateA1A8Skills()); n != 48 {
		t.Errorf("gate A1A8 knew 48 skills, got %d", n)
	}
}
