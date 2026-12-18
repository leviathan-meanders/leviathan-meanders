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

// failClosedEvery is the reason every skill is needed when path checks
// cannot confirm a narrow scope.
const failClosedEvery = "fail-closed full sweep"

// coreCanaryReason is why every commit runs the canaries.
const coreCanaryReason = "core canary (always required)"

// pinBuilderReason is why hash-pinned builders stay attested.
const pinBuilderReason = "pinned builder skill"

// fullSweepReason is why release or --full checks require every skill.
const fullSweepReason = "full sweep (all 52 skills)"

// requiredFor returns the domain-scoped skills needed by idx under
// A1A9: always the 6 builders + 14 canaries, plus each reviewer
// whose domain holds a changed path (skill_rules.go), failing closed
// to all 52 skills + misraReview on CUDA code, unknown or doubtful
// paths, links, or submodules.
func requiredFor(idx *Index) map[string]string {
	return requiredWith(idx, addPathSkills, allSkills(), canaryNames)
}

// requiredWith is requiredFor with the path rule, skill list, and
// canaries of one gate version.
func requiredWith(idx *Index, add func(map[string]string, string),
	skills []string, canaries map[string]bool) map[string]string {
	if why := misraWhy(idx); why != "" {
		need := map[string]string{}
		for _, s := range skills {
			need[s] = failClosedEvery + ": " + why
		}
		need[misraReview] = why
		return need
	}
	need := map[string]string{}
	for name := range builderNames {
		need[name] = pinBuilderReason
	}
	for name := range canaries {
		need[name] = coreCanaryReason
	}
	for _, p := range idx.Changed {
		add(need, p)
	}
	return need
}

// requiredAll returns all 52 skills plus MISRA when triggered, used for
// releases and `lm-gate needed --full`.
func requiredAll(idx *Index) map[string]string {
	need := map[string]string{}
	for _, s := range allSkills() {
		need[s] = fullSweepReason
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

// misraWhy returns why an index needs the MISRA review, or "". Kept for
// legacy A1A4/A1A5 receipt verification and requiredAll.
func misraWhy(idx *Index) string {
	if idx == nil || idx.Changed == nil {
		return needAll
	}
	changed := idx.Changed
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
