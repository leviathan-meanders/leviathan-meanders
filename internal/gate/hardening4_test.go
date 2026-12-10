// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

func TestBlockSecretFolded(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - run: >\n          echo ${{ secrets\n" +
		"          . TOKEN }}\n" +
		"      - uses: a@" + sha + "\n"
	if workflowOK(body) {
		t.Fatal("a folded secrets expression must fail")
	}
}

func TestDoubleQuoteContinuation(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: pull_request\n" +
		"permissions:\n  contents: read\n" +
		"jobs:\n  x:\n    permissions: \"write-\\\n" +
		"      all\"\n" +
		"    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	if workflowOK(body) {
		t.Fatal("a quoted line continuation must fail")
	}
}

func TestUnicodeLineBreaks(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: pull_request\npermissions:\n  contents: read\n" +
		"  issues:\u2028    write\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	if workflowOK(body) {
		t.Fatal("a Unicode line break must fail")
	}
}

func TestBackslashSecret(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: a@" + sha + "\n" +
		"        env:\n          TOKEN: \"${{ secrets\\ . TOKEN }}\"\n"
	if workflowOK(body) {
		t.Fatal("a backslash escape must fail")
	}
}

func TestBlockHashSecret(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - run: |\n          echo \"foo\n" +
		"          # ${{ secrets.T }}\"\n          echo done\n" +
		"      - uses: a@" + sha + "\n"
	if workflowOK(body) {
		t.Fatal("a secret after # in a block must fail")
	}
}

func TestUnicodeSpaceSecret(t *testing.T) {
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: a@" + sha + "\n"
	bad := []string{
		head + "        env:\n          TOKEN: \"${{ secrets\u00a0.TOKEN }}\"\n",
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
			"      - run: |\n          echo ${{ secrets\u00a0.TOKEN }}\n" +
			"      - uses: a@" + sha + "\n",
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("Unicode space secret passed: %q", body)
		}
	}
}

func TestSecretsNewForms(t *testing.T) {
	cases := []string{
		`{"pass` + `word": "my secret"}`,
		"---- BEGIN SSH2 ENCRYPTED PRIVATE " + "KEY ----",
		"/mnt/c/" + "Users/bob/x",
		`\server\` + `Users\bob\x`,
		"c://" + `Users\bob`,
		"//h/" + `Users\bob`,
		"key: sk-" + "abcdefghij0123456789",
	}
	for _, body := range cases {
		r := &Report{}
		CheckSecrets(Entry{Path: "x.txt",
			Content: []byte(body)}, r)
		if r.OK() {
			t.Errorf("missed secret: %q", body)
		}
	}
}

func TestWorkflowServicesAndMatrix(t *testing.T) {
	sha := strings.Repeat("a", 40)
	head := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n" +
		"    steps:\n      - uses: a@" + sha + "\n"
	bad := []string{
		head + "    services:\n      db:\n        image: postgres:16\n",
		"name: x\non: push\npermissions:\n  contents: read\n" +
			"jobs:\n  x:\n    strategy:\n      matrix:\n" +
			"        include:\n          - group: gpu\n" +
			"    runs-on: ${{ matrix.group }}\n" +
			"    steps:\n      - uses: a@" + sha + "\n",
	}
	for _, body := range bad {
		if workflowOK(body) {
			t.Errorf("banned workflow passed: %q", body)
		}
	}
}

func TestNestedAgentConfig(t *testing.T) {
	for _, p := range []string{
		".claude-plugin/plugin.json", "docs/CLAUDE.md",
		"docs/CLAUDE.local.md", "docs/GEMINI.md",
		"internal/gate/AGENTS.md", ".github/instructions/x.md",
		".github/prompts/x.md",
	} {
		if !isAgentConfig(p) {
			t.Errorf("%q must be blocked", p)
		}
	}
	if isAgentConfig("AGENTS.md") || isAgentConfig("CLAUDE.md") ||
		isAgentConfig("GEMINI.md") {
		t.Fatal("the root rulebooks must pass")
	}
}

func TestBareSecretsContext(t *testing.T) {
	sha := strings.Repeat("a", 40)
	body := "name: x\non: push\npermissions:\n  contents: read\n" +
		"jobs:\n  x:\n    runs-on: ubuntu-24.04\n    steps:\n" +
		"      - uses: a@" + sha + "\n" +
		"        env:\n          ALL: ${{ toJSON(secrets) }}\n"
	if workflowOK(body) {
		t.Fatal("a bare secrets context must fail")
	}
}
