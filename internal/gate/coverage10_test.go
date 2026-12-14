// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHeredocStart(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"cat <<EOF":   "EOF",
		"cat <<-EOF":  "EOF",
		"cat <<'EOF'": "EOF",
		"echo hello":  "",
	}
	for line, want := range cases {
		if got := heredocStart(line); got != want {
			t.Errorf("%q: got %q want %q", line, got, want)
		}
	}
}

func TestBraceDelta(t *testing.T) {
	t.Parallel()
	if d, c := braceDelta("f() {"); d != 1 || c != 0 {
		t.Fatalf("open: %d %d", d, c)
	}
	if d, c := braceDelta("fi; }"); d != -1 || c != 1 {
		t.Fatalf("close: %d %d", d, c)
	}
	for _, line := range []string{`echo "}"`, `echo '}'`, `# }`} {
		if d, c := braceDelta(line); d != 0 || c != 0 {
			t.Errorf("%q: %d %d", line, d, c)
		}
	}
}

func TestShellFiClose(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("f() {\n")
	for i := 0; i < 68; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("fi; }\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("a fi; } close must still count")
	}
}

func TestShellHeredoc(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("f() {\n")
	b.WriteString("cat <<EOF\n")
	b.WriteString("}\n")
	b.WriteString("EOF\n")
	for i := 0; i < 70; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("}\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("a brace in a heredoc must be ignored")
	}
}

func TestCheckAgentPaths(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAgentPaths(dir, idx, r)
	if !r.OK() {
		t.Fatalf("pinned skills failed: %v", r.Findings)
	}
	writeAt(t, dir, ".opencode/skills/evil/SKILL.md", "# evil\n")
	runGit(t, dir, "add", "-A")
	idx, err = LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckAgentPaths(dir, idx, r)
	if r.OK() {
		t.Fatal("an unpinned skill must fail")
	}
	dir2 := buildFixture(t)
	writeAt(t, dir2, ".mcp.json", "{}\n")
	runGit(t, dir2, "add", "-A")
	idx, err = LoadIndex(dir2)
	if err != nil {
		t.Fatal(err)
	}
	r = &Report{}
	CheckAgentPaths(dir2, idx, r)
	if r.OK() {
		t.Fatal("an MCP config must fail")
	}
}

// TC-187: a file in the retired .githooks folder is refused.
func TestCheckHooksBad(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, dir, ".githooks/post-checkout", "#!/bin/sh\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckHooks(dir, idx, r)
	if r.OK() || r.Findings[0].Rule != lefthookRetiredMsg {
		t.Fatalf("a .githooks file must be refused: %+v", r.Findings)
	}
}

func TestWorkflowOKBans(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	good := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	bad := []string{
		strings.Replace(good, "on: push", "on: workflow_run", 1),
		strings.Replace(good, "on: push", "on: issue_comment", 1),
		strings.Replace(good, "ubuntu-24.04", "self-hosted", 1),
		strings.Replace(good, "permissions:",
			"secrets: inherit\npermissions:", 1),
		strings.Replace(good, "jobs:", "container: node:20\njobs:", 1),
	}
	prWrite := strings.Replace(good, "on: push", "on: pull_request", 1)
	prWrite = strings.Replace(prWrite, "contents: read",
		"contents: write", 1)
	bad = append(bad, prWrite)
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("banned workflow passed: %q", body)
		}
	}
}

func TestCheckNameDevcontainer(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckName(Entry{Path: ".devcontainer/devcontainer.json"}, r)
	if r.OK() {
		t.Fatal("a devcontainer must fail")
	}
}

func TestVerifyTagCommitMessage(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "token "+token)
	tree, err := LoadTree(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a token in the tagged commit must fail")
	}
}

func TestVerifyTagOffMain(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	base := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "refs/remotes/origin/main", base)
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a tag off main must fail")
	}
}

func TestCheckAgentMissingPins(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(vaultPath(dir), "policy",
		"skill-pins.txt")); err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAgentPaths(dir, idx, r)
	if r.OK() {
		t.Fatal("missing skill pins must fail")
	}
}

func TestBraceEscape(t *testing.T) {
	t.Parallel()
	if d, c := braceDelta(`echo "\"}"`); d != 0 || c != 0 {
		t.Fatalf("escaped quote: %d %d", d, c)
	}
	if got := heredocStart("cat <<EOF; echo"); got != "EOF" {
		t.Fatalf("heredoc: %q", got)
	}
}

func TestDeletedEntry(t *testing.T) {
	t.Parallel()
	r := &Report{}
	checkEntry(Entry{Path: "a.go", Deleted: true}, nil, r)
	if !r.OK() {
		t.Fatalf("a deleted entry failed: %v", r.Findings)
	}
}

func TestCheckPinsMissingFile(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "rm", "-q", "--cached", "AGENTS.md")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("a deleted pinned file must fail")
	}
}

func TestWorkflowNeedsPermissions(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\njobs:\n  x:\n" +
		"    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: a@" + sha + "\n"
	if workflowOK(head) {
		t.Fatal("a workflow without permissions must fail")
	}
	body := "permissions:\n  actions: write\n" + head
	if workflowOK(body) {
		t.Fatal("a workflow without contents read must fail")
	}
	body = "permissions:\n  contents: read\n" + head
	if !workflowOK(body) {
		t.Fatal("a least-privilege workflow must pass")
	}
}

func TestWriteReceiptIncomplete(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	key := []byte(strings.Repeat("k", 32))
	if err := writeReceipt(dir, idx, Reviews{}, key); err == nil {
		t.Fatal("empty reviews must fail")
	}
	rev := Reviews{Author: "a", Waves: []string{"w"},
		Skills: []SkillRecord{{Name: "code-review"}}}
	if err := writeReceipt(dir, idx, rev, key); err == nil {
		t.Fatal("a partial skill list must fail")
	}
}

func TestPushBlankInput(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	if err := VerifyPush(dir, strings.NewReader("\n\n")); err == nil {
		t.Fatal("blank input must fail")
	}
}

func TestPushBadRefName(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	line := "refs/tags/" + token + " " + strings.Repeat("a", 40) +
		" refs/tags/" + token + " " + strings.Repeat("0", 40) + "\n"
	if err := VerifyPush(dir, strings.NewReader(line)); err == nil {
		t.Fatal("a token in a ref name must fail")
	}
}

func TestCheckPinsOmitRequired(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	p := filepath.Join(vaultPath(dir), "policy", "gate-pins.txt")
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	if err := os.WriteFile(p, []byte(strings.Join(lines[1:], "\n")),
		0o600); err != nil {
		t.Fatal(err)
	}
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckGatePins(dir, idx, r)
	if r.OK() {
		t.Fatal("a pin file without a required entry must fail")
	}
}

func TestTagNeedsOriginMain(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "-d", "refs/remotes/origin/main")
	runGit(t, dir, "update-ref", "-d", "refs/heads/main")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a tag without origin/main must fail")
	}
}

func TestTagOnLocalMain(t *testing.T) {
	t.Parallel()
	dir, key := attackRepo(t)
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	tree, err := LoadCommit(dir, "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	rev := Reviews{Author: "author", Waves: []string{"w"},
		Skills: skillRecords(t, dir, tree)}
	if err := writeReceipt(dir, tree, rev, key); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "update-ref", "refs/heads/main", "HEAD")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 64)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("a tag on local main failed: %v", err)
	}
}
