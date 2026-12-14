// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pinLine(rel, body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]) + "  " + rel + "\n"
}

func runPluginCheck(t *testing.T, dir string) *Report {
	t.Helper()
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckPluginPins(dir, idx, r)
	return r
}

func TestPluginPinsEmptyRepoPasses(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	if r := runPluginCheck(t, dir); !r.OK() {
		t.Fatalf("empty repo must pass: %v", r.Findings)
	}
}

func TestPluginPinsMissingAndEmptyFail(t *testing.T) {
	t.Parallel()
	const bp = "plugins/claude-leviathan/skills/seo-cluster/" +
		"references/blueprint.md"
	dir := buildFixture(t)
	writeAt(t, dir, bp, "# Blueprint\n")
	runGit(t, dir, "add", "-A")
	r := runPluginCheck(t, dir)
	if r.OK() || len(r.Findings) == 0 ||
		!strings.Contains(r.Findings[0].Rule, "missing") {
		t.Fatalf("missing plugin-pins.txt must fail: %+v", r.Findings)
	}
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt", "")
	r = runPluginCheck(t, dir)
	if r.OK() || len(r.Findings) == 0 ||
		!strings.Contains(r.Findings[0].Rule, "empty") {
		t.Fatalf("empty plugin-pins.txt must fail: %+v", r.Findings)
	}
}

func assertAgentPathsPass(t *testing.T, dir, label string) {
	t.Helper()
	idx, err := LoadIndex(dir)
	if err != nil {
		t.Fatal(err)
	}
	r := &Report{}
	CheckAgentPaths(dir, idx, r)
	if !r.OK() {
		t.Fatalf("CheckAgentPaths must allow %s: %v", label,
			r.Findings)
	}
}

func TestPluginPinsMatchAndTamper(t *testing.T) {
	t.Parallel()
	const bp = "plugins/claude-leviathan/skills/seo-cluster/" +
		"references/blueprint.md"
	dir := buildFixture(t)
	body := "# Blueprint\n"
	writeAt(t, dir, bp, body)
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(bp, body))
	runGit(t, dir, "add", "-A")
	if r := runPluginCheck(t, dir); !r.OK() {
		t.Fatalf("pinned plugin file must pass: %v", r.Findings)
	}
	// Editing without re-pinning fails (TC-96).
	writeAt(t, dir, bp, "# Tampered\n")
	runGit(t, dir, "add", "-A")
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("tampered plugin file must fail")
	}
	// Restore and test unpinned .mcp.json and plugin.json (TC-96).
	writeAt(t, dir, bp, body)
	checkPluginConfigPin(t, dir, bp, body)
	// Deleting a pinned file fails.
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(bp, body))
	runGit(t, dir, "rm", "-q", "--cached", bp)
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("deleted pinned plugin file must fail")
	}
	// Malformed plugin-pins.txt fails.
	writeAt(t, dir, bp, body)
	runGit(t, dir, "add", "-A")
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		"not-a-sha  "+bp+"\n")
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("malformed plugin-pins.txt must fail")
	}
	// Duplicate pin line fails.
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(bp, body)+pinLine(bp, body))
	r := runPluginCheck(t, dir)
	if r.OK() || len(r.Findings) == 0 ||
		!strings.Contains(r.Findings[0].Rule, "duplicate pin") {
		t.Fatalf("duplicate pin must fail: %+v", r.Findings)
	}
}

func assertNoPathLeak(t *testing.T, r *Report, dir,
	wantRule string) {
	t.Helper()
	if r.OK() || len(r.Findings) == 0 {
		t.Fatalf("expected failure with %q, got %+v",
			wantRule, r.Findings)
	}
	vp := vaultPath(dir)
	for _, f := range r.Findings {
		if !strings.Contains(f.Rule, wantRule) {
			t.Fatalf("Rule %q missing %q", f.Rule, wantRule)
		}
		for _, s := range []string{f.Rule, f.Path, f.Fix} {
			if strings.Contains(s, vp) ||
				strings.Contains(s, dir) {
				t.Fatalf("path leaked in finding %+v", f)
			}
		}
	}
}

