// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// TestEverySkillReachable verifies that non-fail-closed concrete paths
// reach all 52 skills, CUDA triggers all 52 skills plus the MISRA
// review (53), and NeededSkills --full
// covers every skill.
func TestEverySkillReachable(t *testing.T) {
	t.Parallel()
	samples := []string{
		"docs/user-manual.md",
		"docs/performance.md",
		"docs/evolution/run-1.md",
		"internal/gate/text_test.go",
		"internal/gate/cache.go",
		"cmd/lm-gate/main.go",
		"ui/app.ts",
		"modules/mod_learn/rank.go",
		"engine_rust/src/lib.rs",
		"wp-plugin/plugin.php",
		"xenforo-addon/addon.php",
		"migrations/001.sql",
		"go.mod",
		".github/workflows/heavy.yml",
		"cmd/lm/main.go",
	}
	got := requiredSkills(samples)
	for _, s := range allSkills() {
		if got[s] == "" {
			t.Errorf("skill %q never triggered by sample paths", s)
		}
	}
	cuda := requiredSkills([]string{"engine_cuda/kernel.cu"})
	if len(cuda) != 53 || cuda[misraReview] == "" {
		t.Errorf("CUDA fail-closed need = %d, want 53 with %s",
			len(cuda), misraReview)
	}
	full := NeededSkills(&Index{Changed: []string{"docs/a.md"}}, true)
	if len(full) != 52 {
		t.Fatalf("full docs sweep = %d skills, want 52", len(full))
	}
	fullCuda := NeededSkills(
		&Index{Changed: []string{"engine_cuda/k.cu"}}, true)
	if len(fullCuda) != 53 {
		t.Fatalf("full CUDA sweep = %d skills, want 53", len(fullCuda))
	}
}

func TestNeededSkillsOrderingAndTiers(t *testing.T) {
	t.Parallel()
	list := NeededSkills(&Index{Changed: []string{"wp-plugin/a.php"}},
		false)
	prevWave, prevName := -1, ""
	seen := map[string]NeededSkill{}
	for _, item := range list {
		seen[item.Name] = item
		r := waveRank(item.Wave)
		if r < prevWave || (r == prevWave && item.Name <= prevName) {
			t.Fatalf("order broken at %+v after %q", item, prevName)
		}
		prevWave, prevName = r, item.Name
	}
	checks := map[string]struct{ wave, tier string }{
		"code-review":                {"canary", "strong"},
		"adversarial-review":         {"canary", "strong"},
		"spec-compliance-review":     {"canary", "strong"},
		"jit-tests-review":           {"canary", "fast"},
		"security-review":            {"all", "strong"},
		"wordpress-connector-review": {"all", "fast"},
		"google-standards":           {"pin", "pin"},
		"spec-depth-review":          {"canary", "strong"},
	}
	for name, want := range checks {
		got, ok := seen[name]
		if !ok || got.Wave != want.wave || got.Tier != want.tier {
			t.Errorf("%s: got=%+v want wave=%q tier=%q", name, got,
				want.wave, want.tier)
		}
	}
	cuda := NeededSkills(&Index{Changed: []string{"engine_cuda/k.cu"}},
		false)
	foundMisra := false
	for _, item := range cuda {
		if item.Name == misraReview {
			foundMisra = true
			if item.Wave != "all" || item.Tier != "strong" {
				t.Fatalf("misra entry=%+v want all/strong", item)
			}
		}
	}
	if !foundMisra {
		t.Fatal("CUDA NeededSkills missing misra-safety-rules/review")
	}
	formatted := FormatNeeded(list)
	if !strings.Contains(formatted,
		"wordpress-connector-review | all | fast |") {
		t.Fatalf("FormatNeeded missing wp entry:\n%s", formatted)
	}
}

func TestRequiredSkillsSubmoduleAndBadPathFailClosed(t *testing.T) {
	t.Parallel()
	sub := &Index{Changed: []string{"sub"},
		Modes: map[string]string{"sub": "160000"}}
	need := requiredFor(sub)
	if len(need) != 53 {
		t.Fatalf("submodule must fail closed to 53 skills, got %d",
			len(need))
	}
}

