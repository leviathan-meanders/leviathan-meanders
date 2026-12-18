// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// legacyGate is the gate version before the receipt carried every
// needed skill. Its receipts hold the 18 skills only.
const legacyGate = "A1A2"

// gateA1A8 is the gate version before A1A9: its receipts hold its
// domain-scoped needs over 48 skills and 10 canaries.
const gateA1A8 = "A1A8"

// gateA1A7 is the gate version before the four canaries added for
// A1A8. Its receipts hold its domain-scoped needs over 44 skills.
const gateA1A7 = "A1A7"

// gateA1A6 is the gate version before domain-scoped A1A7 receipts.
// Its receipts hold the skills its frozen path rules needed.
const gateA1A6 = "A1A6"

// gateA1A5 is the gate version before path-scoped A1A6 receipts and
// before wordpress-connector-review. Its receipts hold all 43 skills.
const gateA1A5 = "A1A5"

// previousGate is the gate version before A1A5. Its receipts hold all
// 42 skills with tree and wave fields.
const previousGate = "A1A4"

// prevPrevGate is the gate version before the receipt carried the
// reviewed tree and wave on every record. Its receipts hold all 42
// skills and no tree/wave fields.
const prevPrevGate = "A1A3"

// gateA1A5Change is the reason gate A1A5 needed a skill.
const gateA1A5Change = "gate A1A5 needed all 43 skills"

// previousChange is the reason the previous gate needed a skill.
const previousChange = "the previous gate needed all 42 skills"

// prevPrevChange is the reason the older gate needed a skill.
var prevPrevChange = cat("the older gate needed all 42 skills ",
	"without tree or wave")

