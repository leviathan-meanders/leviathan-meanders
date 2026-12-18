// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"slices"
	"strings"
	"testing"
)

// TC-225: each reviewer reads only the changed paths in its domain;
// the canaries read the whole change, builders read nothing, and a
// path in no domain goes to the security and defect reviewers.
func TestNeededPathsScoped(t *testing.T) {
	t.Parallel()
	idx := &Index{Changed: []string{"internal/gate/a.go",
		"docs/b.md", "foo.xyz"}}
	got := NeededPaths(idx, false)
	wantSpec := []string{"docs/b.md", "foo.xyz", "internal/gate/a.go"}
	if !slices.Equal(got["spec-depth-review"], wantSpec) {
		t.Errorf("spec-depth-review paths: %v, want %v",
			got["spec-depth-review"], wantSpec)
	}
	for name := range canaryNames {
		if name == "spec-depth-review" {
			continue
		}
		if p, ok := got[name]; !ok || p != nil {
			t.Errorf("canary %s must read the whole change: %v", name, p)
		}
	}
	for name := range builderNames {
		if _, ok := got[name]; ok {
			t.Errorf("builder %s reads no path", name)
		}
	}
	sec := got["security-review"]
	if !slices.Contains(sec, "internal/gate/a.go") ||
		!slices.Contains(sec, "foo.xyz") ||
		slices.Contains(sec, "docs/b.md") {
		t.Errorf("security-review paths: %v", sec)
	}
	if !slices.Equal(got["defect-hunting-review"],
		[]string{"internal/gate/a.go", "foo.xyz"}) {
		t.Errorf("defect-hunting-review paths: %v",
			got["defect-hunting-review"])
	}
	if !slices.Contains(got["documentation"], "docs/b.md") {
		t.Errorf("documentation paths: %v", got["documentation"])
	}
	for name := range got {
		if requiredFor(idx)[name] == "" {
			t.Errorf("%s has paths but is not needed", name)
		}
	}
}

// TC-225: a full or fail-closed sweep gives every reviewer the whole
// change, MISRA included, and the format marks it with "*".
func TestNeededPathsWholeAndFormat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		idx  *Index
		full bool
		want int
		spec []string
	}{
		{&Index{Changed: []string{"engine_cuda/k.cu"}}, false, 47,
			[]string{"engine_cuda/k.cu"}},
		{&Index{}, false, 47, nil},
		{&Index{Changed: []string{"docs/a.md"}}, true, 46,
			[]string{"docs/a.md"}},
	} {
		got := NeededPaths(c.idx, c.full)
		if len(got) != c.want {
			t.Errorf("%+v: %d reviewers, want %d", c.idx, len(got),
				c.want)
		}
		for name, p := range got {
			if name == "spec-depth-review" {
				continue
			}
			if p != nil {
				t.Errorf("%s must read the whole change: %v", name, p)
			}
		}
		if !slices.Equal(got["spec-depth-review"], c.spec) {
			t.Errorf("%+v: spec-depth-review paths %v, want %v",
				c.idx, got["spec-depth-review"], c.spec)
		}
	}
	out := FormatNeededPaths(map[string][]string{
		"b": {"z.go", "a.go"}, "a": nil})
	if out != "a\t*\nb\ta.go\nb\tz.go\n" {
		t.Errorf("format: %q", out)
	}
	if FormatNeededPaths(nil) != "" {
		t.Error("no reviewer prints nothing")
	}
	if strings.Contains(FormatNeededPaths(NeededPaths(&Index{
		Changed: []string{"docs/a.md"}}, false)), "security-review") {
		t.Error("a docs change must not wake the security reviewer")
	}
}

