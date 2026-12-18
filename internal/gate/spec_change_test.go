// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"encoding/json"
	"strings"
	"testing"
)

// TC-266, REQ-00-164: a staged spec change that adds or changes a REQ
// row, or a design line that cites a REQ ID, must be matched in the same
// change by code, a test, or a contract that names the REQ, or by a
// build-plan step that names it.
func specChangeBase(t *testing.T) string {
	t.Helper()
	dir := buildFixture(t)
	// The shared fixture carries a build-plan step for REQ-00-001 so
	// CheckAllFixture and Sign pass without staged code. Remove it here
	// so the base commit has no plan and a changed REQ really lacks
	// evidence until a test stages code or a plan.
	runGit(t, dir, "rm", "-q", "-f", "docs/build-plan.md")
	commitAll(t, dir, "base")
	return dir
}

// stageFile writes rel and stages it, so the worktree equals the index.
func stageFile(t *testing.T, dir, rel, body string) {
	t.Helper()
	writeAt(t, dir, rel, body)
	runGit(t, dir, "add", rel)
}

// changedReqSpec changes the rule text of REQ-00-001, so its trace row
// is a changed REQ row.
func changedReqSpec() string {
	const old = "The gate accepts a spec with all nine sections and " +
		"full design depth"
	const new = "The gate accepts a spec with all nine sections and " +
		"live code"
	row := strings.Replace(goodReq, old, new, 1)
	return strings.Replace(goodSpec, goodReq, row, 1)
}

// specWithExtraReq adds a second REQ row to the trace table.
func specWithExtraReq() string {
	const row = "| REQ-00-002 | The gate records a second requirement " +
		"with a full rule | TC-01 | E-01 |\n"
	return strings.Replace(goodSpec, "## 9. Open questions",
		row+"\n## 9. Open questions", 1)
}

// specWithDesignCite adds a section 3 line that cites REQ-00-001.
func specWithDesignCite() string {
	const line = "The design rule REQ-00-001 is implemented by the gate.\n"
	return strings.Replace(goodSpec, "## 4. Test cases",
		line+"\n## 4. Test cases", 1)
}

// specProseEdit changes only section 2 and names no REQ ID.
func specProseEdit() string {
	return strings.Replace(goodSpec, "reject holes.",
		"reject holes. A prose note is added.", 1)
}

// specWithDesignExtra adds design lines at the end of section 3.
func specWithDesignExtra(extra string) string {
	return strings.Replace(goodSpec, "## 4. Test cases",
		extra+"\n\n## 4. Test cases", 1)
}

// code returns a small Go file; mention, when set, sits in a comment.
func code(mention string) string {
	body := "// SPDX-License-Identifier: Apache-2.0\npackage x\n"
	if mention != "" {
		body += "\n// " + mention + "\n"
	}
	return body
}

// runSpecChange commits the fixture, stages the given spec body on
// specs/00-gates.md (when set) and extras, and runs CheckSpecChanges.
func runSpecChange(t *testing.T, specBody string,
	extras map[string]string) *Report {
	t.Helper()
	dir := specChangeBase(t)
	if specBody != "" {
		stageFile(t, dir, "specs/00-gates.md", fixtureSpec(specBody))
	}
	for rel, body := range extras {
		stageFile(t, dir, rel, body)
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckSpecChanges(dir, idx, r)
	return r
}

// specChangeFrom commits oldSpec as specs/00-gates.md with no plan,
// stages newSpec on top, and returns the tree and its index.
func specChangeFrom(t *testing.T, oldSpec,
	newSpec string) (string, *Index) {
	t.Helper()
	dir := buildFixture(t)
	runGit(t, dir, "rm", "-q", "-f", "docs/build-plan.md")
	stageFile(t, dir, "specs/00-gates.md", fixtureSpec(oldSpec))
	commitAll(t, dir, "base")
	stageFile(t, dir, "specs/00-gates.md", fixtureSpec(newSpec))
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, idx
}

// hasReqFinding reports whether r fails on req with the code-or-plan
// message and fix.
func hasReqFinding(r *Report, req string) bool {
	for _, f := range r.Findings {
		text := f.Rule + " " + f.Fix
		if strings.Contains(text, req) &&
			strings.Contains(text, "without matching code") &&
			strings.Contains(text, "docs/build-plan.md") {
			return true
		}
	}
	return false
}

// TestSpecChangeNeedsCodeOrBuildPlan: a changed REQ fails without live
// matching evidence; longer tokens and deleted/type-changed files fail.
func TestSpecChangeNeedsCodeOrBuildPlan(t *testing.T) {
	t.Parallel()
	near := "REQ-00-001" + "1"
	for name, extra := range map[string]map[string]string{
		"no code":      nil,
		"unrelated":    {"modules/mod_x/a.go": code("")},
		"longer token": {"modules/mod_x/a.go": code(near)},
	} {
		r := runSpecChange(t, changedReqSpec(), extra)
		if !hasReqFinding(r, "REQ-00-001") {
			t.Fatalf("%s must fail REQ-00-001: %+v", name, r.Findings)
		}
	}
	reqCode := []byte(code("REQ-00-001"))
	r := &Report{}
	CheckSpecChanges("", &Index{Entries: []Entry{
		{Path: "specs/01-new.md", Status: "A", Content: []byte(goodSpec)},
		{Path: "modules/mod_x/a.go", Deleted: true, Content: reqCode},
		{Path: "tests/spec_test.go", TypeChanged: true, Content: reqCode},
	}}, r)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("deleted/type-changed evidence must fail: %+v", r.Findings)
	}
}