// VerifyRef checks the receipt for a Git commit. Current commits use
// A1A9 domain-scoped skills against its first parent.
//
// A commit at or before the receipt-format baseline was signed by an
// older gate, so its receipt is checked by that gate's own rule (spec
// 00 E-102): A1A8 needed its domain-scoped skills over 48 skills and
// 10 canaries, A1A7 needed its domain-scoped skills over 44 skills and
// 6 canaries, A1A6 needed its frozen path-scoped skills
// (skill_scope_a1a6.go), A1A5 needed all 43 skills, A1A4 needed all
// 42 skills and carried tree and wave, A1A3 needed all 42 skills and
// carried both or neither, and A1A2 needed the 18. Example: a tag push
// re-checks every commit since the receipt baseline, and the older
// ones still pass.
func VerifyRef(root, ref string) error {
	sha, err := commitID(root, ref)
	if err != nil {
		return err
	}
	idx, err := LoadCommit(root, sha)
	if err != nil {
		return err
	}
	if idx.oldPins, err = retiredPinsFor(root, sha); err != nil {
		return err
	}
	err = Verify(root, idx)
	if !errors.Is(err, errStale) {
		return err
	}
	if legacy, lerr := legacyCommit(root, sha); lerr != nil {
		return lerr
	} else if !legacy {
		return err
	}
	if err := verifyGate(root, idx, gateA1A8,
		gateA1A8Need(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	if err := verifyGate(root, idx, gateA1A7,
		gateA1A7Need(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	if err := verifyGate(root, idx, gateA1A6,
		gateA1A6Need(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	if err := verifyGate(root, idx, gateA1A5,
		gateA1A5Need(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	if err := verifyGate(root, idx, previousGate,
		previousNeed(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	if err := verifyGate(root, idx, prevPrevGate,
		prevPrevNeed(idx)); err == nil {
		return nil
	} else if !errors.Is(err, errStale) {
		return err
	}
	return verifyGate(root, idx, legacyGate, legacyNeed())
}

// gateA1A6Need is what gate A1A6 needed: its frozen path rules over
// the 44 skills of gate A1A7 and the six core canaries, with today's
// builders.
func gateA1A6Need(idx *Index) map[string]string {
	return requiredWith(idx, a1a6AddPathSkills, gateA1A7Skills(),
		coreCanaries)
}

// gateA1A7Need is what gate A1A7 needed: today's path rules over its
// 44 skills and 6 canaries.
func gateA1A7Need(idx *Index) map[string]string {
	return requiredWith(idx, addPathSkills, gateA1A7Skills(),
		coreCanaries)
}

// gateA1A8Need is what gate A1A8 needed: today's path rules over its
// 48 skills and 10 canaries.
func gateA1A8Need(idx *Index) map[string]string {
	return requiredWith(idx, addPathSkills, gateA1A8Skills(),
		gateA1A8Canaries())
}

// gateA1A8Canaries are the ten canaries gate A1A8 ran: the six core
// canaries plus the four added on 2026-12-15. Gates A1A6 and A1A7 ran
// only the six coreCanaries.
func gateA1A8Canaries() map[string]bool {
	out := map[string]bool{}
	for n := range coreCanaries {
		out[n] = true
	}
	for _, n := range canaryAddSkills {
		out[n] = true
	}
	return out
}

// gateA1A5Skills is the 43 skills gate A1A5 needed: the 44 skills of
// gate A1A7 except wordpress-connector-review. A test keeps it frozen at 43.
func gateA1A5Skills() []string {
	var out []string
	for _, s := range gateA1A7Skills() {
		if s != "wordpress-connector-review" {
			out = append(out, s)
		}
	}
	return out
}

// gateA1A5Need is what gate A1A5 needed: all 43 skills plus MISRA when
// its trigger fired.
func gateA1A5Need(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range gateA1A5Skills() {
		need[s] = gateA1A5Change
	}
	if why := misraWhy(idx); why != "" {
		need[misraReview] = why
	}
	return need
}

// prevSkills is the 42 skills the A1A4 gate needed: the 44 skills of
// gate A1A7 but scalability-review and wordpress-connector-review. A test
// keeps it frozen at 42.
func prevSkills() []string {
	var out []string
	for _, s := range gateA1A7Skills() {
		if s != "scalability-review" &&
			s != "wordpress-connector-review" {
			out = append(out, s)
		}
	}
	return out
}

// previousNeed is what the previous gate needed: all 42 skills, plus
// the MISRA review when that gate's own trigger fired (the current
// trigger, which already covers a submodule). It asked for no new
// scalability-review record.
func previousNeed(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range prevSkills() {
		need[s] = previousChange
	}
	if why := misraWhy(idx); why != "" {
		need[misraReview] = why
	}
	return need
}

// prevPrevNeed is what the older gate needed: all 42 skills, plus
// the MISRA review when that gate's own trigger fired. It asked for
// the MISRA review for CUDA code, a 120000 link, a doubtful path, or
// a change that could not be trusted. It never asked for it for a
// 160000 submodule alone; only the newer gates add that.
func prevPrevNeed(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range prevSkills() {
		need[s] = prevPrevChange
	}
	if why := previousMisraWhy(idx); why != "" {
		need[misraReview] = why
	}
	return need
}

// previousMisraWhy returns why the previous gate needed the MISRA
// review, or "". A 120000 link is read from the raw modes, so a 160000
// submodule alone stays out. idx.oldLinks cannot be used here: it also
// holds 160000 (spec 00 E-102). If the entries are missing, judge by
// the current modes only.
func previousMisraWhy(idx *Index) string {
	if idx == nil || idx.Changed == nil {
		return needAll
	}
	changed := idx.Changed
	if len(changed) > maxNeedPaths {
		return fmt.Sprintf("%d paths changed; above %d, the paths are "+
			"not checked one by one", len(changed), maxNeedPaths)
	}
	links := map[string]bool{}
	for _, e := range idx.Entries {
		if e.OldMode == "120000" || e.NewMode == "120000" {
			links[e.Path] = true
		}
	}
	for _, p := range changed {
		if why := pathDoubt(p); why != "" {
			return "changed path " + showPath(p) + " " + why +
				", so it may be CUDA code on Windows"
		}
		if isCudaPath(p) {
			return showPath(p) + " is CUDA code"
		}
		if idx.Modes[p] == "120000" || links[p] {
			return showPath(p) + " is a link, which may point at " +
				"CUDA code"
		}
	}
	return ""
}

// legacyNeed is what the older gate needed: the 18 skills.
func legacyNeed() map[string]string {
	need := map[string]string{}
	for _, s := range skillNames {
		need[s] = "the older gate needed the 18 skills"
	}
	return need
}

// legacyCommit reports whether ref is at or before the receipt-format
// baseline in the vault. A missing or bad baseline means no; a Git
// timeout is returned, never read as no (E-145).
func legacyCommit(root, ref string) (bool, error) {
	p := filepath.Join(vaultPath(root), "policy",
		"receipt-format-baseline.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return false, nil
	}
	base := strings.TrimSpace(string(data))
	if !isObjectID(base) {
		return false, nil
	}
	// A grafts file can make a new commit look older than the
	// baseline, so then no commit counts as old (spec 00 E-103).
	why, err := firstFailure([]gitCheck{
		{"grafts", noGrafts(root)},
		{"not at or before the baseline", func() (bool, error) {
			sha, err := commitID(root, ref)
			if err != nil || sha == base {
				return err == nil, err
			}
			return isAncestor(root, sha, base)
		}},
	})
	return passedAll(why, err)
}

// passedAll turns a firstFailure result into yes or no when only pass
// or fail matters. An error never comes with yes (fail closed, E-145).
func passedAll(why string, err error) (bool, error) {
	if err != nil {
		return false, err
	}
	return why == "", nil
}
