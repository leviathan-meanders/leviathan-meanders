// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path"
	"strings"
)

// The frozen A1A6 trigger rules. Gate A1A6 woke 9 code reviewers on
// every code path and many area reviewers on whole folders. Gate A1A7
// (skill_rules.go) wakes only the reviewers whose domain holds a path.
// A1A6 receipts on commits at or before the receipt-format baseline
// are still checked by these rules, so this file never changes
// (spec 00 E-102, REQ-00-133). Example: an old ticket is checked
// against the old price list, not today's.

var a1a6CodeSkills = []string{
	"security-review", "defect-hunting-review", "regression-review",
	"architecture-review", "maintainability-review",
	"separation-of-concerns", "resilience-fault-review",
	"observability-review", "policy-guardrail-review",
}

type a1a6Rule struct {
	skill    string
	prefixes []string
	substrs  []string
	suffixes []string
	bases    []string
	exacts   []string
}

var a1a6DocPrefixes = []string{
	".opencode/", "plugins/", "contracts/", ".github/", "scripts/",
	"internal/", "cmd/", "modules/", "engine_rust/", "engine_cuda/",
	"proofs/", "ui/", "wp-plugin/", "xenforo-addon/", "installer/",
	"specs/", "tests/", "migrations/", "third_party/",
}

var a1a6DocBases = []string{
	"agents.md", "claude.md", "gemini.md", "license", "notice",
	"license.txt", "notice.txt",
}

var a1a6AreaRules = []a1a6Rule{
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
			"scripts/pin-", ".goreleaser", "scripts/hooks/", ".cargo/",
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

func a1a6IsDocExt(lp string) bool {
	return strings.HasSuffix(lp, ".md") ||
		strings.HasSuffix(lp, ".adoc") || strings.HasSuffix(lp, ".txt")
}

func a1a6IsDocOnly(lp string) bool {
	if !a1a6IsDocExt(lp) || hasAnyPrefix(lp, a1a6DocPrefixes) {
		return false
	}
	return !hasAnyExact(path.Base(lp), a1a6DocBases)
}

func a1a6Matches(lp, base string, r a1a6Rule) bool {
	return hasAnyPrefix(lp, r.prefixes) ||
		hasAnySubstr(lp, r.substrs) ||
		hasAnySuffix(lp, r.suffixes) ||
		hasAnyExact(base, r.bases) ||
		hasAnyExact(lp, r.exacts)
}

func a1a6AddPathSkills(need map[string]string, p string) {
	lp := strings.ToLower(p)
	if a1a6IsDocOnly(lp) {
		addSkill(need, "documentation",
			"documentation change ("+showPath(p)+")")
	} else {
		codeReason := "code change (" + showPath(p) + ")"
		for _, s := range a1a6CodeSkills {
			addSkill(need, s, codeReason)
		}
		if a1a6IsDocExt(lp) || strings.HasPrefix(lp, ".opencode/") {
			addSkill(need, "documentation",
				"documentation change ("+showPath(p)+")")
		}
	}
	base := path.Base(lp)
	areaReason := "area path changed (" + showPath(p) + ")"
	for _, r := range a1a6AreaRules {
		if a1a6Matches(lp, base, r) {
			addSkill(need, r.skill, areaReason)
		}
	}
}
