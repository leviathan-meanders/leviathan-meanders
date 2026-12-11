// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// legacyGate is the gate version before the receipt carried every
// needed skill. Its receipts hold the 18 skills only.
const legacyGate = "A1A2"

// VerifyRef checks the receipt for a Git commit. Every commit needs
// all 42 skills; the paths it changed against its first parent decide
// only whether the MISRA review is needed too.
//
// A commit at or before the receipt-format baseline was signed by the
// older gate, so its receipt is checked by that gate's own rule: the
// 18 skills (spec 00 E-102). Example: a tag push re-checks every commit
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
		return verifyGate(root, idx, legacyGate, legacyNeed())
	}
	return err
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