// TestSpecChangeAcceptsMatchingCodeOrPlan: changed code, contract,
// test, or a build-plan step that names the REQ satisfies the rule.
func TestSpecChangeAcceptsMatchingCodeOrPlan(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		extra map[string]string
	}{
		{"build plan", map[string]string{
			"docs/build-plan.md": "REQ-00-001 is built by step 1.\n"}},
		{"code", map[string]string{
			"modules/mod_x/a.go": code("REQ-00-001")}},
		{"contract", map[string]string{
			"contracts/x.json": "{\"req\": \"REQ-00-001\"}\n"}},
		{"test", map[string]string{
			"tests/spec_test.go": code("REQ-00-001")}},
	}
	for _, c := range cases {
		r := runSpecChange(t, changedReqSpec(), c.extra)
		if !r.OK() {
			t.Errorf("%s must satisfy the REQ: %+v", c.name,
				r.Findings)
		}
	}
}

// TestSpecChangeAddedReqBlocks: an added REQ row, a new spec, and a
// design line citing a REQ all need a matching change.
func TestSpecChangeAddedReqBlocks(t *testing.T) {
	t.Parallel()
	r := runSpecChange(t, specWithExtraReq(), nil)
	if !hasReqFinding(r, "REQ-00-002") {
		t.Fatalf("an added REQ row must fail naming REQ-00-002: %+v",
			r.Findings)
	}
	r = runSpecChange(t, "", map[string]string{
		"specs/01-new.md": goodSpec,
	})
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("a new spec must fail naming REQ-00-001: %+v",
			r.Findings)
	}
	r = runSpecChange(t, specWithDesignCite(), nil)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("a design line citing a REQ must fail: %+v",
			r.Findings)
	}
}

// TestSpecChangeDesignCiteMatchedByCode: a design line that cites a
// REQ passes when the same change names the REQ in code.
func TestSpecChangeDesignCiteMatchedByCode(t *testing.T) {
	t.Parallel()
	r := runSpecChange(t, specWithDesignCite(), map[string]string{
		"modules/mod_x/a.go": code("REQ-00-001"),
	})
	if !r.OK() {
		t.Fatalf("a design line matched by code must pass: %+v",
			r.Findings)
	}
}

// TC-266, REQ-00-164, E-176: a second section 3 line citing a REQ
// deepens it even when the per-ID design word total stays level.
func TestSpecChangeSecondCitationBlocks(t *testing.T) {
	t.Parallel()
	oldSpec := specWithDesignExtra(
		"The gate builds REQ-00-001 from one very simple design step.")
	newSpec := specWithDesignExtra("The gate builds REQ-00-001.\n" +
		"A second short note cites REQ-00-001.")
	dir, idx := specChangeFrom(t, oldSpec, newSpec)
	r := &Report{}
	CheckSpecChanges(dir, idx, r)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("a second REQ citation must fail naming "+
			"REQ-00-001: %+v", r.Findings)
	}
	r = &Report{}
	CheckFull(dir, idx, r)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("CheckFull must fail naming REQ-00-001: %+v",
			r.Findings)
	}
}

// TC-266, REQ-00-164: a shortened or reworded section 3 line that keeps
// a single citation is not a deepening and passes.
func TestSpecChangeSingleCitationRewritePasses(t *testing.T) {
	t.Parallel()
	oldSpec := specWithDesignExtra(
		"The gate builds REQ-00-001 from one very simple design step.")
	for _, c := range []struct {
		name string
		line string
	}{
		{"shortened", "The gate builds REQ-00-001."},
		{"reworded", "The spec maps REQ-00-001 to one fully written " +
			"design block."},
	} {
		dir, idx := specChangeFrom(t, oldSpec,
			specWithDesignExtra(c.line))
		r := &Report{}
		CheckSpecChanges(dir, idx, r)
		if !r.OK() {
			t.Errorf("%s: a single citation rewrite must pass: %+v",
				c.name, r.Findings)
		}
	}
}

