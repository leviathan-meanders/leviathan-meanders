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

// previousGate is the gate version before the receipt carried the
// reviewed tree and wave on every record. Its receipts hold all 42
// skills and no tree/wave fields.
const previousGate = "A1A3"

// previousChange is the reason the previous gate needed a skill.
const previousChange = "the previous gate needed all 42 skills"

// VerifyRef checks the receipt for a Git commit. Every commit needs
// all 42 skills; the paths it changed against its first parent decide
// only whether the MISRA review is needed too.
//
// A commit at or before the receipt-format baseline was signed by an
// older gate, so its receipt is checked by that gate's own rule (spec
// 00 E-102): A1A3 needed all 42 skills and carried no tree or wave,
// and A1A2 needed the 18. Example: a tag push re-checks every commit
// since the receipt baseline, and the older ones still pass.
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
	if errors.Is(err, errStale) && legacyCommit(root, sha) {
		err13 := verifyGate(root, idx, previousGate, previousNeed(idx))
		if err13 == nil {
			return nil
		}
		if !errors.Is(err13, errStale) {
			return err13
		}
		return verifyGate(root, idx, legacyGate, legacyNeed())
	}
	return err
}

// previousNeed is what the previous gate needed: all 42 skills, plus
// the MISRA review when that gate's own trigger fired. It asked for the
// MISRA review for CUDA code, a 120000 link, a doubtful path, or a
// change that could not be trusted. It never asked for it for a 160000
// submodule alone; only the new gate adds that.
func previousNeed(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range allSkills() {
		need[s] = previousChange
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
// baseline in the vault. A missing or bad baseline means no.
func legacyCommit(root, ref string) bool {
	p := filepath.Join(vaultPath(root), "policy",
		"receipt-format-baseline.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		return false
	}
	base := strings.TrimSpace(string(data))
	if !isObjectID(base) {
		return false
	}
	// A grafts file can make a new commit look older than the
	// baseline, so then no commit counts as old (spec 00 E-103).
	if hasGrafts(root) {
		return false
	}
	sha, err := commitID(root, ref)
	if err != nil {
		return false
	}
	if sha == base {
		return true
	}
	ok, err := isAncestor(root, sha, base)
	return err == nil && ok
}
