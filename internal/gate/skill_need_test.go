// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TC-165, TC-166, TC-277: A1A7 domain-scoped skill selection and
// REQ-00-167 quality canaries.
func TestRequiredSkillsScoped(t *testing.T) {
	t.Parallel()
	empty := requiredSkills([]string{})
	if len(empty) != 20 {
		t.Fatalf("empty change needs 20 skills, got %d: %v",
			len(empty), keys(empty))
	}
	docs := requiredSkills([]string{"docs/user-manual.md"})
	if len(docs) != 22 || docs["documentation"] == "" ||
		docs["operator-ux-review"] == "" ||
		docs["security-review"] != "" ||
		docs["database-review"] != "" {
		t.Fatalf("docs user-manual scope mismatch: %v", keys(docs))
	}
	readme := requiredSkills([]string{"README.md"})
	if len(readme) != 21 || readme["documentation"] == "" ||
		readme["operator-ux-review"] != "" ||
		readme["wordpress-connector-review"] != "" ||
		readme["xenforo-connector-review"] != "" {
		t.Fatalf("README scope mismatch: %v", keys(readme))
	}
	code := requiredSkills([]string{"internal/gate/text.go"})
	// Gate tooling is not app architecture (A1A7, REQ-00-133).
	if len(code) != 25 || code["security-review"] == "" ||
		code["architecture-review"] != "" ||
		code["frontend-state-review"] != "" ||
		code["database-review"] != "" ||
		code["xenforo-connector-review"] != "" {
		t.Fatalf("code scope mismatch (%d): %v", len(code), keys(code))
	}
	contract := requiredSkills(
		[]string{"contracts/plugin-suggestion.v1.json"})
	if contract["wordpress-connector-review"] == "" ||
		contract["xenforo-connector-review"] == "" ||
		contract["api-contract-review"] == "" {
		t.Fatalf("plugin contract must trigger WP, XF, API: %v",
			keys(contract))
	}
	wp := requiredSkills([]string{"wp-plugin/leviathan.php"})
	if wp["wordpress-connector-review"] == "" ||
		wp["xenforo-connector-review"] != "" {
		t.Fatalf("wp-plugin scope mismatch: %v", keys(wp))
	}
	for _, q := range []string{"consistency-review",
		"unfinished-work-review", "worked-example-review"} {
		if empty[q] == "" || docs[q] == "" || code[q] == "" ||
			modelTier(q) != "strong" {
			t.Fatalf("quality canary %s: need=%q/%q/%q tier=%q",
				q, empty[q], docs[q], code[q], modelTier(q))
		}
	}
}

// TC-167, E-100: a CUDA path fails closed to all 52 skills plus
// misra-safety-rules/review (53 records total).
func TestRequiredSkillsCuda(t *testing.T) {
	t.Parallel()
	for _, changed := range [][]string{
		{"engine_cuda/k.cu"}, {"Engine_CUDA/k.cu"},
		{"AGENTS.md", "docs/a.md", "engine_cuda/k.cu"},
		{"sub/kernel.cuh"},
	} {
		need := requiredSkills(changed)
		if len(need) != 53 ||
			!strings.Contains(need[misraReview], "is CUDA code") {
			t.Errorf("%v CUDA need = %d, want 53 with MISRA (%q)",
				changed, len(need), need[misraReview])
		}
	}
	if requiredSkills([]string{"ui/a.ts"})[misraReview] != "" {
		t.Fatal("a UI change must not need the MISRA review")
	}
}