// TestSpecChangeProseDeletionAndUnrelatedPass: a prose edit, a
// deletion-only edit, and an unrelated code change trigger nothing.
func TestSpecChangeProseDeletionAndUnrelatedPass(t *testing.T) {
	t.Parallel()
	if r := runSpecChange(t, specProseEdit(), nil); !r.OK() {
		t.Fatalf("a prose edit must not trigger: %+v", r.Findings)
	}
	deleted := removeLine(goodSpec, goodReq)
	if r := runSpecChange(t, deleted, nil); !r.OK() {
		t.Fatalf("a deletion-only edit must not trigger: %+v",
			r.Findings)
	}
	r := runSpecChange(t, "", map[string]string{
		"modules/mod_x/a.go": code(""),
	})
	if !r.OK() {
		t.Fatalf("an unrelated code change must pass: %+v",
			r.Findings)
	}
}

// TC-266, REQ-00-164: CheckSpecChanges runs at commit, full check (CheckFull),
// and sign, and is skipped in CI (CheckCI) and --no-compile (CheckNoCompile).
func TestSpecChangeSkippedInCI(t *testing.T) {
	t.Parallel()
	dir := specChangeBase(t)
	stageFile(t, dir, "specs/00-gates.md",
		fixtureSpec(changedReqSpec()))
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckCI(dir, idx, r)
	if !r.OK() {
		t.Fatalf("CI must skip CheckSpecChanges: %+v", r.Findings)
	}
}

// TC-266, REQ-00-164, E-176: a full check and sign also refuse a
// changed REQ row with no matching evidence, not only the commit path.
func TestSpecChangeSignRefusesMissingEvidence(t *testing.T) {
	t.Parallel()
	dir := specChangeBase(t)
	// Use a new spec: specs/00-gates.md is pinned in gate-pins, so
	// changing it would add a pin finding; Sign names every finding.
	stageFile(t, dir, "specs/01-new.md", goodSpec)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckFull(dir, idx, r)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("CheckFull must refuse missing evidence: %+v",
			r.Findings)
	}
	writeSkillPins(t, vaultPath(dir), dir)
	rev := Reviews{Author: "author", Waves: []string{"r"},
		Skills: skillRecords(t, dir, idx)}
	data, err := json.Marshal(rev)
	if err != nil {
		t.Fatal(err)
	}
	path := writeAt(t, dir, "reviews.json", string(data))
	err = Sign(dir, idx, path)
	if err == nil {
		t.Fatal("Sign must refuse a REQ change with no evidence")
	}
	for _, want := range []string{"mechanical checks failed",
		"REQ-00-001", "build-plan", "fix:"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Sign error lacks %q: %v", want, err)
		}
	}
}

// TC-266, REQ-00-164: an unchanged committed build plan backs a spec
// edit, deleting it fails the edit, and unreadable blobs fail closed.
func TestSpecChangeBuildPlanAndBadBlobs(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	commitAll(t, dir, "base")
	stageFile(t, dir, "specs/00-gates.md", fixtureSpec(changedReqSpec()))
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckSpecChanges(dir, idx, r)
	if !r.OK() {
		t.Fatalf("committed build plan must back spec: %+v", r.Findings)
	}
	runGit(t, dir, "rm", "-q", "docs/build-plan.md")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckSpecChanges(dir, idx, r)
	if !hasReqFinding(r, "REQ-00-001") {
		t.Fatalf("deleted build plan must fail spec: %+v", r.Findings)
	}
	spec := Entry{Path: "specs/01-new.md", Status: "A",
		Content: []byte(goodSpec)}
	bad := strings.Repeat("f", 40)
	for _, c := range []struct {
		want string
		idx  *Index
	}{
		{"cannot read the staged spec", &Index{Entries: []Entry{
			{Path: "specs/01-new.md", Status: "A", NewSHA: bad}}}},
		{"cannot read the old spec", &Index{Entries: []Entry{
			{Path: "specs/00-gates.md", Status: "M", OldSHA: bad,
				Content: []byte(goodSpec)}}}},
		{"cannot read build evidence", &Index{Entries: []Entry{
			spec, {Path: "modules/mod_x/a.go", Status: "A",
				NewSHA: bad}}}},
		{"cannot read docs/build-plan.md", &Index{Entries: []Entry{
			spec, {Path: "docs/build-plan.md", Status: "A",
				NewSHA: bad}}}},
		{"cannot read docs/build-plan.md", &Index{
			Entries: []Entry{spec},
			SHAs:    map[string]string{"docs/build-plan.md": bad}}},
	} {
		r = &Report{}
		CheckSpecChanges(dir, c.idx, r)
		if r.OK() || !strings.Contains(r.Findings[0].Rule, c.want) {
			t.Errorf("want %q, got %+v", c.want, r.Findings)
		}
	}
}
