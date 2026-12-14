// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestIsPinnedUses(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	cases := []struct {
		path string
		line string
		want bool
	}{
		{".github/workflows/ci.yml", "- uses: x@" + sha, true},
		{"docs/x.yml", "- uses: x@" + sha, false},
		{".github/workflows/ci.yml", "- uses: x@v1", false},
		{".github/workflows/ci.yml", "run: x", false},
	}
	for _, c := range cases {
		if got := isPinnedUses(c.path, c.line); got != c.want {
			t.Errorf("%s %q: got %v", c.path, c.line, got)
		}
	}
}

func TestIsOwnerPinned(t *testing.T) {
	t.Parallel()
	yes := []string{".github/workflows/ci.yml", "scripts/ci-check.sh",
		"scripts/notes.txt", "scripts/hooks/pre-commit.sh", "a/b/x.sh",
		"tools/run.BASH", ".github/actions/a/action.yml",
		"Scripts/x.txt"}
	no := []string{"README.md", ".github/dependabot.yml", "x.shx",
		"internal/gate/checks.go"}
	for _, p := range yes {
		if !isOwnerPinned(p) {
			t.Errorf("%s must be owner-pinned", p)
		}
	}
	for _, p := range no {
		if isOwnerPinned(p) {
			t.Errorf("%s must not be owner-pinned", p)
		}
	}
}

func TestIsHexSHA(t *testing.T) {
	t.Parallel()
	if isHexSHA("") || isHexSHA(strings.Repeat("a", 39)) ||
		isHexSHA(strings.Repeat("g", 40)) ||
		!isHexSHA(strings.Repeat("a", 40)) {
		t.Fatal("hex detection is wrong")
	}
}

func TestLineAtEdges(t *testing.T) {
	t.Parallel()
	b := []byte("a\nb\n")
	if lineAt(b, 0) != 1 || lineAt(b, len(b)) != 3 ||
		lineAt(b, -5) != 1 {
		t.Fatal("line numbers are wrong")
	}
}

func TestSensitivePathBranches(t *testing.T) {
	t.Parallel()
	if !sensitivePath("/"+"home/bob") ||
		!sensitivePath("gh"+"p_"+strings.Repeat("a", 36)) ||
		sensitivePath("docs/clean.md") {
		t.Fatal("sensitive path detection is wrong")
	}
}

func TestCheckWorkflowBranches(t *testing.T) {
	t.Parallel()
	good := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + strings.Repeat("a", 40) + "\n"
	if !workflowOK(good) {
		t.Fatal("good workflow failed")
	}
	bad := []string{
		strings.Replace(good, "on: push", "on: pull_request_target", 1),
		strings.Replace(good, "contents: read", "contents: write-all", 1),
		strings.Replace(good, "a@", "a@v1 # secrets.", 1),
		strings.Replace(good, "@"+strings.Repeat("a", 40), "@v1", 1),
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Fatalf("bad workflow passed: %q", body)
		}
	}
}

func TestCheckGatePinsBranches(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	pins := filepath.Join(vaultPath(dir), "policy", "gate-pins.txt")
	data, err := os.ReadFile(pins)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"),
		"\n")
	if err := os.WriteFile(pins, []byte(strings.Join(lines[1:], "\n")+"\n"),
		0o600); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("a missing pin must fail")
	}
	writeAt(t, dir, ".github/workflows/x.yml", "name: x\n")
	runGit(t, dir, "add", "-A")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("an unpinned workflow must fail")
	}
}

func TestCheckAttributesBranches(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".gitattributes", "* text=auto eol=lf\n")
	r := &Report{}
	CheckAttributes(dir, &Index{}, r)
	if !r.OK() {
		t.Fatalf("disk fallback failed: %v", r.Findings)
	}
	bad := &Index{Entries: []Entry{{
		Path:    ".gitattributes",
		Content: []byte("# text=auto eol=lf\n* -text\n"),
	}}}
	r = &Report{}
	CheckAttributes(dir, bad, r)
	if r.OK() {
		t.Fatal("a later -text must fail")
	}
	empty := t.TempDir()
	r = &Report{}
	CheckAttributes(empty, &Index{}, r)
	if r.OK() {
		t.Fatal("missing attributes must fail")
	}
}

func TestCheckCacheNotDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".cache", "file")
	r := &Report{}
	CheckCache(dir, r)
	if r.OK() {
		t.Fatal("a file at .cache must fail")
	}
}

func TestSignErrors(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	good := Reviews{
		Author: "author",
		Waves:  []string{"w"},
		Skills: skillRecords(t, dir, idx),
	}
	data, err := json.Marshal(good)
	if err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "reviews.json", string(data))
	if err := Sign(dir, idx, filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("missing reviews must fail")
	}
	bad := writeAt(t, dir, "bad.json", "{")
	if err := Sign(dir, idx, bad); err == nil {
		t.Fatal("bad JSON must fail")
	}
	noWaves := good
	noWaves.Waves = nil
	data, _ = json.Marshal(noWaves)
	p := writeAt(t, dir, "nowaves.json", string(data))
	if err := Sign(dir, idx, p); err == nil {
		t.Fatal("missing waves must fail")
	}
	short := good
	short.Skills = short.Skills[:17]
	data, _ = json.Marshal(short)
	p = writeAt(t, dir, "short.json", string(data))
	if err := Sign(dir, idx, p); err == nil {
		t.Fatal("missing skills must fail")
	}
}

// Each bad review file fails for its own reason, and the test checks
// that reason, so deleting one check makes the test fail.
func TestValidateReviewsErrors(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	base := skillRecords(t, dir, idx)
	edit := func(f func(r []SkillRecord) []SkillRecord) []SkillRecord {
		return f(slices.Clone(base))
	}
	set := func(name string, f func(*SkillRecord)) []SkillRecord {
		return edit(func(r []SkillRecord) []SkillRecord {
			for i := range r {
				if r[i].Name == name {
					f(&r[i])
				}
			}
			return r
		})
	}
	cases := []struct {
		author, want string
		skills       []SkillRecord
	}{
		{"", "author session is required", base},
		{"author", "unknown skill", edit(func(r []SkillRecord) []SkillRecord {
			return append(r, SkillRecord{Name: "nope"})
		})},
		{"author", "duplicate skill", append(slices.Clone(base), base[0])},
		{"author", "has no PASS record", base[:len(base)-1]},
		{"author", "wrong file", set("code-review",
			func(s *SkillRecord) { s.File = "x" })},
		{"author", "did not pass", set("code-review",
			func(s *SkillRecord) { s.Verdict = "FAIL" })},
		{"author", "has no session", set("code-review",
			func(s *SkillRecord) { s.Session = "" })},
		{"author", "not owner-approved", set("code-review",
			func(s *SkillRecord) { s.Hash = "x" })},
		{"author", "adversarial session must differ", set(
			"adversarial-review",
			func(s *SkillRecord) { s.Session = "author" })},
		{"author", "reviewer sessions must be distinct", set(
			"spec-compliance-review",
			func(s *SkillRecord) { s.Session = "s-code-review" })},
	}
	for i, c := range cases {
		rev := Reviews{Author: c.author, Waves: []string{"w"},
			Skills: c.skills}
		err := validateReviews(dir, idx, &rev)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("case %d: got %v, want %q", i, err, c.want)
		}
	}
}
