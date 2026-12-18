// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func loadSkillPins(root string) (map[string]string, error) {
	p := filepath.Join(vaultPath(root), "policy", "skill-pins.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("the skill pins are missing")
	}
	pins := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 {
			pins[f[1]] = f[0]
		}
	}
	if len(pins) == 0 {
		return nil, fmt.Errorf("the skill pins are empty")
	}
	return pins, nil
}

// Verify checks the receipt for the given tree.
func Verify(root string, idx *Index) error {
	return verifyGate(root, idx, gateVersion, requiredFor(idx))
}

// verifyGate checks the receipt for the tree against one gate version
// and the skills that version needs.
func verifyGate(root string, idx *Index, gate string,
	need map[string]string) error {
	key, err := readKey(root)
	if err != nil {
		return err
	}
	tree := TreeHash(idx)
	data, err := os.ReadFile(receiptPath(root, tree))
	if err != nil {
		return fmt.Errorf("no review receipt for this tree")
	}
	var rec Receipt
	if err := json.Unmarshal(data, &rec); err != nil {
		return fmt.Errorf("the review receipt is unreadable")
	}
	want := macHex(key, rec.canonical())
	if rec.Tree != tree || rec.Verdict != "PASS" ||
		!hmac.Equal([]byte(want), []byte(rec.MAC)) {
		return fmt.Errorf("the review receipt is invalid")
	}
	if rec.Gate != gate {
		return errStale
	}
	return checkSkills(root, idx, &rec, need)
}

// checkSkills checks every skill record of a valid receipt against
// the pinned skill files, then checks that no needed skill is missing.
func checkSkills(root string, idx *Index, rec *Receipt,
	need map[string]string) error {
	if err := checkShape(rec.Author, rec.Waves, rec.Skills,
		rec.Gate); err != nil {
		return err
	}
	pins, err := loadSkillPins(root)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	sessions := map[string]bool{}
	paths := make([]string, 0, len(rec.Skills))
	for _, s := range rec.Skills {
		if knownSkill(s.Name) && !slices.Contains(paths,
			skillFile(s.Name)) {
			paths = append(paths, skillFile(s.Name))
		}
	}
	bodies, err := readBlobs(root, idx, paths)
	if err != nil {
		return fmt.Errorf("the review receipt is incomplete")
	}
	for _, s := range rec.Skills {
		if err := checkRecord(pins, idx, rec, bodies, s, sessions); err != nil {
			return err
		}
		seen[s.Name] = true
	}
	if err := missingSkill(need, seen); err != nil {
		return fmt.Errorf("the review receipt is incomplete: %v", err)
	}
	return refuseExtra(rec.Gate, need, seen)
}

// refuseExtra refuses a record for a skill the gate version never
// needed, naming it. Without it a receipt could carry a record from
// a newer gate and still pass an older gate's check (spec 00 §3.3).
func refuseExtra(gate string, need map[string]string,
	seen map[string]bool) error {
	names := make([]string, 0, len(seen))
	for n := range seen {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if _, ok := need[n]; !ok {
			return fmt.Errorf("skill %q was not needed by gate %s",
				n, gate)
		}
	}
	return nil
}

// checkShape checks the fields that must be right in every receipt and
// every review file, whatever the gate version (spec 00 §3.3).
// Example: a blank author, no wave ID, or the same skill twice is
// refused before any pin is read.
func checkShape(author string, waves []string, skills []SkillRecord,
	gate string) error {
	if strings.TrimSpace(author) == "" {
		return fmt.Errorf("the author session is required")
	}
	if len(waves) == 0 {
		return fmt.Errorf("the review run IDs are required")
	}
	for _, w := range waves {
		// A blank or padded run ID is not a run ID (spec 00 §3.3).
		if t := strings.TrimSpace(w); t == "" || t != w {
			return fmt.Errorf("the review run IDs are required")
		}
	}
	seen := map[string]bool{}
	for _, s := range skills {
		if !knownSkill(s.Name) {
			return fmt.Errorf("unknown skill %q", s.Name)
		}
		if seen[s.Name] {
			return fmt.Errorf("duplicate skill %q", s.Name)
		}
		seen[s.Name] = true
		if s.File != skillFile(s.Name) {
			return fmt.Errorf("skill %q has the wrong file", s.Name)
		}
		if s.Verdict != "PASS" {
			return fmt.Errorf("skill %q did not pass", s.Name)
		}
		if strings.TrimSpace(s.Session) == "" {
			return fmt.Errorf("skill %q has no session", s.Name)
		}
		// Padding would let " s-x" and "s-x" look distinct, or let
		// " author" pass as a different session from "author".
		if s.Session != strings.TrimSpace(s.Session) {
			return fmt.Errorf("skill %q has a padded session", s.Name)
		}
		if err := checkTreeWave(gate, s); err != nil {
			return err
		}
	}
	return nil
}

// checkTreeWave enforces the reviewed tree and wave fields for one
// gate version. A1A9 to A1A4 need both on every record. A1A3
// may carry both or neither, never only one. A1A2 and earlier carried
// neither, so either field on an A1A2 record is refused (spec 00 §3.3).
func checkTreeWave(gate string, s SkillRecord) error {
	if gate == gateVersion || gate == gateA1A8 ||
		gate == gateA1A7 || gate == gateA1A6 ||
		gate == gateA1A5 || gate == previousGate {
		if s.Tree == "" || s.Wave == "" {
			return fmt.Errorf("skill %q has no reviewed tree or "+
				"wave", s.Name)
		}
		return nil
	}
	if gate == legacyGate {
		if s.Tree != "" || s.Wave != "" {
			return fmt.Errorf("skill %q has a reviewed tree or "+
				"wave, which gate %s never wrote", s.Name, gate)
		}
		return nil
	}
	if (s.Tree == "") != (s.Wave == "") {
		return fmt.Errorf("skill %q has only one of the reviewed tree "+
			"and wave", s.Name)
	}
	return nil
}

// checkRecord checks one stored skill record against the receipt and
// the pinned skill file.
func checkRecord(pins map[string]string, idx *Index, rec *Receipt,
	bodies map[string][]byte, s SkillRecord,
	sessions map[string]bool) error {
	sess := strings.TrimSpace(s.Session)
	author := strings.TrimSpace(rec.Author)
	if !knownSkill(s.Name) || s.Verdict != "PASS" || sess == "" ||
		sess != s.Session || s.File != skillFile(s.Name) {
		return fmt.Errorf("the review receipt is invalid")
	}
	if s.Name == "adversarial-review" && sess == author {
		return fmt.Errorf("the review receipt is invalid")
	}
	if s.Tree != "" && s.Tree != rec.Tree {
		return fmt.Errorf("skill %q was reviewed on another tree", s.Name)
	}
	if s.Wave != "" && s.Wave != expectedWave(s.Name) {
		return fmt.Errorf("skill %q is in the wrong review wave", s.Name)
	}
	if isReviewer(s.Name) {
		if sess == author || sessions[sess] {
			return fmt.Errorf("the review receipt is invalid")
		}
		sessions[sess] = true
	}
	body, ok := bodies[s.File]
	if !ok {
		return fmt.Errorf("the review receipt is incomplete")
	}
	sum := sha256.Sum256(body)
	h := hex.EncodeToString(sum[:])
	if s.Hash != h || !pinApproved(pins, idx, s.File, h) {
		return fmt.Errorf("skill %q is not owner-approved for this "+
			"commit", s.Name)
	}
	return nil
}
