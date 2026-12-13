// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckFormat(t *testing.T) {
	t.Parallel()
	cases := []struct {
		body string
		ok   bool
	}{
		{"package main\nfunc  main(){}\n", false},
		{"package main\n", true},
		{"package", false},
	}
	for _, c := range cases {
		r := &Report{}
		CheckFormat(Entry{Path: "x.go", Content: []byte(c.body)}, r)
		if r.OK() != c.ok {
			t.Errorf("%q: %v", c.body, r.Findings)
		}
	}
	r := &Report{}
	CheckFormat(Entry{Path: "x.md", Content: []byte("x")}, r)
	if !r.OK() {
		t.Fatal("a Markdown file must skip the format check")
	}
	CheckFormat(Entry{Path: "x.go", Deleted: true}, r)
}

func TestScanText(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	token := "gh" + "p_" + strings.Repeat("a", 36)
	if err := ScanText(dir, token); err == nil {
		t.Fatal("a token must fail the scan")
	}
	if err := ScanText(dir, "private.example"); err == nil {
		t.Fatal("a deny-list name must fail the scan")
	}
	if err := ScanText(dir, "a clean sentence"); err != nil {
		t.Fatalf("a clean text failed: %v", err)
	}
}

func TestIsAgentConfig(t *testing.T) {
	t.Parallel()
	bad := []string{
		".opencode/plugin/x.js", ".claude/settings.json",
		".mcp.json", "sub/.mcp.json", "opencode.json",
		"opencode.jsonc", "CLAUDE.local.md",
		".github/copilot-instructions.md",
		".cursor/rules/x.md", ".windsurf/x", ".continue/x",
		".codex/x", ".gemini/x", ".aider.conf.yml",
		"plugins/claude-leviathan/hooks/x.json",
		"plugins/claude-leviathan/commands/x.md",
		"plugins/claude-leviathan/.claude-plugin/plugin.json",
	}
	for _, p := range bad {
		if !isAgentConfig(p) {
			t.Errorf("%q should be an agent config", p)
		}
	}
	good := []string{
		".opencode/skills/x/SKILL.md",
		"plugins/claude-leviathan/skills/seo-cluster/references/blueprint.md",
		"README.md",
	}
	for _, p := range good {
		if isAgentConfig(p) {
			t.Errorf("%q should be allowed", p)
		}
	}
}

func TestCheckAgentPathsChanged(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, dir, ".opencode/skills/code-review/SKILL.md", "# changed\n")
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAgentPaths(dir, idx, r)
	if r.OK() {
		t.Fatal("a changed skill must fail")
	}
}

func TestCheckAgentPathsMissing(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	runGit(t, dir, "rm", "-q", "--cached",
		".opencode/skills/code-review/SKILL.md")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAgentPaths(dir, idx, r)
	if r.OK() {
		t.Fatal("a missing skill must fail")
	}
}

func TestTagBaselineMissing(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	if err := os.Remove(filepath.Join(vaultPath(dir), "policy",
		"receipt-baseline.txt")); err != nil {
		t.Fatal(err)
	}
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	runGit(t, dir, "tag", "-a", "v1", "-m", "release")
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err == nil {
		t.Fatal("a missing baseline must fail a tag")
	}
}

func TestWorkflowUsesVariants(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n"
	good := head + "      -  uses: a@" + sha + "\n"
	if !workflowOK(good) {
		t.Fatal("two spaces after the dash must pass")
	}
	good = head + "      - uses : a@" + sha + "\n"
	if !workflowOK(good) {
		t.Fatal("a space before the colon must pass")
	}
	bad := []string{
		head + "      - {uses: a@v4}\n",
		head + "      - uses: a@v4 # @" + sha + "\n",
		"name: x\non: pull_request\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    permissions:\n      id-token: write\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
		"# permissions:\n#   contents: read\n" +
			"name: x\non: push\njobs:\n  x:\n" +
			"    runs-on: ubuntu-24.04\n    steps:\n" +
			"      - uses: a@" + sha + "\n",
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("banned workflow passed: %q", body)
		}
	}
}

func TestUsesValueComment(t *testing.T) {
	t.Parallel()
	if got := stripYAMLComment("a: b # c"); got != "a: b " {
		t.Fatalf("comment: %q", got)
	}
	if got := stripYAMLComment(`a: "x # y"`); got != `a: "x # y"` {
		t.Fatalf("quoted comment: %q", got)
	}
	if v, ok := usesValue(`-  uses : a@b`); !ok || v != "a@b" {
		t.Fatalf("uses: %q %v", v, ok)
	}
}

func TestReadBlobs(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := readBlobs(dir, idx, nil); err != nil || len(got) != 0 {
		t.Fatalf("empty: %v %v", got, err)
	}
	p := ".opencode/skills/code-review/SKILL.md"
	got, err := readBlobs(dir, idx, []string{p})
	if err != nil || len(got[p]) == 0 {
		t.Fatalf("blob: %v %v", got, err)
	}
	if _, err := readBlobs(dir, idx, []string{"missing"}); err == nil {
		t.Fatal("a missing blob must fail")
	}
}

func TestCheckCacheSize(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, ".cache/x", strings.Repeat("x", 20))
	r := &Report{}
	checkCache(dir, r, 10, 100)
	if r.OK() {
		t.Fatal("a size cap must fail")
	}
}