// TC-268, REQ-00-164: spec-depth-review reads every tracked spec and
// every changed path, in a scoped or full run, and falls back to the
// whole change when the change list is unknown. Other canaries keep
// reading the whole change (nil).
func TestNeededPathsSpecDepth(t *testing.T) {
	t.Parallel()
	idx := &Index{
		Changed: []string{"internal/gate/a.go", "docs/b.md"},
		Paths: map[string]bool{
			"specs/00-gates.md":  true,
			"specs/01-arch.md":   true,
			"docs/b.md":          true,
			"internal/gate/a.go": true,
			"docs/other.md":      true,
			"features/foo.go":    true,
		},
	}
	want := []string{"docs/b.md", "internal/gate/a.go",
		"specs/00-gates.md", "specs/01-arch.md"}
	for _, full := range []bool{false, true} {
		got := NeededPaths(idx, full)
		if !slices.Equal(got["spec-depth-review"], want) {
			t.Errorf("full=%v: spec-depth-review paths %v, want %v",
				full, got["spec-depth-review"], want)
		}
		if full {
			for name, p := range got {
				if name != "spec-depth-review" && p != nil {
					t.Errorf("full=%v: %s must read all: %v", full, name, p)
				}
			}
		}
	}
	if g := NeededPaths(&Index{}, false)["spec-depth-review"]; g != nil {
		t.Errorf("unknown change: spec-depth-review = %v, want nil", g)
	}
	one := NeededPaths(&Index{Changed: []string{"internal/gate/a.go"}}, false)
	if !slices.Equal(one["spec-depth-review"], []string{"internal/gate/a.go"}) {
		t.Errorf("changed path only: %v", one["spec-depth-review"])
	}
	ent := NeededPaths(&Index{
		Changed: []string{"docs/a.md"},
		Entries: []Entry{{Path: "specs/01-new.md"}, {Path: "docs/a.md"}},
	}, false)
	wantEnt := []string{"docs/a.md", "specs/01-new.md"}
	if !slices.Equal(ent["spec-depth-review"], wantEnt) {
		t.Errorf("entries: %v, want %v", ent["spec-depth-review"], wantEnt)
	}
	empty := NeededPaths(&Index{Changed: []string{}}, false)
	if g := empty["spec-depth-review"]; g == nil || len(g) != 0 {
		t.Errorf("empty change: %#v, want non-nil empty", g)
	}
}

// TC-267, REQ-00-164: spec-depth-review is required on every change,
// even a docs-only change that wakes no code reviewer.
func TestSpecDepthAlwaysRequired(t *testing.T) {
	t.Parallel()
	for _, changed := range [][]string{nil, {"docs/a.md"},
		{"modules/mod_x/a.go"}, {"specs/00-gates.md"}} {
		if requiredSkills(changed)["spec-depth-review"] == "" {
			t.Errorf("spec-depth-review must be required for %v", changed)
		}
	}
	if modelTier("spec-depth-review") != "strong" {
		t.Errorf("spec-depth-review tier: %q",
			modelTier("spec-depth-review"))
	}
}

// TC-226: every code path wakes the security or separation reviewer,
// gate tooling wakes no app-only reviewer, and plain text wakes no
// code reviewer.
func TestDomainGuards(t *testing.T) {
	t.Parallel()
	appOnly := []string{"frontend-state-review", "api-contract-review",
		"database-review", "web-app-runtime-review",
		"architecture-review", "qa-review", "observability-review"}
	for _, p := range []string{"internal/gate/objects.go",
		"cmd/lm-gate/main.go", "internal/gate/freeze_test.go"} {
		got := requiredSkills([]string{p})
		for _, s := range appOnly {
			if got[s] != "" {
				t.Errorf("%s woke app-only %s", p, s)
			}
		}
	}
	for _, p := range []string{"modules/mod_corpus/a.go",
		"engine_rust/src/lib.rs", "ui/src/app/a.ts",
		"internal/gate/a.go", "scripts/x.sh", "wp-plugin/a.php"} {
		got := requiredSkills([]string{p})
		if got["security-review"] == "" &&
			got["separation-of-concerns"] == "" {
			t.Errorf("%s woke neither security nor separation", p)
		}
	}
	for _, p := range []string{"docs/a.md", "notes.txt"} {
		got := requiredSkills([]string{p})
		for _, s := range []string{"security-review",
			"separation-of-concerns", "defect-hunting-review",
			"maintainability-review"} {
			if got[s] != "" {
				t.Errorf("%s woke code reviewer %s", p, s)
			}
		}
	}
}

