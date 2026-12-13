// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParseSlugTraversalAndCap(t *testing.T) {
	t.Parallel()
	atCap := "https://github.com/o/" +
		strings.Repeat("r", maxURLBytes-len("https://github.com/o/"))
	if len(atCap) != maxURLBytes {
		t.Fatalf("bad test len %d", len(atCap))
	}
	cases := []struct {
		url string
		ok  bool
	}{
		{"https://github.com/owner/my-repo.v1.git", true},
		{atCap, true},
		{atCap + "r", false},
		{"https://github.com/owner/..", false},
		{"https://github.com/../repo", false},
		{"https://github.com/owner/.", false},
		{"https://github.com/./repo", false},
		{"https://github.com/owner/...git", false},
		{"https://github.com/-owner/repo", false},
		{"https://github.com/owner/-repo", false},
	}
	for _, c := range cases {
		_, err := parseSlug(c.url)
		if (err == nil) != c.ok {
			t.Errorf("len=%d %q: err=%v want ok=%v",
				len(c.url), firstLine(c.url), err, c.ok)
		}
	}
}

func TestParseFreezeJSONNullAndEmpty(t *testing.T) {
	if _, err := parseFreezeRuns([]byte("null")); err == nil {
		t.Fatal("null runs JSON must fail closed")
	}
	if _, err := parseFreezeIssues([]byte("null")); err == nil {
		t.Fatal("null issues JSON must fail closed")
	}
	if runs, err := parseFreezeRuns([]byte("[]")); err != nil ||
		len(runs) != 0 {
		t.Fatalf("empty runs array: %v %v", runs, err)
	}
	if issues, err := parseFreezeIssues([]byte("[]")); err != nil ||
		len(issues) != 0 {
		t.Fatalf("empty issues array: %v %v", issues, err)
	}
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	stage(t, dir, "internal/gate/a.go", "package gate\n")
	fakeGHState(t, runJSON(sha, "completed", "success"), "null")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err == nil ||
		!strings.Contains(err.Error(), "bad JSON") {
		t.Fatalf("null issues must refuse commit, got %v", err)
	}
	fakeGHState(t, "null", "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err == nil ||
		!strings.Contains(err.Error(), "bad JSON") {
		t.Fatalf("null runs must refuse commit, got %v", err)
	}
}

func TestFirstLineUTF8AndCap(t *testing.T) {
	t.Parallel()
	exact := strings.Repeat("a", 240)
	if got := firstLine(exact); got != exact {
		t.Fatalf("240-byte line changed: len=%d", len(got))
	}
	if got := firstLine(exact + "b"); len(got) != 240 {
		t.Fatalf("241-byte ASCII line: got len=%d want 240", len(got))
	}
	utf8Edge := strings.Repeat("a", 239) + "é"
	got := firstLine(utf8Edge)
	if len(got) != 239 || !utf8.ValidString(got) {
		t.Fatalf("UTF-8 boundary split: len=%d valid=%v",
			len(got), utf8.ValidString(got))
	}
	if got := firstLine(strings.Repeat("\x80", 241)); got != "" {
		t.Fatalf("all-continuation bytes: got %q want empty", got)
	}
}

func TestParseNulPathsCap(t *testing.T) {
	t.Parallel()
	got, err := parseNulPaths("a\x00\x00b\x00c\x00", 3)
	if err != nil || len(got) != 3 {
		t.Fatalf("at limit: %v %v", got, err)
	}
	if _, err := parseNulPaths("a\x00b\x00c\x00d\x00", 3); err == nil ||
		!strings.Contains(err.Error(), "too many paths") {
		t.Fatalf("past limit: got %v", err)
	}
}

func TestReadCommentConfigAndStripspaceErrors(t *testing.T) {
	dir := freezeRepo(t)
	atCap := strings.Repeat("x", 1023)
	runGit(t, dir, "config", "core.commentString", atCap)
	got, err := readCommentConfig(dir, "core.commentString")
	if err != nil || got != atCap {
		t.Fatalf("at 1024-byte cap: len=%d err=%v", len(got), err)
	}
	runGit(t, dir, "config", "core.commentString", atCap+"x")
	if _, err := readCommentConfig(dir, "core.commentString"); err == nil ||
		!strings.Contains(err.Error(), "over the size cap") {
		t.Fatalf("past 1024-byte cap: want cap error, got %v", err)
	}
	missing := filepath.Join(t.TempDir(), "missing")
	if _, err := gitStripspace(missing, "fix: x\n", false); err == nil ||
		!strings.Contains(err.Error(), "git stripspace:") {
		t.Fatalf("missing root: want stripspace error, got %v", err)
	}
	dir3 := freezeRepo(t)
	stage(t, dir3, "internal/gate/a_test.go", "package gate\n")
	fakeGHState(t, runJSON(originSHA(t, dir3), "completed", "failure"),
		issueJSON(7, "OPEN"))
	msgPath := filepath.Join(t.TempDir(), "msg")
	if err := os.WriteFile(msgPath, bytes.Repeat([]byte{'a'}, MaxScanBytes),
		0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckFreeze(dir3, msgPath, false); err == nil ||
		!strings.Contains(err.Error(), "over the size cap") {
		t.Fatalf("stripspace overflow: want cap error, got %v", err)
	}
}

func TestFreezeCommentStringSpaceScissors(t *testing.T) {
	dir := freezeRepo(t)
	runGit(t, dir, "config", "core.commentString", "# ")
	fakeGHState(t, runJSON(originSHA(t, dir), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir, "internal/gate/a_test.go", "package gate\n")
	tailCut := "fix: x\n#  ------------------------ >8 " +
		"------------------------\nFixes #7\n"
	if err := CheckFreeze(dir, messageFile(t, tailCut), false); err == nil ||
		!strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("trailing-space commentString scissors: %v", err)
	}
	dir2 := freezeRepo(t)
	runGit(t, dir2, "config", "core.commentString", " #")
	fakeGHState(t, runJSON(originSHA(t, dir2), "completed", "failure"),
		issueJSON(7, "OPEN"))
	stage(t, dir2, "internal/gate/a_test.go", "package gate\n")
	leadCut := "fix: x\n # ------------------------ >8 " +
		"------------------------\nFixes #7\n"
	if err := CheckFreeze(dir2, messageFile(t, leadCut), false); err == nil ||
		!strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("leading-space commentString scissors: %v", err)
	}
	noLead := "fix: x\n# ------------------------ >8 " +
		"------------------------\nFixes #7\n"
	if err := CheckFreeze(dir2, messageFile(t, noLead), false); err != nil {
		t.Fatalf("line without leading space must not cut: %v", err)
	}
	dir3 := freezeRepo(t)
	runGit(t, dir3, "config", "core.commentString", " ")
	if _, err := gitStripspace(dir3, "fix: x\n", true); err == nil ||
		!strings.Contains(err.Error(), "unexpected git comment prefix") {
		t.Fatalf("blank commentString must fail closed: %v", err)
	}
}

func TestFreezeRulesPureBoundary(t *testing.T) {
	t.Parallel()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "freeze_rules.go", nil,
		parser.ImportsOnly)
	if err != nil {
		t.Fatalf("parse freeze_rules.go: %v", err)
	}
	for _, imp := range f.Imports {
		p := strings.Trim(imp.Path.Value, `"`)
		switch p {
		case "os", "io", "os/exec", "net", "net/http":
			t.Fatalf("freeze_rules.go must stay pure; imports %q", p)
		}
	}
	raw, err := os.ReadFile("freeze_rules.go")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Count(string(raw), "\n") + 1
	if lines > 300 {
		t.Fatalf("freeze_rules.go has %d lines, want <= 300", lines)
	}
}

