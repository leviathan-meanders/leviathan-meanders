// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path"
	"slices"
	"sort"
	"strings"
)

// NeededSkill describes one required skill entry for review tooling.
type NeededSkill struct {
	Name   string
	Wave   string
	Tier   string
	Reason string
}

var strongReviewers = map[string]bool{
	"spec-compliance-review": true, "code-review": true,
	"adversarial-review": true, "security-review": true,
	"best-practices-review": true, "reuse-before-build": true,
	"stability-review": true, "tech-debt-review": true,
	specDepthSkill: true, misraReview: true,
	"consistency-review": true, "unfinished-work-review": true,
	"worked-example-review": true,
}

func modelTier(name string) string {
	if builderNames[name] {
		return "pin"
	}
	if strongReviewers[name] {
		return "strong"
	}
	return "fast"
}

func addSkill(need map[string]string, name, reason string) {
	if need[name] == "" {
		need[name] = reason
	}
}

func hasAnyPrefix(s string, list []string) bool {
	for _, p := range list {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func hasAnySuffix(s string, list []string) bool {
	for _, suf := range list {
		if strings.HasSuffix(s, suf) {
			return true
		}
	}
	return false
}

func pathTokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

func hasAnySubstr(s string, list []string) bool {
	if len(list) == 0 {
		return false
	}
	tokens := pathTokens(s)
	for _, sub := range list {
		if strings.ContainsAny(sub, "_-") {
			if strings.Contains(s, sub) {
				return true
			}
			continue
		}
		for _, tok := range tokens {
			if strings.HasPrefix(tok, sub) {
				return true
			}
		}
	}
	return false
}

func hasAnyExact(s string, list []string) bool {
	for _, want := range list {
		if s == want {
			return true
		}
	}
	return false
}

// hasAnyDirSeg reports whether any folder name in the slash path p
// (not the file name) equals one of segs. Example: "a/testdata/b.go"
// has the folder "testdata"; "mytestdata/b.go" does not.
func hasAnyDirSeg(p string, segs []string) bool {
	if len(segs) == 0 {
		return false
	}
	parts := strings.Split(p, "/")
	for _, dir := range parts[:len(parts)-1] {
		if hasAnyExact(dir, segs) {
			return true
		}
	}
	return false
}

// ruleKindOK reports whether the lower-case path lp has a kind that
// rule r accepts: any code file when r.code is set, or one of r.kinds.
// No kinds and no code flag means any file.
func ruleKindOK(lp string, r skillRule) bool {
	if r.code && isCodeFile(lp) {
		return true
	}
	if len(r.kinds) == 0 {
		return !r.code
	}
	return hasAnySuffix(lp, r.kinds)
}

// matchesRule reports whether the lower-case path lp, with base name
// base, is in the domain of rule r (see skillRule).
func matchesRule(lp, base string, r skillRule) bool {
	if hasAnyPrefix(lp, r.excludes) || hasAnySuffix(lp, r.exclKinds) ||
		hasAnyExact(base, r.exclKinds) || hasAnyDirSeg(lp, r.exclSegs) {
		return false
	}
	if hasAnyExact(lp, r.exacts) || hasAnyExact(base, r.bases) {
		return true
	}
	kindOK := ruleKindOK(lp, r)
	if len(r.scopes) > 0 && hasAnyPrefix(lp, r.scopes) && kindOK {
		return true
	}
	if len(r.scopes) == 0 && (len(r.kinds) > 0 || r.code) && kindOK {
		return true
	}
	return len(r.tokens) > 0 && hasAnySubstr(lp, r.tokens) &&
		(len(r.tokScopes) == 0 || hasAnyPrefix(lp, r.tokScopes))
}

// unscopedSkills run when a path is in no review domain, so an unknown
// kind of file is still read by a security and a defect reviewer.
var unscopedSkills = []string{"security-review", "defect-hunting-review"}

// pathDomains returns each reviewer whose domain holds p, in rule
// order, or nil when p is in no review domain.
func pathDomains(p string) []string {
	lp := strings.ToLower(p)
	base := path.Base(lp)
	var out []string
	for _, rules := range [][]skillRule{codeRules, areaRules,
		domainRules} {
		for _, r := range rules {
			if matchesRule(lp, base, r) && !slices.Contains(out, r.skill) {
				out = append(out, r.skill)
			}
		}
	}
	return out
}

// addPathSkills adds every reviewer pathReviewers(p) names, with a
// reason that says why: a domain reviewer, the fallback for a path in
// no domain, or the fallback for code outside the security domains.
func addPathSkills(need map[string]string, p string) {
	domains := pathDomains(p)
	for _, s := range pathReviewers(p) {
		reason := "domain path changed (" + showPath(p) + ")"
		switch {
		case len(domains) == 0:
			reason = "path in no review domain (" + showPath(p) + ")"
		case !slices.Contains(domains, s):
			reason = "code path outside the security domains (" +
				showPath(p) + ")"
		}
		addSkill(need, s, reason)
	}
}

// isCodeFile is the one definition of "a code file" for the review
// domains (spec 00 §3.2, REQ-00-133): the gate's source list
// (IsSource, which holds BUCK), plus the codeKinds it lacks (.js,
// .mjs, .cjs). Every "any code" rule uses it, so a language added to
// IsSource reaches every such reviewer at once.
// Example: "BUCK", "a.go", and "proofs/a.lean" are; "a.md" is not.
func isCodeFile(p string) bool {
	lp := strings.ToLower(p)
	return IsSource(p) || hasAnySuffix(lp, codeKinds)
}

// isPlainDoc reports whether p is a plain document (docKinds: .md,
// .adoc, .txt). Example: "docs/a.md" is; "installer/linux/postinst"
// and "ui/logo.png" are not.
func isPlainDoc(p string) bool {
	return hasAnySuffix(strings.ToLower(p), docKinds)
}

// outsideSecurity reports whether p, whose domain reviewers are
// skills, is not a plain document and is outside every security
// domain. It is deny-by-default: any file kind that is not a plain
// document counts, so an unknown kind (an extensionless install
// script, an image, a data file) cannot slip past. A catch-all rule
// (such as separation-of-concerns) must not hide such a path from the
// security and defect reviewers (E-137). Example:
// "installer/linux/postinst", "tools/x.go", and "ui/logo.png" are
// outside; "internal/gate/a.go" and "docs/a.md" are not.
func outsideSecurity(p string, skills []string) bool {
	return !isPlainDoc(p) && !slices.Contains(skills, "security-review")
}

// pathReviewers returns every reviewer that must read p: its domain
// reviewers, or unscopedSkills when it is in no domain, plus
// unscopedSkills when outsideSecurity holds.
func pathReviewers(p string) []string {
	skills := pathDomains(p)
	if len(skills) > 0 && !outsideSecurity(p, skills) {
		return skills
	}
	out := slices.Clone(skills)
	for _, s := range unscopedSkills {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// isSpecTreePath reports whether p is a tracked file under specs/.
// Example: "specs/00-gates.md" and "Specs/a" are; "docs/a.md" is not.
func isSpecTreePath(p string) bool {
	return strings.HasPrefix(strings.ToLower(p), "specs/")
}

// specReadPaths lists every path spec-depth-review must read: every
// changed path plus every tracked specs/ file. It returns nil only
// when the change is unknown, so that reviewer reads the whole change.
// A known change with no path to read returns an empty non-nil slice.
func specReadPaths(idx *Index) []string {
	if idx == nil || idx.Changed == nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(idx.Changed))
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		out = append(out, p)
	}
	for _, p := range idx.Changed {
		add(p)
	}
	for p := range idx.Paths {
		if isSpecTreePath(p) {
			add(p)
		}
	}
	for _, e := range idx.Entries {
		if isSpecTreePath(e.Path) {
			add(e.Path)
		}
	}
	if len(out) == 0 {
		return []string{}
	}
	sort.Strings(out)
	return out
}

// NeededPaths maps each needed reviewer to the changed paths it must
// read (REQ-00-133). The canaries, and every reviewer of a full or
// fail-closed sweep, read the whole change: nil means every path. The
// one exception is spec-depth-review, which reads every tracked
// specs/ file plus every changed path. Pinned builders read nothing.
// Example: for internal/gate/text_test.go and docs/user-manual.md,
// documentation reads only docs/user-manual.md; for
// internal/gate/text.go and docs/user-manual.md, security-review
// reads only internal/gate/text.go while documentation reads both.
func NeededPaths(idx *Index, full bool) map[string][]string {
	need := requiredFor(idx)
	whole := full || misraWhy(idx) != ""
	if full {
		need = requiredAll(idx)
	}
	out := map[string][]string{}
	for name := range need {
		if name == specDepthSkill {
			out[name] = specReadPaths(idx)
			continue
		}
		if !builderNames[name] && (whole || canaryNames[name] ||
			name == misraReview) {
			out[name] = nil
		}
	}
	if whole {
		return out
	}
	for _, p := range idx.Changed {
		for _, s := range pathReviewers(p) {
			if !canaryNames[s] {
				out[s] = append(out[s], p)
			}
		}
	}
	return out
}

func waveRank(w string) int {
	switch w {
	case "canary":
		return 0
	case "all":
		return 1
	default:
		return 2
	}
}

// NeededSkills returns the ordered list of skills needed for idx, or the
// full 52-skill sweep when full is true.
func NeededSkills(idx *Index, full bool) []NeededSkill {
	need := requiredFor(idx)
	if full {
		need = requiredAll(idx)
	}
	out := make([]NeededSkill, 0, len(need))
	for name, reason := range need {
		out = append(out, NeededSkill{
			Name: name, Wave: expectedWave(name),
			Tier: modelTier(name), Reason: reason,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		ri, rj := waveRank(out[i].Wave), waveRank(out[j].Wave)
		if ri != rj {
			return ri < rj
		}
		return out[i].Name < out[j].Name
	})
	return out
}
