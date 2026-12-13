// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"path"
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

type skillRule struct {
	skill    string
	prefixes []string
	substrs  []string
	suffixes []string
	bases    []string
	exacts   []string
}

var strongReviewers = map[string]bool{
	"spec-compliance-review": true, "code-review": true,
	"adversarial-review": true, "security-review": true,
	misraReview: true,
}

var mediumCodeSkills = []string{
	"security-review", "defect-hunting-review", "regression-review",
	"architecture-review", "maintainability-review",
	"separation-of-concerns", "resilience-fault-review",
	"observability-review", "policy-guardrail-review",
}

var docExcludedPrefixes = []string{
	".opencode/", "plugins/", "contracts/", ".github/", ".githooks/",
	"scripts/", "internal/", "cmd/", "modules/", "engine_rust/",
	"engine_cuda/", "proofs/", "ui/", "wp-plugin/", "xenforo-addon/",
	"installer/", "specs/", "tests/", "migrations/", "third_party/",
}

var docExcludedBases = []string{
	"agents.md", "claude.md", "gemini.md", "license", "notice",
	"license.txt", "notice.txt",
}

var areaSkillRules = []skillRule{
	{skill: "privacy-redaction-review",
		prefixes: []string{"modules/", "cmd/", "ui/", "plugins/",
			"wp-plugin/", "xenforo-addon/", "contracts/", "specs/",
			"tests/", "engine_rust/", "scripts/"},
		substrs: []string{"deny", "secret", "redact", "privacy"}},
	{skill: "tdd-review",
		prefixes: []string{"tests/", "scripts/heavy-", "modules/",
			"cmd/", "engine_rust/", "engine_cuda/", "ui/",
			"wp-plugin/", "xenforo-addon/"},
		suffixes: []string{"_test.go", "_test.rs", ".spec.ts",
			".test.ts", "test.php"},
		exacts: []string{"scripts/tier2.sh"}},
	{skill: "qa-review",
		prefixes: []string{"cmd/", "modules/", "ui/", "installer/",
			"plugins/", "wp-plugin/", "xenforo-addon/",
			".github/workflows/"}},
	{skill: "fuzz-parser-review",
		prefixes: []string{"engine_rust/", "wp-plugin/", "xenforo-addon/",
			"modules/mod_corpus/", "modules/mod_telemetry/",
			"modules/mod_gate/"},
		substrs: []string{"fuzz", "parse", "decode", "lexer", "token"}},
	{skill: "race-conditions-review",
		prefixes: []string{"cmd/", "modules/", "engine_rust/",
			"engine_cuda/"},
		substrs: []string{"race", "lock", "sync", "async", "http",
			"freeze_gh"}},
	{skill: "concurrency-idempotency-review",
		prefixes: []string{"cmd/", "modules/", "engine_rust/",
			"engine_cuda/", ".github/workflows/"}},
	{skill: "performance-review",
		prefixes: []string{"engine_rust/", "engine_cuda/",
			"modules/mod_corpus/", "modules/mod_graph/",
			"modules/mod_discover/", "modules/mod_learn/",
			"modules/mod_gate/", "modules/mod_shell/", "ui/"},
		substrs: []string{"bench"},
		exacts:  []string{"docs/performance.md"}},
	{skill: "scalability-review",
		prefixes: []string{"engine_rust/", "engine_cuda/",
			"modules/mod_corpus/", "modules/mod_graph/",
			"modules/mod_discover/", "modules/mod_ledger/",
			"modules/mod_learn/", "modules/mod_gate/",
			"modules/mod_telemetry/"},
		substrs: []string{"bench"}},
	{skill: "frontend-state-review",
		prefixes: []string{"ui/"},
		suffixes: []string{".ts", ".tsx", ".html", ".css", ".scss"}},
	{skill: "accessibility-i18n-review",
		prefixes: []string{"ui/", "wp-plugin/", "xenforo-addon/"},
		suffixes: []string{".html", ".css", ".scss"}},
	{skill: "operator-ux-review",
		prefixes: []string{"ui/", "cmd/", "installer/", "plugins/",
			"wp-plugin/", "xenforo-addon/"},
		exacts: []string{"docs/user-manual.md"}},
	{skill: "web-app-runtime-review",
		prefixes: []string{"cmd/", "installer/", "modules/mod_shell/",
			"ui/", "scripts/lm"}},
	{skill: "api-contract-review",
		prefixes: []string{"contracts/", "cmd/", "modules/mod_shell/",
			"modules/mod_bridge/", "plugins/", "wp-plugin/",
			"xenforo-addon/"}},
	{skill: "database-review",
		prefixes: []string{"migrations/", "modules/mod_corpus/",
			"modules/mod_graph/", "modules/mod_ledger/",
			"modules/mod_discover/", "modules/mod_learn/",
			"modules/mod_telemetry/", "modules/mod_shell/",
			"modules/mod_gate/", "modules/mod_bridge/"},
		suffixes: []string{".sql"}},
	{skill: "storage-backup-review",
		prefixes: []string{"migrations/", "installer/",
			"modules/mod_shell/", "modules/mod_corpus/",
			"modules/mod_ledger/", "internal/gate/cache",
			"internal/gate/receipt"},
		suffixes: []string{".sql"},
		exacts: []string{"scripts/pin-gate.sh",
			".github/workflows/cache-prune.yml"}},
	{skill: "caching-consistency-review",
		prefixes: []string{"modules/mod_corpus/", "modules/mod_graph/",
			"modules/mod_discover/", "modules/mod_learn/",
			"modules/mod_shell/", "internal/gate/cache"},
		exacts: []string{".github/workflows/cache-prune.yml"}},
	{skill: "ml-ranking-eval-review",
		prefixes: []string{"modules/mod_learn/", "modules/mod_discover/",
			"engine_rust/"}},
	{skill: "candidate-evolution",
		prefixes: []string{"modules/mod_learn/", "docs/evolution/"}},
	{skill: "clean-room-ip-review",
		prefixes: []string{"engine_rust/", "engine_cuda/", "proofs/",
			"third_party/", "specs/", "docs/methods/",
			"modules/mod_discover/", "modules/mod_gate/"},
		bases: []string{"go.mod", "go.sum", "cargo.toml", "cargo.lock",
			"package.json", "pnpm-lock.yaml", "license", "notice",
			"license.txt", "notice.txt"}},
	{skill: "supply-chain-license-review",
		prefixes: []string{".github/workflows/", "installer/",
			"scripts/pin-", ".goreleaser", ".githooks/", ".cargo/",
			"third_party/"},
		suffixes: []string{".bzl"},
		bases: []string{"go.mod", "go.sum", "cargo.toml", "cargo.lock",
			"package.json", "pnpm-lock.yaml", "composer.json",
			"composer.lock", "license", "notice", "license.txt",
			"notice.txt", "rust-toolchain", "rust-toolchain.toml",
			".buckconfig", "buck", "clippy.toml", ".clippy.toml",
			"deny.toml", ".deny.toml", "audit.toml", ".audit.toml",
			"rustfmt.toml", ".rustfmt.toml", "lefthook.yml",
			"lean-toolchain", "lake-manifest.json"},
		exacts: []string{"scripts/gate.sh"}},
	{skill: "xenforo-connector-review",
		prefixes: []string{"xenforo-addon/", "modules/mod_bridge/",
			"modules/mod_telemetry/", "contracts/plugin-suggestion"},
		substrs: []string{"xenforo"}},
	{skill: "wordpress-connector-review",
		prefixes: []string{"wp-plugin/", "modules/mod_bridge/",
			"modules/mod_telemetry/", "contracts/plugin-suggestion"},
		substrs: []string{"wordpress", "wp-", "wp_"}},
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

func isDocExt(lp string) bool {
	return strings.HasSuffix(lp, ".md") ||
		strings.HasSuffix(lp, ".adoc") || strings.HasSuffix(lp, ".txt")
}

func isDocOnlyPath(lp string) bool {
	if !isDocExt(lp) || hasAnyPrefix(lp, docExcludedPrefixes) {
		return false
	}
	return !hasAnyExact(path.Base(lp), docExcludedBases)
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

func matchesRule(lp, base string, r skillRule) bool {
	return hasAnyPrefix(lp, r.prefixes) ||
		hasAnySubstr(lp, r.substrs) ||
		hasAnySuffix(lp, r.suffixes) ||
		hasAnyExact(base, r.bases) ||
		hasAnyExact(lp, r.exacts)
}

func addPathSkills(need map[string]string, p string) {
	lp := strings.ToLower(p)
	if isDocOnlyPath(lp) {
		addSkill(need, "documentation",
			"documentation change ("+showPath(p)+")")
	} else {
		codeReason := "code change (" + showPath(p) + ")"
		for _, s := range mediumCodeSkills {
			addSkill(need, s, codeReason)
		}
		if isDocExt(lp) || strings.HasPrefix(lp, ".opencode/") {
			addSkill(need, "documentation",
				"documentation change ("+showPath(p)+")")
		}
	}
	base := path.Base(lp)
	areaReason := "area path changed (" + showPath(p) + ")"
	for _, r := range areaSkillRules {
		if matchesRule(lp, base, r) {
			addSkill(need, r.skill, areaReason)
		}
	}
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
// full 44-skill sweep when full is true.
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

// FormatNeeded formats needed skills as plain pipe-delimited lines.
func FormatNeeded(list []NeededSkill) string {
	var b strings.Builder
	for _, s := range list {
		fmt.Fprintf(&b, "%s | %s | %s | %s\n", s.Name, s.Wave,
			s.Tier, s.Reason)
	}
	return b.String()
}