func TestFreezePolicyPure(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	green := freezeState{
		Remote: sha, Repo: "o/r", Branch: "main",
		Runs: []ghRun{{HeadSHA: sha, Status: "completed",
			Conclusion: "success"}},
	}
	if v, err := freezeStatus(green, "feat: x\n", false); err != nil ||
		v.why != "" {
		t.Fatalf("green status: v=%+v err=%v", v, err)
	}
	unpushed := green
	unpushed.Unpushed = 1
	if _, err := freezeStatus(unpushed, "feat: x\n", false); err == nil {
		t.Fatal("unpushed commit must fail closed")
	}
	held := green
	held.Issues = []ghIssue{{
		Number: 7, State: "OPEN",
		Labels: []ghLabel{{Name: heldLabel}},
	}}
	if _, err := freezeStatus(held, "Fixes #7\n", false); err == nil {
		t.Fatal("closing a held issue must be refused")
	}
	red := green
	red.Runs[0].Conclusion = "failure"
	red.Issues = []ghIssue{{Number: 7, State: "OPEN"}}
	v, err := freezeStatus(red, "fix: a\nFixes #7\n", false)
	if err != nil || v.why == "" || len(v.blocking) != 1 {
		t.Fatalf("red status: v=%+v err=%v", v, err)
	}
	if err := fixDecision(v.blocking, "o/r", "fix: a\nFixes #7\n",
		"fix: a\n", []string{"internal/gate/a_test.go"},
		nil, false, v.why); err == nil ||
		!strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("comment closing keyword: %v", err)
	}
	if err := fixDecision(v.blocking, "o/r", "fix: a\nFixes #7\n",
		"fix: a\nFixes #7\n", []string{"internal/gate/a_test.go"},
		nil, false, v.why); err != nil {
		t.Fatalf("valid pure fix rejected: %v", err)
	}
}