func TestPluginPinsUnreadableFail(t *testing.T) {
	t.Parallel()
	const bp = "plugins/claude-leviathan/skills/seo-cluster/" +
		"references/blueprint.md"
	t.Run("plugin-pins", func(t *testing.T) {
		t.Parallel()
		dir := buildFixture(t)
		p := filepath.Join(vaultPath(dir), "policy",
			"plugin-pins.txt")
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
		assertNoPathLeak(t, runPluginCheck(t, dir), dir,
			"cannot read plugin-pins.txt")
	})
	t.Run("plugin-hook-pins", func(t *testing.T) {
		t.Parallel()
		dir := buildFixture(t)
		body := "# Blueprint\n"
		writeAt(t, dir, bp, body)
		writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
			pinLine(bp, body))
		runGit(t, dir, "add", "-A")
		p := filepath.Join(vaultPath(dir), "policy",
			"plugin-hook-pins.txt")
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
		assertNoPathLeak(t, runPluginCheck(t, dir), dir,
			"cannot read plugin-hook-pins.txt")
	})
}

func checkPluginConfigPin(t *testing.T, dir, bp, body string) {
	t.Helper()
	for _, extra := range []string{
		"plugins/claude-leviathan/.mcp.json",
		"plugins/claude-leviathan/.claude-plugin/plugin.json",
	} {
		writeAt(t, dir, extra, "{}\n")
		runGit(t, dir, "add", "-A")
		if r := runPluginCheck(t, dir); r.OK() {
			t.Fatalf("unpinned %s must fail", extra)
		}
		pins := pinLine(bp, body) + pinLine(extra, "{}\n")
		writeAt(t, vaultPath(dir), "policy/plugin-pins.txt", pins)
		if r := runPluginCheck(t, dir); !r.OK() {
			t.Fatalf("pinned %s must pass: %v", extra, r.Findings)
		}
		assertAgentPathsPass(t, dir, "pinned "+extra)
		runGit(t, dir, "rm", "-q", "--cached", extra)
		_ = os.Remove(filepath.Join(dir, filepath.FromSlash(extra)))
	}
}

func TestPluginHooksBlockedUnlessPinned(t *testing.T) {
	t.Parallel()
	cases := []string{
		"plugins/claude-leviathan/hooks/h.json",
		"plugins/claude-leviathan/Hooks/H.json",
	}
	for _, hook := range cases {
		t.Run(hook, func(t *testing.T) {
			t.Parallel()
			checkPluginHookCase(t, hook)
		})
	}
}

func checkPluginHookCase(t *testing.T, hook string) {
	t.Helper()
	dir := buildFixture(t)
	body := "{\"hooks\":[]}\n"
	writeAt(t, dir, hook, body)
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(hook, body))
	runGit(t, dir, "add", "-A")
	// Pinned only in plugin-pins.txt must fail (TC-97).
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("hook without plugin-hook-pins.txt must fail")
	}
	// Pinning in both passes CheckPluginPins and CheckAgentPaths.
	writeAt(t, vaultPath(dir), "policy/plugin-hook-pins.txt",
		pinLine(hook, body))
	if r := runPluginCheck(t, dir); !r.OK() {
		t.Fatalf("owner-pinned hook must pass: %v", r.Findings)
	}
	assertAgentPathsPass(t, dir, "pinned "+hook)
	// Wrong hash in plugin-hook-pins.txt fails.
	bad := strings.Repeat("0", 64) + "  " + hook + "\n"
	writeAt(t, vaultPath(dir), "policy/plugin-hook-pins.txt", bad)
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("wrong hash in plugin-hook-pins.txt must fail")
	}
	// Hook pinned only in plugin-hook-pins.txt must fail.
	checkHookRequiresPluginPin(t, dir, hook, body)
	// Missing hook fails even when pinned.
	writeAt(t, vaultPath(dir), "policy/plugin-hook-pins.txt",
		pinLine(hook, body))
	runGit(t, dir, "rm", "-q", "--cached", hook)
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("missing pinned hook must fail")
	}
}

func checkHookRequiresPluginPin(t *testing.T, dir, hook,
	body string) {
	t.Helper()
	writeAt(t, vaultPath(dir), "policy/plugin-hook-pins.txt",
		pinLine(hook, body))
	pinsFile := filepath.Join(vaultPath(dir), "policy",
		"plugin-pins.txt")
	if err := os.Remove(pinsFile); err != nil {
		t.Fatal(err)
	}
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("hook without plugin-pins.txt must fail")
	}
	const readme = "plugins/claude-leviathan/README.md"
	writeAt(t, dir, readme, "# Readme\n")
	runGit(t, dir, "add", "-A")
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(readme, "# Readme\n"))
	if r := runPluginCheck(t, dir); r.OK() {
		t.Fatal("hook omitted from plugin-pins.txt must fail")
	}
	runGit(t, dir, "rm", "-q", "--cached", readme)
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(hook, body))
}