// TC-226: a code file in a testdata folder, at any depth, does not wake
// the separation reviewer; the same file outside testdata, or in a
// folder that only contains the word, does.
func TestSeparationSkipsTestdata(t *testing.T) {
	t.Parallel()
	const soc = "separation-of-concerns"
	for _, c := range []struct {
		path string
		want bool
	}{
		{"internal/gate/testdata/x.go", false},
		{"testdata/x.go", false},
		{"a/testdata/b/x.go", false},
		{"internal/gate/x.go", true},
		{"mytestdata/x.go", true},
		{"a/testdata.go", true},
	} {
		got := slices.Contains(pathDomains(c.path), soc)
		if got != c.want {
			t.Errorf("%s: %s woken = %v, want %v", c.path, soc, got,
				c.want)
		}
	}
	if hasAnyDirSeg("testdata", []string{"testdata"}) {
		t.Error("a file name is not a folder name")
	}
}

// TC-226, E-137: a code or config path outside the security domains
// wakes the security and defect reviewers, even when a catch-all rule
// such as separation-of-concerns also holds it, and NeededPaths lists
// it under both; a docs path wakes neither.
func TestCodeOutsideSecurityDomains(t *testing.T) {
	t.Parallel()
	sec, dh := "security-review", "defect-hunting-review"
	for _, p := range []string{"internal/pins/x.go",
		"internal/vault/key.go", "tools/x.go", "main.go",
		".cargo/config.toml", "mytestdata/x.go"} {
		got := requiredSkills([]string{p})
		if got[sec] == "" || got[dh] == "" {
			t.Errorf("%s: security %q, defect %q", p, got[sec], got[dh])
		}
		paths := NeededPaths(&Index{Changed: []string{p}}, false)
		if !slices.Contains(paths[sec], p) ||
			!slices.Contains(paths[dh], p) {
			t.Errorf("%s: paths %v / %v", p, paths[sec], paths[dh])
		}
	}
	got := requiredSkills([]string{"docs/a.md"})
	if got[sec] != "" || got[dh] != "" {
		t.Errorf("docs/a.md woke %q / %q", got[sec], got[dh])
	}
	paths := NeededPaths(&Index{Changed: []string{"docs/a.md"}}, false)
	if len(paths[sec]) > 0 || len(paths[dh]) > 0 {
		t.Errorf("docs/a.md paths %v / %v", paths[sec], paths[dh])
	}
}

// TC-226, E-137: the fallback is deny-by-default. Every path that is
// not a plain document (Lean proofs, Starlark build files, toolchain
// pins, extensionless install scripts, service units, installer
// sources, images, and data files) wakes the security and defect
// reviewers when no security domain holds it, and NeededPaths lists
// it under both; a plain document outside every security domain
// wakes neither through the fallback.
func TestNonDocCodeWakesSecurity(t *testing.T) {
	t.Parallel()
	sec, dh := "security-review", "defect-hunting-review"
	for _, p := range []string{"proofs/lakefile.lean",
		"proofs/Gate/Score.lean", "BUCK", ".buckconfig",
		"lean-toolchain", "rust-toolchain.toml",
		"installer/linux/postinst", "installer/linux/leviathan.service",
		"installer/windows/setup.wxs", "ui/src/assets/logo.png",
		"modules/mod_x/testdata/case.bin", "tools/x.go"} {
		if isPlainDoc(p) {
			t.Errorf("%s is not a plain document", p)
		}
		got := requiredSkills([]string{p})
		if got[sec] == "" || got[dh] == "" {
			t.Errorf("%s: security %q, defect %q", p, got[sec], got[dh])
		}
		paths := NeededPaths(&Index{Changed: []string{p}}, false)
		if !slices.Contains(paths[sec], p) ||
			!slices.Contains(paths[dh], p) {
			t.Errorf("%s: paths %v / %v", p, paths[sec], paths[dh])
		}
	}
	for _, p := range []string{"docs/a.md", "notes.txt", "a.adoc",
		"docs/guide.md", "docs/notes.txt", "docs/A.MD"} {
		if !isPlainDoc(p) {
			t.Errorf("%s must be a plain document", p)
		}
	}
	for _, p := range []string{"docs/guide.md", "docs/notes.txt"} {
		if outsideSecurity(p, pathDomains(p)) {
			t.Errorf("%s must not trigger the fallback", p)
		}
		got := requiredSkills([]string{p})
		if got[sec] != "" || got[dh] != "" {
			t.Errorf("%s woke %q / %q", p, got[sec], got[dh])
		}
	}
}