// E-101: a path that cannot be trusted may be CUDA code on Windows,
// so it fails closed to all 52 skills + MISRA.
func TestRequiredSkillsDoubtNeedsMisra(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"ENGINE~1/k.cu":           "Windows reads another way",
		"docs/../internal/gate/a": `has a "." or ".." segment`,
		"docs/a\x00b.md":          "control byte",
		"docs/ä.md":               "non-ASCII",
		`docs\a.md`:               "Windows reads another way",
		"docs//a.md":              "double slash",
		"engine_cuda./k.cu":       "dot or a blank",
		"docs/ a.md":              "dot or a blank",
		"":                        "must be 1 to",
		strings.Repeat("a", 1025): "must be 1 to",
	}
	for p, want := range cases {
		need := requiredSkills([]string{".github/x.yml", p})
		if len(need) != 53 || !strings.Contains(need[misraReview], want) {
			t.Errorf("%q: MISRA reason %q lacks %q (n=%d)", p,
				need[misraReview], want, len(need))
		}
	}
}

// TC-169, E-101: unknown paths, links, and too many paths fail closed
// to all 52 skills + MISRA.
func TestRequiredSkillsFailClosed(t *testing.T) {
	t.Parallel()
	need := requiredSkills(nil)
	if len(need) != 53 || need[misraReview] != needAll {
		t.Fatalf("unknown paths need 52 skills and the MISRA review, "+
			"got %d", len(need))
	}
	many := make([]string, maxNeedPaths+1)
	for i := range many {
		many[i] = "docs/a.md"
	}
	if got := requiredSkills(many); len(got) != 53 ||
		!strings.Contains(got[misraReview], "not checked one by one") {
		t.Fatalf("too many paths must need all 53: %d", len(got))
	}
}

// TC-168: the skill list holds exactly the 52 skill folders, so a new
// skill folder cannot be left out of the gate.
func TestSkillMapCoversEverySkill(t *testing.T) {
	t.Parallel()
	dir := filepath.Join("..", "..", ".opencode", "skills")
	ents, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var disk []string
	for _, e := range ents {
		if e.IsDir() {
			disk = append(disk, e.Name())
		}
	}
	have := allSkills()
	sort.Strings(disk)
	sort.Strings(have)
	if !slices.Equal(disk, have) {
		t.Fatalf("skill folders %v\nlist %v", disk, have)
	}
	if len(have) != 52 || len(slices.Compact(slices.Clone(have))) != 52 {
		t.Fatalf("the list must hold 52 different skills, got %d",
			len(have))
	}
}

func TestMissingSkillNamesSkill(t *testing.T) {
	t.Parallel()
	need := map[string]string{"b": "why b", "a": "why a"}
	err := missingSkill(need, map[string]bool{"b": true})
	if err == nil || !strings.Contains(err.Error(), `"a"`) ||
		!strings.Contains(err.Error(), "why a") {
		t.Fatalf("the refusal must name the skill and why: %v", err)
	}
	if err := missingSkill(need, map[string]bool{"a": true,
		"b": true}); err != nil {
		t.Fatal(err)
	}
}

func TestKnownSkillAndFile(t *testing.T) {
	t.Parallel()
	if !knownSkill(misraReview) || !knownSkill("tdd-review") ||
		knownSkill("nope") {
		t.Fatal("knownSkill is wrong")
	}
	if skillFile(misraReview) != skillFile("misra-safety-rules") {
		t.Fatal("the MISRA review uses the MISRA skill file")
	}
}

func TestShowPathCut(t *testing.T) {
	t.Parallel()
	if got := showPath(strings.Repeat("a", 90)); !strings.HasSuffix(
		got, "...") || len(got) > 70 {
		t.Fatalf("a long path must be cut: %q", got)
	}
}