// TC-167: a staged engine_cuda/ path with no MISRA review record is
// refused at signing, and the refusal names the record.
func TestReceiptNeedsMisraForCuda(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "root")
	writeAt(t, dir, "engine_cuda/k.cu", "int x;\n")
	runGit(t, dir, "add", "engine_cuda/k.cu")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: skillRecords(t, dir, idx)}
	err = validateReviews(dir, idx, &rev)
	if err == nil || !strings.Contains(err.Error(), misraReview) {
		t.Fatalf("signing must name %s: %v", misraReview, err)
	}
}

func TestDocAndExcludedPathScopes(t *testing.T) {
	t.Parallel()
	docCases := []struct {
		path, wantExtra string
		count           int
	}{
		{"docs/a.adoc", "documentation", 21},
		{"docs/notes.txt", "documentation", 21},
		{"docs/performance.md", "performance-review", 22},
		{"docs/evolution/run-1.md", "candidate-evolution", 22},
		{"docs/wordpress.md", "wordpress-connector-review", 22},
		{"docs/privacy.md", "privacy-redaction-review", 22},
	}
	for _, c := range docCases {
		got := requiredSkills([]string{c.path})
		if len(got) != c.count || got[c.wantExtra] == "" ||
			got["security-review"] != "" {
			t.Errorf("%s: len=%d extra=%q sec=%q", c.path, len(got),
				got[c.wantExtra], got["security-review"])
		}
	}
}

// TC-226: A1A7 domain triggers (REQ-00-133): each path wakes the
// reviewers whose domain holds it, and no code reviewer reads plain
// text.
func TestNonDocDomainScopes(t *testing.T) {
	t.Parallel()
	nonDocCases := []struct {
		path      string
		want, not []string
	}{
		{"AGENTS.md", []string{"security-review", "documentation"},
			[]string{"defect-hunting-review"}},
		{"specs/00-gates.md", []string{"security-review",
			"documentation", "clean-room-ip-review",
			"privacy-redaction-review"}, []string{"defect-hunting-review",
			"maintainability-review"}},
		{".opencode/a.md", []string{"security-review", "documentation"},
			[]string{"defect-hunting-review"}},
		{".opencode/config.json", []string{"security-review"}, nil},
		{"plugins/a.md", []string{"security-review", "documentation",
			"qa-review"}, nil},
		{"scripts/a.txt", []string{"security-review", "documentation"},
			[]string{"separation-of-concerns"}},
		{"wp-plugin/readme.txt", []string{"security-review",
			"documentation", "wordpress-connector-review"}, nil},
		{"tests/fixtures/secret.txt", []string{
			"privacy-redaction-review", "documentation"}, nil},
		{"migrations/README.md", []string{"database-review",
			"documentation"}, nil},
		{"third_party/LICENSE.txt", []string{"clean-room-ip-review",
			"supply-chain-license-review"}, []string{"documentation"}},
	}
	for _, c := range nonDocCases {
		got := requiredSkills([]string{c.path})
		for _, s := range c.want {
			if got[s] == "" {
				t.Errorf("%s must trigger %s", c.path, s)
			}
		}
		for _, s := range c.not {
			if got[s] != "" {
				t.Errorf("%s must not trigger %s", c.path, s)
			}
		}
	}
}

func TestSubstrAndExactAreaRules(t *testing.T) {
	t.Parallel()
	cases := []struct {
		path, want string
	}{
		{"internal/gate/secret.go", "privacy-redaction-review"},
		{"internal/gate/wp_helper.go", "wordpress-connector-review"},
		{"internal/gate/xenforo.go", "xenforo-connector-review"},
		{"internal/gate/bench.go", "performance-review"},
		{"internal/gate/bench.go", "scalability-review"},
		{"scripts/tier2.sh", "tdd-review"},
		{"scripts/pin-gate.sh", "storage-backup-review"},
		{"scripts/gate.sh", "supply-chain-license-review"},
		{"BUCK", "supply-chain-license-review"},
		{".github/workflows/cache-prune.yml",
			"caching-consistency-review"},
		{"modules/mod_bridge/sync.go", "wordpress-connector-review"},
		{"modules/mod_bridge/sync.go", "xenforo-connector-review"},
	}
	for _, c := range cases {
		if got := requiredSkills([]string{c.path}); got[c.want] == "" {
			t.Errorf("%s must trigger %s", c.path, c.want)
		}
	}
	multi := requiredSkills([]string{
		"internal/gate/secret.go", "internal/gate/deny.go",
	})
	reason := multi["privacy-redaction-review"]
	if !strings.Contains(reason, "secret.go") ||
		strings.Contains(reason, "deny.go") {
		t.Fatalf("first reason must win, got %q", reason)
	}
}