// TC-225: NeededPaths and requiredFor agree on every scoped reviewer,
// so the path list and the skill list can never drift.
func TestNeededPathsMatchRequired(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"internal/gate/a.go",
		"cmd/lm-gate/main.go", "modules/mod_corpus/a.go",
		"engine_rust/src/lib.rs", "docs/a.md", "notes.txt",
		"ui/src/app/a.ts", "wp-plugin/a.php", "xenforo-addon/a.php",
		"proofs/Gate/Score.lean", "foo.xyz", "tools/x.go",
		".github/workflows/ci.yml", "CLAUDE.md", "AGENTS.md",
		"scripts/x.sh", "BUCK", "contracts/a.json",
		"installer/linux/postinst", "ui/src/assets/logo.png"} {
		idx := &Index{Changed: []string{p}}
		paths := NeededPaths(idx, false)
		var got, want []string
		for name := range paths {
			if !canaryNames[name] {
				got = append(got, name)
			}
		}
		for name := range requiredFor(idx) {
			if !builderNames[name] && !canaryNames[name] &&
				name != misraReview {
				want = append(want, name)
			}
		}
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: paths %v, required %v", p, got, want)
		}
	}
}

// codeSamples returns one file name per code kind: every key of the
// gate's source lists (sourceExt, sourceBase), so a language added
// later is covered at once, plus the extra kind .js.
func codeSamples() []string {
	var out []string
	for ext := range sourceExt {
		out = append(out, "f."+ext)
	}
	for base := range sourceBase {
		out = append(out, base)
	}
	return append(out, "f.js")
}

// TC-226: "a code file" has one definition (isCodeFile). Every code
// kind wakes separation-of-concerns and security-review; none does so
// for separation-of-concerns under third_party/ or a testdata folder.
// Example: a BUCK file at the root and a Lean proof are code too.
func TestCodeFileWakesReviewers(t *testing.T) {
	t.Parallel()
	const soc = "separation-of-concerns"
	for _, name := range codeSamples() {
		p := "modules/mod_x/" + name
		if !isCodeFile(p) {
			t.Errorf("%s must be a code file", p)
		}
		got := pathDomains(p)
		for _, s := range []string{soc, "security-review"} {
			if !slices.Contains(got, s) {
				t.Errorf("%s must wake %s: %v", p, s, got)
			}
		}
		for _, q := range []string{"third_party/x/" + name,
			"modules/mod_x/testdata/" + name} {
			if slices.Contains(pathDomains(q), soc) {
				t.Errorf("%s must not wake %s", q, soc)
			}
		}
	}
	for _, p := range []string{"BUCK", "proofs/X.lean"} {
		if !slices.Contains(pathDomains(p), soc) {
			t.Errorf("%s must wake %s", p, soc)
		}
	}
	if isCodeFile("docs/a.md") {
		t.Error("docs/a.md is not a code file")
	}
}
