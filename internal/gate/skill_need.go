// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
)

// maxNeedPaths caps how many changed paths are checked one by one. A
// bigger change needs the MISRA review too, so the cost stays bounded.
const maxNeedPaths = 20000

// maxNeedPath caps the length of one changed path.
const maxNeedPath = 1024

// needAll is the reason the MISRA review is needed when the changed
// paths are not known, for example when a grafts file exists.
const needAll = "the changed paths are not known"

// everyChange is the reason every one of the 42 skills is needed.
const everyChange = "every skill reviews every change (owner, 2026-12-11)"

// requiredFor returns every skill the change in idx needs, each with
// the reason it is needed: all 42 skills, always, plus the MISRA review
// for CUDA code, a changed link, or a change that cannot be trusted.
//
// Example: ["docs/a.md"] needs the 42 skills. ["engine_cuda/k.cu"] and
// ["ENGINE~1/k.cu"] need the 42 and misra-safety-rules/review.
func requiredFor(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range allSkills() {
		need[s] = everyChange
	}
	if why := misraWhy(idx); why != "" {
		need[misraReview] = why
	}
	return need
}

// requiredSkills is requiredFor for a list of changed paths.
func requiredSkills(changed []string) map[string]string {
	return requiredFor(&Index{Changed: changed})
}

// misraWhy returns why the change needs the MISRA review, or "". Every
// changed path is checked, so no path can hide another. A changed link,
// or a path that was a link before, needs it too: a link can point at
// CUDA code.
func misraWhy(idx *Index) string {
	changed := idx.Changed
	if changed == nil {
		return needAll
	}
	if len(changed) > maxNeedPaths {
		return fmt.Sprintf("%d paths changed; above %d, the paths are "+
			"not checked one by one", len(changed), maxNeedPaths)
	}
	for _, p := range changed {
		if why := pathDoubt(p); why != "" {
			return "changed path " + showPath(p) + " " + why +
				", so it may be CUDA code on Windows"
		}
		if isCudaPath(p) {
			return showPath(p) + " is CUDA code"
		}
		if idx.Modes[p] == "120000" || idx.Modes[p] == "160000" ||
			idx.oldLinks[p] {
			return showPath(p) + " is a link or a submodule, which " +
				"may point at CUDA code"
		}
	}
	return ""
}

// isCudaPath reports a path that is or holds CUDA code, in any letter
// case: the engine_cuda folder itself, a path inside it, or a .cu or
// .cuh file anywhere. Example: "Engine_CUDA/k.cu" and "x/y.cuh" are.
func isCudaPath(p string) bool {
	lp := strings.ToLower(p)
	return lp == "engine_cuda" || strings.HasPrefix(lp, "engine_cuda/") ||
		strings.HasSuffix(lp, ".cu") || strings.HasSuffix(lp, ".cuh")
}

// pathDoubt returns why a changed path cannot be trusted to mean the
// same file on Windows and Linux, or "". Nothing is cleaned up or
// guessed: "./a" is not read as "a".
func pathDoubt(p string) string {
	if p == "" || len(p) > maxNeedPath {
		return fmt.Sprintf("is %d bytes; it must be 1 to %d", len(p),
			maxNeedPath)
	}
	for i := range len(p) {
		switch c := p[i]; {
		case c >= 0x80:
			return "has a non-ASCII byte, maybe a look-alike letter"
		case c < 0x20 || c == 0x7f:
			return "has a control byte"
		case strings.IndexByte(`\:*?"<>|~`, c) >= 0:
			return fmt.Sprintf("has %q, which Windows reads another way",
				c)
		}
	}
	for _, s := range strings.Split(p, "/") {
		switch {
		case s == "":
			return "has a leading, trailing, or double slash"
		case s == "." || s == "..":
			return `has a "." or ".." segment`
		case strings.HasSuffix(s, ".") || strings.TrimSpace(s) != s:
			return "has a segment with a dot or a blank at its edge"
		}
	}
	return ""
}

// showPath quotes a path in plain ASCII, so a control byte or a
// look-alike letter shows as an escape. A long path is cut.
func showPath(p string) string {
	if len(p) > 80 {
		return fmt.Sprintf("%+q...", p[:60])
	}
	return fmt.Sprintf("%+q", p)
}