func TestFreezeEarlierCommitPure(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	other := strings.Repeat("b", 40)
	earlierGreen := freezeState{
		Remote: sha, Repo: "o/r", Branch: "main",
		Runs: []ghRun{{DatabaseID: 5, HeadSHA: other,
			Status: "completed", Conclusion: "success"}},
	}
	if gv, gerr := freezeStatus(earlierGreen, "feat: x\n",
		false); gerr != nil || gv.why != "" {
		t.Fatalf("earlier passed run must allow: v=%+v err=%v", gv, gerr)
	}
	earlierFail := freezeState{
		Remote: sha, Repo: "o/r", Branch: "main",
		Runs: []ghRun{{DatabaseID: 6, HeadSHA: other,
			Status: "completed", Conclusion: "failure"}},
	}
	fv, ferr := freezeStatus(earlierFail, "feat: x\n", false)
	if ferr != nil || !strings.Contains(fv.why, other[:12]) {
		t.Fatalf("earlier failed run must freeze naming SHA: v=%+v err=%v",
			fv, ferr)
	}
	noSHA := freezeState{
		Remote: sha, Repo: "o/r", Branch: "main",
		Runs: []ghRun{{DatabaseID: 7, HeadSHA: "",
			Status: "completed", Conclusion: "failure"}},
	}
	nv, nerr := freezeStatus(noSHA, "feat: x\n", false)
	if nerr != nil || !strings.Contains(nv.why, sha[:12]) {
		t.Fatalf("empty HeadSHA fallback must use remote SHA: %+v %v",
			nv, nerr)
	}
	active := freezeState{
		Remote: sha, Repo: "o/r", Branch: "main",
		Runs: []ghRun{
			{DatabaseID: 5, HeadSHA: sha, Status: "completed",
				Conclusion: "success"},
			{DatabaseID: 6, HeadSHA: other, Status: "in_progress"},
		},
	}
	_, aerr := freezeStatus(active, "feat: x\n", false)
	if aerr == nil || !strings.Contains(aerr.Error(), "in_progress") {
		t.Fatalf("newer in_progress run must freeze: err=%v", aerr)
	}
}

