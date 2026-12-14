// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodLefthook is the approved lefthook.yml without its comments.
const goodLefthook = "# SPDX-License-Identifier: Apache-2.0\n" +
	"output:\n  - meta\n  - summary\n  - success\n  - failure\n" +
	"  - execution\n  - execution_out\n  - execution_info\n" +
	"  - skips\n" +
	"pre-commit:\n  parallel: false\n  commands:\n    gate:\n" +
	"      run: scripts/hooks/pre-commit.sh\n" +
	"commit-msg:\n  parallel: false\n  commands:\n    freeze:\n" +
	"      run: scripts/hooks/commit-msg.sh\n" +
	"post-commit:\n  parallel: false\n  commands:\n    auto-sync:\n" +
	"      run: scripts/hooks/post-commit.sh\n" +
	"pre-push:\n  parallel: false\n  commands:\n    gate:\n" +
	"      run: scripts/hooks/pre-push.sh\n      use_stdin: true\n" +
	"no_auto_install: true\n"

// lhRule returns the rule of the lefthook.yml finding, or "".
func lhRule(src string) string {
	_, msg, _ := lefthookFinding(src)
	return msg
}

// TC-190: the shipped lefthook.yml and the fixture copy pass.
func TestLefthookShippedPasses(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("..", "..", lefthookPath))
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"shipped": string(body), "fixture": goodLefthook,
	} {
		if line, msg, _ := lefthookFinding(src); msg != "" {
			t.Errorf("%s lefthook.yml: line %d: %s", name, line, msg)
		}
	}
}

// TC-99, TC-189, E-114: a skip or only key anywhere, in any letter
// case, quoted, or in a flow map, is a bypass.
func TestLefthookSkipOnlyRefused(t *testing.T) {
	cases := []string{
		strings.Replace(goodLefthook, "  parallel: false\n",
			"  skip: true\n", 1),
		strings.Replace(goodLefthook, "      use_stdin: true\n",
			"      only:\n        - merge\n", 1),
		strings.Replace(goodLefthook, "    gate:\n",
			"    gate:\n      SKIP: true\n", 1),
		goodLefthook + "pre-commit: {Skip: true}\n",
		goodLefthook + "\"only\": x\n",
		"skip_output: x\n  - only: y\n",
	}
	for i, src := range cases {
		line, msg, fix := lefthookFinding(src)
		if msg != lefthookBypassMsg || fix != lefthookBypassFix ||
			line < 1 {
			t.Errorf("case %d: want the bypass finding, got %d %q",
				i, line, msg)
		}
	}
	for _, ok := range []string{
		"# skip: true is banned\n" + goodLefthook,
		"skip_lfs: true\n", "exclude_skip: x\n",
	} {
		if lhRule(ok) == lefthookBypassMsg {
			t.Errorf("not a skip or only key: %q", ok)
		}
	}
}

// TC-190: lefthook.yml names exactly the four hooks, and each runs
// one command: its own script in scripts/hooks/.
func TestLefthookShapeRefused(t *testing.T) {
	swap := func(old, repl string) string {
		return strings.Replace(goodLefthook, old, repl, 1)
	}
	cases := map[string]string{
		"empty": "",
		"extra hook": goodLefthook + "prepare-commit-msg:\n  commands:\n" +
			"    x:\n      run: scripts/hooks/pre-commit.sh\n",
		"extra top key": goodLefthook + "extends:\n  - other\n",
		"rc key":        "rc: x.sh\n" + goodLefthook,
		"missing hook": swap("post-commit:\n  parallel: false\n"+
			"  commands:\n    auto-sync:\n"+
			"      run: scripts/hooks/post-commit.sh\n", ""),
		"missing commit-msg": swap("commit-msg:\n  parallel: false\n"+
			"  commands:\n    freeze:\n"+
			"      run: scripts/hooks/commit-msg.sh\n", ""),
		"wrong script": swap("run: scripts/hooks/pre-commit.sh",
			"run: scripts/hooks/pre-push.sh"),
		"other script": swap("run: scripts/hooks/pre-push.sh",
			"run: scripts/x.sh"),
		"second command": swap("    gate:\n      run: scripts/hooks/pre-p",
			"    a:\n      run: scripts/hooks/pre-push.sh\n"+
				"    gate:\n      run: scripts/hooks/pre-p"),
		"command key": swap("      use_stdin: true\n",
			"      glob: x\n"),
		"parallel": swap("  parallel: false\n", "  parallel: true\n"),
		"hook value": swap("post-commit:\n  parallel: false\n"+
			"  commands:\n    auto-sync:\n"+
			"      run: scripts/hooks/post-commit.sh\n",
			"post-commit: x\n"),
		"output word": swap("  - skips\n", "  - nothing\n"),
		"output key":  swap("  - skips\n", "  colors: false\n"),
		"no run":      swap("      run: scripts/hooks/pre-commit.sh\n", ""),
		"stdin value": swap("use_stdin: true", "use_stdin: yes"),
		"item command": swap("    gate:\n      run: scripts/hooks/pre-c",
			"    - gate\n    gate:\n      run: scripts/hooks/pre-c"),
		"hook item": swap("  parallel: false\n  commands:\n    gate:\n"+
			"      run: scripts/hooks/pre-commit.sh\n",
			"  - x\n  commands:\n    gate:\n"+
				"      run: scripts/hooks/pre-commit.sh\n"),
		"deep key": swap("      use_stdin: true\n",
			"      env:\n        x: y\n"),
		"stdin item": swap("      use_stdin: true\n", "      - x\n"),
	}
	for name, src := range cases {
		line, msg, fix := lefthookFinding(src)
		if msg != lefthookShapeMsg || fix != lefthookShapeFix ||
			line < 1 {
			t.Errorf("%s: want the shape finding, got %d %q",
				name, line, msg)
		}
	}
}