var hardenedGapCases = []struct{ path, want string }{
	{"modules/mod_a/a.go", "tdd-review"},
	{"cmd/a/main.go", "tdd-review"},
	{"engine_rust/src/a.rs", "tdd-review"},
	{"engine_cuda/k.cu", "tdd-review"},
	{"ui/a.ts", "tdd-review"},
	{"wp-plugin/a.php", "tdd-review"},
	{"xenforo-addon/a.php", "tdd-review"},
	{"vendor/FooTest.php", "tdd-review"},
	{"specs/01.md", "privacy-redaction-review"},
	{"tests/a.go", "privacy-redaction-review"},
	{"engine_rust/a.rs", "privacy-redaction-review"},
	{"scripts/redact.sh", "privacy-redaction-review"},
	{"modules/mod_shell/a.go", "database-review"},
	{"modules/mod_gate/a.go", "database-review"},
	{"modules/mod_bridge/a.go", "database-review"},
	{"specs/01.md", "clean-room-ip-review"},
	{"docs/methods/a.md", "clean-room-ip-review"},
	{"modules/mod_discover/a.go", "clean-room-ip-review"},
	{"modules/mod_gate/a.go", "clean-room-ip-review"},
	{"modules/mod_corpus/a.go", "fuzz-parser-review"},
	{"modules/mod_telemetry/a.go", "fuzz-parser-review"},
	{"modules/mod_gate/a.go", "fuzz-parser-review"},
	{"modules/mod_gate/a.go", "performance-review"},
	{"modules/mod_shell/a.go", "performance-review"},
	{"ui/a.ts", "performance-review"},
	{"modules/mod_gate/a.go", "scalability-review"},
	{"modules/mod_telemetry/a.go", "scalability-review"},
	{"modules/mod_shell/a.go", "caching-consistency-review"},
	{"third_party/lib/a.c", "supply-chain-license-review"},
	{"composer.json", "supply-chain-license-review"},
	{"composer.lock", "supply-chain-license-review"},
	{"modules/mod_bridge/a.go", "xenforo-connector-review"},
	{"modules/mod_bridge/a.go", "wordpress-connector-review"},
	{"modules/mod_telemetry/xenforo.go", "xenforo-connector-review"},
	{"modules/mod_telemetry/wordpress.go",
		"wordpress-connector-review"},
}

func TestSkillScopeHardenedGaps(t *testing.T) {
	t.Parallel()
	for _, c := range hardenedGapCases {
		if got := requiredSkills([]string{c.path}); got[c.want] == "" {
			t.Errorf("%s must trigger %s", c.path, c.want)
		}
	}
	baselines := []struct {
		path string
		want int
	}{
		{"docs/user-manual.md", 22},
		{"README.md", 21},
		{"internal/gate/text.go", 25},
	}
	for _, b := range baselines {
		if got := len(requiredSkills([]string{b.path})); got != b.want {
			t.Errorf("%s: got %d skills, want %d", b.path, got, b.want)
		}
	}
}

func TestSkillScopeNoFalseSubstrings(t *testing.T) {
	t.Parallel()
	falsePaths := []string{
		"docs/hard-block-matrix.md",
		"docs/grace-period.md",
		"docs/workbench-notes.md",
	}
	banned := []string{
		"race-conditions-review",
		"performance-review",
		"scalability-review",
	}
	for _, p := range falsePaths {
		got := requiredSkills([]string{p})
		for _, skill := range banned {
			if got[skill] != "" {
				t.Errorf("%s must not trigger %s (got %q)", p, skill,
					got[skill])
			}
		}
	}
	wantCases := []struct{ path, want string }{
		{"internal/gate/lock_test.go", "race-conditions-review"},
		{"internal/gate/async_job.go", "race-conditions-review"},
		{"internal/gate/freeze_gh.go", "race-conditions-review"},
		{"internal/gate/secrets.go", "privacy-redaction-review"},
		{"internal/gate/denylist.go", "privacy-redaction-review"},
		{"internal/gate/heavy-bench.sh", "performance-review"},
		{"internal/gate/heavy-bench.sh", "scalability-review"},
	}
	for _, c := range wantCases {
		if got := requiredSkills([]string{c.path}); got[c.want] == "" {
			t.Errorf("%s must trigger %s", c.path, c.want)
		}
	}
}