// FuzzRequiredSkills: any two changed paths keep all builders and
// canaries, preserve monotonicity, never panic, and trigger MISRA for
// any doubtful or CUDA path.
func FuzzRequiredSkills(f *testing.F) {
	f.Add("AGENTS.md", "ENGINE~1/k.cu")
	f.Add("scripts/a.sh", "engine_cuda/k.cu")
	f.Add("docs/a.md", "a\x00b")
	f.Add("docs/a.md", "ENGINE_CUDA")
	f.Add("ui/k.CU", "docs/a.md")
	f.Fuzz(func(t *testing.T, a, b string) {
		needA := requiredSkills([]string{a})
		need := requiredSkills([]string{a, b})
		for s := range builderNames {
			if need[s] == "" {
				t.Fatalf("%q, %q lost builder %s", a, b, s)
			}
		}
		for s := range canaryNames {
			if need[s] == "" {
				t.Fatalf("%q, %q lost canary %s", a, b, s)
			}
		}
		for s := range needA {
			if need[s] == "" {
				t.Fatalf("non-monotonic loss of %s for %q + %q",
					s, a, b)
			}
		}
		risky := pathDoubt(a) != "" || pathDoubt(b) != "" ||
			isCudaPath(a) || isCudaPath(b)
		if risky != (need[misraReview] != "") {
			t.Fatalf("%q, %q: MISRA need is %q", a, b, need[misraReview])
		}
	})
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// isCudaPath against a fixed table, so the fuzz oracle that uses it
// rests on cases a person checked.
func TestIsCudaPathTable(t *testing.T) {
	t.Parallel()
	yes := []string{"engine_cuda", "Engine_Cuda/x", "a/b.cu", "b.CUH"}
	no := []string{"engine_cudax/a", "xengine_cuda/a", "a.cux",
		"a.cu.txt", "docs/cuda.md", "engine-cuda/a"}
	for _, p := range yes {
		if !isCudaPath(p) {
			t.Errorf("%q is CUDA code", p)
		}
	}
	for _, p := range no {
		if isCudaPath(p) {
			t.Errorf("%q is not CUDA code", p)
		}
	}
}

// A path named exactly like the CUDA folder needs the MISRA review.
func TestRequiredSkillsCudaFolderName(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"engine_cuda", "ENGINE_CUDA", "x/k.cu",
		"x/k.CUH"} {
		if requiredSkills([]string{p})[misraReview] == "" {
			t.Errorf("%q must need the MISRA review", p)
		}
	}
}

// A changed link or submodule may point at CUDA code, so both need the
// MISRA review, and a removed one still counts.
func TestRequiredForLinkNeedsMisra(t *testing.T) {
	t.Parallel()
	for _, m := range []string{"120000", "160000"} {
		idx := &Index{Changed: []string{"docs/l"},
			Modes: map[string]string{"docs/l": m}}
		need := requiredFor(idx)
		if len(need) != 53 || !strings.Contains(need[misraReview], "link") {
			t.Errorf("mode %s need=%d, want 53 with link MISRA", m,
				len(need))
		}
		old := &Index{Changed: []string{"docs/l"},
			oldLinks: map[string]bool{"docs/l": true}}
		oldNeed := requiredFor(old)
		if len(oldNeed) != 53 ||
			!strings.Contains(oldNeed[misraReview], "link") {
			t.Errorf("old mode %s need=%d, want 53 with link MISRA", m,
				len(oldNeed))
		}
	}
}

// E-105: a submodule turned into a plain file is still a link for the
// MISRA need, because the old mode may have pointed at CUDA code.
func TestLoadIndexSubmoduleToFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	writeAt(t, dir, "docs/a.md", "a\n")
	commitAll(t, dir, "one")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"160000,"+sha+",sub")
	runGit(t, dir, "-c", "commit.gpgSign=false", "-c",
		"user.email=t@example.com", "-c", "user.name=t",
		"commit", "-q", "-m", "sub")
	blob := strings.TrimSpace(gitOut(t, dir, "rev-parse",
		"HEAD:docs/a.md"))
	runGit(t, dir, "update-index", "--add", "--cacheinfo",
		"100644,"+blob+",sub")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !idx.oldLinks["sub"] {
		t.Fatalf("160000 -> 100644 must count as an old link: %v",
			idx.Changed)
	}
	why := requiredFor(idx)[misraReview]
	if !strings.Contains(why, "link or a submodule") {
		t.Fatalf("the MISRA review must be needed: %q", why)
	}
}