// TC-191: YAML forms outside the strict subset are refused, so
// Lefthook never reads a key the gate did not see.
func TestLefthookReaderRefuses(t *testing.T) {
	swap := func(old, repl string) string {
		return strings.Replace(goodLefthook, old, repl, 1)
	}
	cases := map[string]string{
		"tab":         swap("  parallel: false", "\tparallel: false"),
		"quoted":      swap("use_stdin: true", "use_stdin: \"true\""),
		"anchor":      swap("pre-push:\n", "pre-push: &x\n"),
		"alias":       goodLefthook + "x: *y\n",
		"merge key":   swap("  parallel: false", "  <<: *x"),
		"flow map":    swap("use_stdin: true", "use_stdin: {a: 1}"),
		"flow list":   swap("output:\n", "output: [meta]\n"),
		"block text":  swap("run: scripts/hooks/pre-push.sh", "run: |"),
		"odd indent":  swap("  parallel: false\n", "   parallel: false\n"),
		"jump":        swap("    gate:\n", "      gate:\n"),
		"under value": swap("  parallel: false\n", "  parallel: false\n    x: y\n"),
		"under item":  swap("  - skips\n", "  - skips\n    - meta\n"),
		"dup key":     goodLefthook + "pre-push:\n",
		"dup item":    swap("  - skips\n", "  - skips\n  - skips\n"),
		"document":    "---\n" + goodLefthook,
		"comment":     swap("use_stdin: true", "use_stdin: true # x"),
		"crlf":        swap("pre-push:\n", "pre-push:\r\n"),
		"upper key":   swap("pre-push:\n", "Pre-push:\n"),
		"spaced":      swap("use_stdin: true", "use_stdin:  true"),
		"odd item":    swap("  - skips\n", "   - skips\n"),
	}
	for name, src := range cases {
		line, msg, fix := lefthookFinding(src)
		if msg != lefthookReadMsg || fix != lefthookReadFix || line < 1 {
			t.Errorf("%s: want the reader finding, got %d %q",
				name, line, msg)
		}
	}
	if line, _, _ := lefthookFinding(swap("pre-push:\n",
		"pre-push:\r\n")); line != 26 {
		t.Errorf("the reader must name the bad line, got %d", line)
	}
}

// TC-188: a staged JSON config with quoted Lefthook key is refused.
func TestLefthookJSONEnvSuppression(t *testing.T) {
	lh := "LEFT" + "HOOK"
	r := &Report{}
	CheckSuppressions(Entry{
		Path:    "a.json",
		Content: []byte("{\"" + lh + "\": \"0\"}\n"),
	}, r)
	if r.OK() || !strings.Contains(r.Findings[0].Rule, "banned") {
		t.Fatalf("JSON suppression must fail: %+v", r.Findings)
	}
}

// TC-191: the reader keeps the key path of every line.
func TestLefthookReaderPaths(t *testing.T) {
	keys, bad := readLefthook(strings.Split(goodLefthook, "\n"))
	if bad != 0 || len(keys) != 31 {
		t.Fatalf("got %d keys, bad line %d", len(keys), bad)
	}
	stdin := keys[len(keys)-2]
	if strings.Join(stdin.path, "/") != "pre-push/commands/gate/use_stdin" ||
		stdin.value != "true" || stdin.line != 31 {
		t.Fatalf("use_stdin key: %+v", stdin)
	}
	last := keys[len(keys)-1]
	if strings.Join(last.path, "/") != "no_auto_install" ||
		last.value != "true" || last.line != 32 {
		t.Fatalf("last key: %+v", last)
	}
	if k := keys[1]; strings.Join(k.path, "/") != "output/-" ||
		k.value != "meta" {
		t.Fatalf("first item: %+v", k)
	}
}