func TestFreezePassedEarlierCommitAllowsCommit(t *testing.T) {
	dir := freezeRepo(t)
	sha := originSHA(t, dir)
	other := strings.Repeat("b", 64)
	olderPass := fmt.Sprintf(`[{"databaseId":1,"headSha":%q,`+
		`"status":"completed","conclusion":"failure"},`+
		`{"databaseId":2,"headSha":%q,"status":"completed",`+
		`"conclusion":"success"}]`, sha, other)
	fakeGHState(t, olderPass, "[]")
	if err := CheckFreeze(dir, messageFile(t, "feat: x\n"), false); err != nil {
		t.Fatalf("newer passed run must allow commit: %v", err)
	}
	if err := CheckFreeze(dir, "", true); err != nil {
		t.Fatalf("newer passed run must allow push: %v", err)
	}
	olderFail := fmt.Sprintf(`[{"databaseId":1,"headSha":%q,`+
		`"status":"completed","conclusion":"success"},`+
		`{"databaseId":2,"headSha":%q,"status":"completed",`+
		`"conclusion":"failure"}]`, sha, other)
	fakeGHState(t, olderFail, "[]")
	wantFreezeFail(t, dir, "feat: x\n", other[:12])
}

func TestCappedWriterSnapshot(t *testing.T) {
	t.Parallel()
	w := &cappedWriter{max: 4}
	if _, err := w.Write([]byte("abc")); err != nil {
		t.Fatalf("Write under cap: %v", err)
	}
	if w.isOver() || w.len() != 3 || w.text() != "abc" {
		t.Fatalf("snapshot state: over=%v len=%d text=%q",
			w.isOver(), w.len(), w.text())
	}
	b := w.bytes()
	b[0] = 'z'
	if w.text() != "abc" {
		t.Fatalf("mutated snapshot leaked into buffer: %q", w.text())
	}
	if _, err := w.Write([]byte("xy")); err == nil || !w.isOver() {
		t.Fatalf("overflow state: err=%v over=%v", err, w.isOver())
	}
}

func TestParseNulPaths(t *testing.T) {
	t.Parallel()
	empty, err := parseNulPaths("", 2)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty NUL paths: got=%v err=%v", empty, err)
	}
	atCap, err := parseNulPaths("a\x00\x00b\x00", 2)
	if err != nil || len(atCap) != 2 || atCap[0] != "a" ||
		atCap[1] != "b" {
		t.Fatalf("atCap NUL paths: got=%v err=%v", atCap, err)
	}
	_, err = parseNulPaths("a\x00b\x00c\x00", 2)
	if err == nil || !strings.Contains(err.Error(), "too many paths") {
		t.Fatalf("over-limit NUL paths: err=%v", err)
	}
}

func TestEvalExistingPrefix(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	realDir := filepath.Join(base, "real")
	linkDir := filepath.Join(base, "link")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	makeDirLink(t, linkDir, realDir)
	wantLink, err := filepath.EvalSymlinks(linkDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := evalExistingPrefix(linkDir, filepath.EvalSymlinks); got !=
		wantLink {
		t.Fatalf("existing link: got=%q want=%q", got, wantLink)
	}
	missing := filepath.Join(linkDir, "sub", "git")
	wantMissing := filepath.Join(wantLink, "sub", "git")
	if got := evalExistingPrefix(missing, filepath.EvalSymlinks); got !=
		wantMissing {
		t.Fatalf("missing leaf: got=%q want=%q", got, wantMissing)
	}
	noExist := filepath.Join(realDir, "sub", "git")
	failEval := func(string) (string, error) {
		return "", os.ErrNotExist
	}
	if got := evalExistingPrefix(noExist, failEval); got != noExist {
		t.Fatalf("root fallback: got=%q want=%q", got, noExist)
	}
	shortDir := filepath.Join(base, "SHORT~1")
	longDir := filepath.Join(base, "longname")
	fake83 := func(p string) (string, error) {
		if p == shortDir {
			return longDir, nil
		}
		return "", os.ErrNotExist
	}
	got83 := evalExistingPrefix(filepath.Join(shortDir, "sub", "git"),
		fake83)
	want83 := filepath.Join(longDir, "sub", "git")
	if got83 != want83 {
		t.Fatalf("8.3 prefix: got=%q want=%q", got83, want83)
	}
}
