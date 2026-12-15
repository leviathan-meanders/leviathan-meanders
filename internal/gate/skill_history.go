// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Approved skill-file history (owner, 2026-12-11; spec 00 §3.3).
//
// A commit is checked against the skill files its own tree holds, and
// each file must match an owner-approved hash. When the owner approves
// a new version of a skill file, pin-gate.sh moves the old hash to the
// history list, with "upto=" naming the commit HEAD held at that
// moment. A retired hash counts only for that commit and the commits
// before it. A newer commit must match today's pins. No local branch
// or tracking ref is trusted for this: only the vault line.
//
// Example: the owner edits tdd-review/SKILL.md while HEAD is commit C.
// A tag push later re-checks C and older commits: their older
// tdd-review hash still counts. A new commit D after C, made with the
// older file, is refused.

// pinHistoryFile names the vault list of retired skill pins. Each line
// is "hash  path  upto=<commit>", with any further fields ignored.
const pinHistoryFile = "skill-pin-history.txt"

// maxPinHistory caps the history list, counting every line that is not
// blank. A bigger list counts for nothing, so a push stays bounded: at
// most this many ancestry checks for each commit.
const (
	maxPinHistory      = 1000
	maxPinHistoryBytes = 1 << 20
)

// retiredPin is one history line.
type retiredPin struct {
	hash, path, upto string
}

// loadPinHistory reads the retired skill pins. A missing, unreadable,
// or too big list, or a line without a valid hash and upto commit,
// adds nothing.
func loadPinHistory(root string) []retiredPin {
	p := filepath.Join(vaultPath(root), "policy", pinHistoryFile)
	st, err := os.Stat(p)
	if err != nil || st.Size() > maxPinHistoryBytes {
		return nil
	}
	data, err := os.ReadFile(p)
	if err != nil || len(data) > maxPinHistoryBytes {
		return nil
	}
	var out []retiredPin
	lines := 0
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) > 0 {
			lines++
		}
		if lines > maxPinHistory {
			return nil
		}
		if len(f) < 3 || !isSkillHash(f[0]) {
			continue
		}
		upto, ok := strings.CutPrefix(f[2], "upto=")
		if !ok || !isObjectID(upto) {
			continue
		}
		out = append(out, retiredPin{f[0], f[1], upto})
	}
	return out
}

// isSkillHash reports a lower-case SHA-256 hex string.
func isSkillHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	for i := range len(h) {
		c := h[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// retiredPinsFor returns the retired hashes, by skill file, that still
// count for commit sha: those whose upto commit is sha or comes after
// it. A grafts or shallow file means none, because ancestry is then
// not known. A line whose upto commit is not in the repository, for
// example one a rebase replaced and Git then pruned, counts for
// nothing: no commit can come before a commit that is not there. Any
// other Git error is returned, so a refusal names its cause.
func retiredPinsFor(root, sha string) (map[string]map[string]bool,
	error) {
	hist := loadPinHistory(root)
	if len(hist) == 0 {
		return nil, nil
	}
	if g, err := graftsWithin(root, gitTimeout); err != nil {
		return nil, fmt.Errorf("cannot check the skill history: %w", err)
	} else if g {
		return nil, nil
	}
	known := map[string]bool{}
	out := map[string]map[string]bool{}
	for _, r := range hist {
		ok, seen := known[r.upto]
		if !seen {
			var err error
			if ok, err = retiredRowCounts(root, sha, r.upto); err != nil {
				return nil, fmt.Errorf("cannot check the skill "+
					"history: %w", err)
			}
		}
		known[r.upto] = ok
		if !ok {
			continue
		}
		if out[r.path] == nil {
			out[r.path] = map[string]bool{}
		}
		out[r.path][r.hash] = true
	}
	return out, nil
}

// retiredRowCounts reports whether a pin-history line whose upto
// commit is upto still counts for commit sha: upto is sha itself, or
// upto is in the repository and sha comes before it. A Git timeout is
// returned, never read as "no" (E-145).
func retiredRowCounts(root, sha, upto string) (bool, error) {
	if upto == sha {
		return true, nil
	}
	if has, err := hasCommit(root, upto); err != nil || !has {
		return false, err
	}
	return isAncestor(root, sha, upto)
}

// hasCommit reports whether the repository holds commit id. Git
// reports a missing commit as an error, so any failure but a timeout
// means "not here"; a timeout is returned (E-145).
func hasCommit(root, id string) (bool, error) {
	return commitPresent(gitQuiet(root, "cat-file", "-e",
		id+"^{commit}"))
}

// commitPresent folds a cat-file -e result into present or not,
// keeping only a timeout as an error.
func commitPresent(ok bool, err error) (bool, error) {
	if isGitTimeout(err) {
		return false, err
	}
	return err == nil && ok, nil
}

// pinApproved reports whether a skill file hash is approved: today's
// pin, or a retired pin that still counts for this commit.
func pinApproved(pins map[string]string, idx *Index, file,
	h string) bool {
	return pins[file] == h || idx.oldPins[file][h]
}