func TestCheckWorkflowsBatch(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: a@" + sha + "\n"
	writeAt(t, dir, ".github/workflows/a.yml", body)
	writeAt(t, dir, ".github/workflows/b.yml", body)
	runGit(t, dir, "add", "-A")
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckWorkflows(dir, idx, r)
	if !r.OK() {
		t.Fatalf("two good workflows failed: %v", r.Findings)
	}
}

func TestWorkflowFlowSpacing(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n"
	for _, line := range []string{
		"      - { uses: a@v4 }\n",
		"      - { name: x, uses: a@v4 }\n",
	} {
		if workflowOK(head + line) {
			t.Errorf("flow-style uses passed: %q", line)
		}
	}
	if !workflowOK(head + "      - uses: a@" + sha + "\n") {
		t.Fatal("a normal uses line must pass")
	}
}

func TestTagPreBaseline(t *testing.T) {
	t.Parallel()
	dir, _ := attackRepo(t)
	first := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	writeAt(t, dir, "a.txt", "1\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a")
	second := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "HEAD"))
	writeAt(t, vaultPath(dir), "policy/receipt-baseline.txt", second)
	runGit(t, dir, "tag", "-a", "v1", "-m", "release", first)
	tag := strings.TrimSpace(gitOrFail(t, dir, "rev-parse", "v1"))
	zero := strings.Repeat("0", 40)
	input := "refs/tags/v1 " + tag + " refs/tags/v1 " + zero + "\n"
	if err := VerifyPush(dir, strings.NewReader(input)); err != nil {
		t.Fatalf("a pre-baseline tag failed: %v", err)
	}
}

func TestWorkflowPermissionsStructure(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	sha2 := "a@" + sha
	base := "name: x\non: pull_request\njobs:\n  x:\n" +
		"    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: " + sha2 + "\n"
	bad := []string{
		"name: x\non: pull_request\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - run: |\n" +
			"          permissions:\n            contents: read\n" +
			"      - uses: " + sha2 + "\n",
		"name: x\non: pull_request\n" +
			"permissions: { contents: read, issues: write }\n" +
			base[len("name: x\non: pull_request\n"):],
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on:\n      group: gpu\n" +
			"    steps:\n      - uses: " + sha2 + "\n",
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - { 'uses': actions/checkout@v4 }\n",
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("banned workflow passed: %q", body)
		}
	}
}

func TestAgentConfigCase(t *testing.T) {
	t.Parallel()
	for _, p := range []string{
		".MCP.json", "CLAUDE.local.MD", "Opencode.json",
		"plugins/claude-leviathan/Hooks/x.json",
	} {
		if !isAgentConfig(p) {
			t.Errorf("%q must be blocked", p)
		}
	}
}

func TestBinarySecretBoundary(t *testing.T) {
	t.Parallel()
	token := "xgh" + "p_" + strings.Repeat("a", 36)
	r := &Report{}
	CheckSecrets(Entry{Path: "x.png", Binary: true, Content: []byte(token)}, r)
	if r.OK() {
		t.Fatal("a token after a word byte must fail")
	}
}

func TestWorkflowBlockScalars(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	for _, header := range []string{
		"|", "|-", "|+", "|2", "|2-", ">-", ">+",
	} {
		body := "name: x\non: pull_request\n" +
			"permissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - run: " + header + "\n" +
			"          permissions:\n" +
			"            contents: write\n" +
			"      - uses: a@" + sha + "\n"
		if !workflowOK(body) {
			t.Errorf("block scalar %q was parsed as config", header)
		}
	}
	control := "name: x\non: pull_request\n" +
		"permissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - run: |-\n" +
		"          echo issues: write\n" +
		"      - uses: a@" + sha + "\n"
	if !workflowOK(control) {
		t.Fatal("a real top-level permission must pass")
	}
}

func TestWorkflowQuotedScopes(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	head := "name: x\non: pull_request\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	for _, body := range []string{
		"name: x\non: pull_request\n" +
			"permissions: { contents: read, \"issues\": write }\n" +
			head[len("name: x\non: pull_request\n"):],
		"name: x\non: pull_request\n" +
			"permissions: { contents: read, 'issues': write }\n" +
			head[len("name: x\non: pull_request\n"):],
		"name: x\non: pull_request\n" +
			"permissions: { contents: read,\n" +
			"  \"issues\": write }\n" +
			head[len("name: x\non: pull_request\n"):],
		"name: x\non: pull_request\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
			"    permissions:\n      contents: read\n" +
			"    steps:\n      - uses: a@" + sha + "\n" +
			"  y:\n    runs-on: ubuntu-24.04\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
	} {
		if workflowOK(body) {
			t.Errorf("quoted/job permission passed: %q", body)
		}
	}
}

func TestWorkflowQuotedKeys(t *testing.T) {
	t.Parallel()
	sha := strings.Repeat("a", 40)
	good := "name: x\non: push\n" +
		"\"permissions\":\n  \"contents\": read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	if workflowOK(good) {
		t.Fatal("quoted keys must fail closed")
	}
	group := "name: x\non: push\n" +
		"permissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on:\n      \"group\": gpu\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	if workflowOK(group) {
		t.Fatal("a quoted runner group must fail")
	}
	spaced := "name: x\non: push\n" +
		"permissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on :\n      group : gpu\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	if workflowOK(spaced) {
		t.Fatal("a spaced runner group must fail")
	}
}
