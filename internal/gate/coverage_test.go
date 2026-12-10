// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsPinnedUses(t *testing.T) {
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
	yes := []string{".github/workflows/ci.yml", "scripts/ci-check.sh",
		"scripts/notes.txt", ".githooks/pre-commit", "a/b/x.sh",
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
	if isHexSHA("") || isHexSHA(strings.Repeat("a", 39)) ||
		isHexSHA(strings.Repeat("g", 40)) ||
		!isHexSHA(strings.Repeat("a", 40)) {
		t.Fatal("hex detection is wrong")
	}
}

func TestLineAtEdges(t *testing.T) {
	b := []byte("a\nb\n")
	if lineAt(b, 0) != 1 || lineAt(b, len(b)) != 3 ||
		lineAt(b, -5) != 1 {
		t.Fatal("line numbers are wrong")
	}
}

func TestSensitivePathBranches(t *testing.T) {
	if !sensitivePath("/"+"home/bob") ||
		!sensitivePath("gh"+"p_"+strings.Repeat("a", 36)) ||
		sensitivePath("docs/clean.md") {
		t.Fatal("sensitive path detection is wrong")
	}
}

func TestCheckWorkflowBranches(t *testing.T) {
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
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	pins := filepath.Join(vaultOverride, "policy", "gate-pins.txt")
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
	dir := t.TempDir()
	writeAt(t, dir, ".cache", "file")
	r := &Report{}
	CheckCache(dir, r)
	if r.OK() {
		t.Fatal("a file at .cache must fail")
	}
}

func TestSignErrors(t *testing.T) {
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

func TestValidateReviewsErrors(t *testing.T) {
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	base := skillRecords(t, dir, idx)
	cases := []Reviews{
		{Author: "", Waves: []string{"w"}, Skills: base},
		{Author: "author", Waves: []string{"w"},
			Skills: append(base[:16], SkillRecord{Name: "nope"})},
		{Author: "author", Waves: []string{"w"},
			Skills: append(base, base[0])},
		{Author: "author", Waves: []string{"w"},
			Skills: base[:17]},
	}
	badFile := append([]SkillRecord(nil), base...)
	badFile[0].File = "x"
	cases = append(cases, Reviews{Author: "author",
		Waves: []string{"w"}, Skills: badFile})
	badVerdict := append([]SkillRecord(nil), base...)
	badVerdict[0].Verdict = "FAIL"
	cases = append(cases, Reviews{Author: "author",
		Waves: []string{"w"}, Skills: badVerdict})
	noSession := append([]SkillRecord(nil), base...)
	noSession[0].Session = ""
	cases = append(cases, Reviews{Author: "author",
		Waves: []string{"w"}, Skills: noSession})
	adv := append([]SkillRecord(nil), base...)
	for i := range adv {
		if adv[i].Name == "adversarial-review" {
			adv[i].Session = "author"
		}
	}
	cases = append(cases, Reviews{Author: "author",
		Waves: []string{"w"}, Skills: adv})
	for i := range cases {
		if err := validateReviews(dir, idx, &cases[i]); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
}
