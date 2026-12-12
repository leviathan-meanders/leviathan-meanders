// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// record returns the one stored skill record with this name, or nil.
func record(r *Receipt, name string) *SkillRecord {
	for i := range r.Skills {
		if r.Skills[i].Name == name {
			return &r.Skills[i]
		}
	}
	return nil
}

// writeRawReceipt signs and writes a receipt without the Sign shape
// checks, so Verify can be tested against a receipt that reached the
// vault through some other path.
func writeRawReceipt(t *testing.T, dir string, rec Receipt) {
	t.Helper()
	rec.MAC = macHex([]byte(strings.Repeat("k", 32)), rec.canonical())
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	p := receiptPath(dir, rec.Tree)
	writeAt(t, filepath.Dir(p), filepath.Base(p), string(data))
}

// needForGate is the skill set one gate version needs.
func needForGate(gate string, idx *Index) map[string]string {
	switch gate {
	case previousGate:
		return previousNeed(idx)
	case legacyGate:
		return legacyNeed()
	}
	return requiredFor(idx)
}

// badRecord is one shape fault and the exact reason Verify must give.
// A blank gate means the current gate; a blank want means a pass.
type badRecord struct {
	name string
	gate string
	bad  func(*Receipt)
	want string
}

// runBadRecords signs a receipt with each fault and checks the exact
// reason Verify gives, so a shape rule cannot be lost unnoticed.
func runBadRecords(t *testing.T, cases []badRecord) {
	t.Helper()
	for _, c := range cases {
		dir := buildFixture(t)
		idx, err := LoadIndex(dir)
		if err != nil {
			t.Fatal(err)
		}
		gate := c.gate
		if gate == "" {
			gate = gateVersion
		}
		rec := Receipt{Tree: TreeHash(idx), Verdict: "PASS",
			Author: "author", Gate: gate, Platform: "x",
			Waves: []string{"w"}, Skills: skillRecords(t, dir, idx)}
		c.bad(&rec)
		writeRawReceipt(t, dir, rec)
		err = verifyGate(dir, idx, gate, needForGate(gate, idx))
		if c.want == "" {
			if err != nil {
				t.Errorf("%s: got %v, want a pass", c.name, err)
			}
			continue
		}
		if err == nil || err.Error() != c.want {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

// A stored receipt that breaks one shape rule is refused by Verify
// with the exact reason, so a check cannot be lost unnoticed.
func TestVerifyBadRecords(t *testing.T) {
	runBadRecords(t, []badRecord{
		{"wrong tree", "", func(r *Receipt) {
			record(r, "code-review").Tree = "other"
		}, `skill "code-review" was reviewed on another tree`},
		{"wrong wave", "", func(r *Receipt) {
			record(r, "code-review").Wave = "all"
		}, `skill "code-review" is in the wrong review wave`},
		{"same session", "", func(r *Receipt) {
			record(r, "tdd-review").Session =
				record(r, "code-review").Session
		}, "the review receipt is invalid"},
		{"empty tree", "", func(r *Receipt) {
			record(r, "google-standards").Tree = ""
		}, `skill "google-standards" has no reviewed tree or wave`},
		{"empty wave", "", func(r *Receipt) {
			record(r, "google-standards").Wave = ""
		}, `skill "google-standards" has no reviewed tree or wave`},
		{"duplicate skill", "", func(r *Receipt) {
			dup := *record(r, "code-review")
			dup.Session = "s-code-review-2"
			r.Skills = append(r.Skills, dup)
		}, `duplicate skill "code-review"`},
		{"empty author", "", func(r *Receipt) {
			r.Author = ""
		}, "the author session is required"},
		{"no waves", "", func(r *Receipt) {
			r.Waves = nil
		}, "the review run IDs are required"},
		{"whitespace session", "", func(r *Receipt) {
			record(r, "google-standards").Session = "   "
		}, `skill "google-standards" has no session`},
		// Padding must not make one session look like two, and must
		// not make a reviewer look different from the author.
		{"padded duplicate session", "", func(r *Receipt) {
			record(r, "tdd-review").Session =
				" " + record(r, "code-review").Session
		}, `skill "tdd-review" has a padded session`},
		{"padded adversarial session", "", func(r *Receipt) {
			record(r, "adversarial-review").Session = " author"
		}, `skill "adversarial-review" has a padded session`},
		{"blank wave id", "", func(r *Receipt) {
			r.Waves = []string{""}
		}, "the review run IDs are required"},
		{"padded wave id", "", func(r *Receipt) {
			r.Waves = []string{" w"}
		}, "the review run IDs are required"},
		{"trailing wave id", "", func(r *Receipt) {
			r.Waves = []string{"w "}
		}, "the review run IDs are required"},
	})
}

// An A1A3 receipt carries both tree and wave or neither, and an A1A2
// receipt carries neither. Each is checked by its own gate's rule
// (spec 00 §3.3).
func TestVerifyBadRecordsOlder(t *testing.T) {
	runBadRecords(t, []badRecord{
		// An A1A3 record carries both fields or neither, never one.
		{"old receipt with only a tree", previousGate,
			func(r *Receipt) {
				record(r, "code-review").Wave = ""
			}, `skill "code-review" has only one of the reviewed ` +
				`tree and wave`},
		{"old receipt with only a wave", previousGate,
			func(r *Receipt) {
				record(r, "code-review").Tree = ""
			}, `skill "code-review" has only one of the reviewed ` +
				`tree and wave`},
		// An A1A2 record carries neither field (spec 00 §3.3).
		{"oldest gate with a tree and a wave", legacyGate,
			func(r *Receipt) {
				for i := range r.Skills {
					if r.Skills[i].Name != "code-review" {
						r.Skills[i].Tree = ""
						r.Skills[i].Wave = ""
					}
				}
			}, `skill "code-review" has a reviewed tree or wave, ` +
				`which gate A1A2 never wrote`},
		{"oldest gate with no tree or wave", legacyGate,
			func(r *Receipt) {
				for i := range r.Skills {
					r.Skills[i].Tree = ""
					r.Skills[i].Wave = ""
				}
			}, ""},
	})
}

// reviewFixture is a real staged tree with its 42 PASS records.
func reviewFixture(t *testing.T) (string, *Index, []SkillRecord) {
	t.Helper()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, idx, skillRecords(t, dir, idx)
}

// setRecord returns the records with the named record changed.
func setRecord(base []SkillRecord, name string,
	f func(*SkillRecord)) []SkillRecord {
	out := slices.Clone(base)
	for i := range out {
		if out[i].Name == name {
			f(&out[i])
		}
	}
	return out
}

// findRecord returns the named record, and fails when it is missing.
func findRecord(t *testing.T, base []SkillRecord,
	name string) SkillRecord {
	t.Helper()
	for _, s := range base {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("%s is missing", name)
	return SkillRecord{}
}

// Signing refuses each bad review file for its own exact reason. The
// pins and the tree are real, so only the fault under test is wrong.
func TestValidateReviews(t *testing.T) {
	dir, idx, base := reviewFixture(t)
	noEnd := slices.Clone(base)[:len(base)-1]
	cases := []struct {
		author, want string
		noWave       bool
		skills       []SkillRecord
	}{
		{"", "the author session is required", false, base},
		{"  ", "the author session is required", false, base},
		{"a", "the review run IDs are required", true, base},
		{"a", `unknown skill "nope"`, false,
			append(slices.Clone(base), SkillRecord{Name: "nope"})},
		{"a", `duplicate skill "code-review"`, false,
			append(slices.Clone(base), findRecord(t, base,
				"code-review"))},
		{"a", `skill "code-review" has the wrong file`, false,
			setRecord(base, "code-review",
				func(s *SkillRecord) { s.File = "x" })},
		{"a", `skill "code-review" did not pass`, false,
			setRecord(base, "code-review",
				func(s *SkillRecord) { s.Verdict = "FAIL" })},
		{"a", `skill "code-review" has no session`, false,
			setRecord(base, "code-review",
				func(s *SkillRecord) { s.Session = " " })},
		{"a", `skill "code-review" has no reviewed tree or wave`,
			false, setRecord(base, "code-review",
				func(s *SkillRecord) { s.Tree = "" })},
		{"a", `skill "code-review" was reviewed on another tree`,
			false, setRecord(base, "code-review",
				func(s *SkillRecord) { s.Tree = "t" })},
		{"a", `skill "code-review" is in the wrong review wave`,
			false, setRecord(base, "code-review",
				func(s *SkillRecord) { s.Wave = "all" })},
		{"a", `skill "code-review" is not owner-approved`, false,
			setRecord(base, "code-review",
				func(s *SkillRecord) { s.Hash = "x" })},
		{"a", `skill "xenforo-connector-review" has no PASS record; ` +
			`it is needed because ` + everyChange, false, noEnd},
		{"a", "the adversarial session must differ from the author",
			false, setRecord(base, "adversarial-review",
				func(s *SkillRecord) { s.Session = "a" })},
		{"a", "reviewer sessions must be distinct", false,
			setRecord(base, "tdd-review",
				func(s *SkillRecord) { s.Session = "s-code-review" })},
	}
	for i, c := range cases {
		rev := Reviews{Author: c.author, Waves: []string{"w"},
			Skills: c.skills}
		if c.noWave {
			rev.Waves = nil
		}
		err := validateReviews(dir, idx, &rev)
		if err == nil || err.Error() != c.want {
			t.Errorf("case %d: got %v, want %q", i, err, c.want)
		}
	}
}

// Padding must be refused before it can hide a duplicate session or
// an adversarial session equal to the author.
func TestValidateReviewsPadding(t *testing.T) {
	dir, idx, base := reviewFixture(t)
	cases := []struct {
		author, want string
		noWave       bool
		waves        []string
		skills       []SkillRecord
	}{
		{"a", `skill "tdd-review" has a padded session`, false, nil,
			setRecord(base, "tdd-review", func(s *SkillRecord) {
				s.Session = " " +
					findRecord(t, base, "code-review").Session
			})},
		{"author", `skill "adversarial-review" has a padded session`,
			false, nil, setRecord(base, "adversarial-review",
				func(s *SkillRecord) { s.Session = " author" })},
		{"a", "the review run IDs are required", false,
			[]string{" w"}, base},
		{"a", "the review run IDs are required", false,
			[]string{"w "}, base},
	}
	for i, c := range cases {
		waves := c.waves
		if waves == nil {
			waves = []string{"w"}
		}
		rev := Reviews{Author: c.author, Waves: waves,
			Skills: c.skills}
		if c.noWave {
			rev.Waves = nil
		}
		err := validateReviews(dir, idx, &rev)
		if err == nil || err.Error() != c.want {
			t.Errorf("case %d: got %v, want %q", i, err, c.want)
		}
	}
	blank := Reviews{Author: "a", Waves: []string{""}, Skills: base}
	if err := validateReviews(dir, idx, &blank); err == nil ||
		err.Error() != "the review run IDs are required" {
		t.Errorf("blank wave: got %v, want %q", err,
			"the review run IDs are required")
	}
}
