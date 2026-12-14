// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// pinRepo makes a temp repository with pin-gate.sh and the given
// files staged. It returns the repository and the vault policy folder.
func pinRepo(t *testing.T, files map[string]string) (string, string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "scripts",
		"pin-gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	dir := filepath.Join(parent, "repo")
	files["scripts/pin-gate.sh"] = string(src)
	files[".opencode/skills/a/SKILL.md"] = "# a\n"
	for p, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, full, body)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "core.autocrlf", "false")
	runGit(t, dir, "add", "-A")
	return dir, filepath.Join(parent, "leviathan-meanders-vault",
		"policy")
}

// runPin runs pin-gate.sh in dir as actor and returns its output.
func runPin(t *testing.T, dir, actor string) (string, error) {
	t.Helper()
	cmd := exec.Command(gitBash(t), filepath.FromSlash("scripts/pin-gate.sh"))
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") &&
			!strings.HasPrefix(kv, "PIN_ACTOR=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PIN_ACTOR="+actor)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// readText reads a file or fails the test.
func readText(t *testing.T, p string) string {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TC-118 round 11: a re-pin with no change journals changed=none, and
// the new pinned kinds are pinned while a plain file is not.
func TestRound11PinJournal(t *testing.T) {
	t.Parallel()
	dir, pol := pinRepo(t, map[string]string{
		"a/.cargo/config.toml": "x = 1\n", "a/build.rs": "fn main() {}\n",
		"tools/run.txt": "y\n", "readme.md": "doc\n",
		"rust-toolchain.toml": "[toolchain]\n"})
	runGit(t, dir, "update-index", "--chmod=+x", "tools/run.txt")
	// Linux reads the mode from disk too, so match the index.
	if err := os.Chmod(filepath.Join(dir, "tools", "run.txt"),
		0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if out, err := runPin(t, dir, "test.bot-1"); err != nil {
			t.Fatalf("pin %d failed: %v\n%s", i, err, out)
		}
	}
	pins := readText(t, filepath.Join(pol, "gate-pins.txt"))
	for _, p := range []string{"a/.cargo/config.toml", "a/build.rs",
		"tools/run.txt", "rust-toolchain.toml", "scripts/pin-gate.sh"} {
		if !strings.Contains(pins, "  "+p+"\n") {
			t.Errorf("%s is not pinned:\n%s", p, pins)
		}
	}
	if strings.Contains(pins, "readme.md") {
		t.Error("a plain doc must not be pinned")
	}
	lines := strings.Split(strings.TrimSpace(
		readText(t, filepath.Join(pol, "pin-journal.txt"))), "\n")
	if len(lines) != 2 || !strings.HasSuffix(lines[1], " changed=none") ||
		!strings.Contains(lines[0], "a/build.rs") ||
		!strings.Contains(lines[0], " actor=test.bot-1 ") {
		t.Fatalf("journal is wrong:\n%s", strings.Join(lines, "\n"))
	}
	writeFile(t, filepath.Join(dir, "a", "build.rs"), "fn main() { }\n")
	runGit(t, dir, "add", "-A")
	if out, err := runPin(t, dir, "owner"); err != nil {
		t.Fatalf("pin failed: %v\n%s", err, out)
	}
	last := readText(t, filepath.Join(pol, "pin-journal.txt"))
	if !strings.HasSuffix(last, " changed=a/build.rs\n") {
		t.Fatalf("one change must be journalled alone:\n%s", last)
	}
}

// TC-118 round 11: a bad PIN_ACTOR or an unreadable old pin list fails
// loudly and writes no pins and no journal line.
func TestRound11PinRefusals(t *testing.T) {
	t.Parallel()
	dir, pol := pinRepo(t, map[string]string{"x.sh": "echo x\n"})
	for _, actor := range []string{"a b", "a\nb", "a;b", "é"} {
		out, err := runPin(t, dir, actor)
		if err == nil || !strings.Contains(out, "PIN_ACTOR") {
			t.Errorf("actor %q must be refused: %s", actor, out)
		}
	}
	if _, err := os.Stat(filepath.Join(pol, "pin-journal.txt")); err == nil {
		t.Fatal("a refused run must not write the journal")
	}
	if err := os.MkdirAll(filepath.Join(pol, "gate-pins.txt"),
		0o755); err != nil {
		t.Fatal(err)
	}
	out, err := runPin(t, dir, "owner")
	if err == nil || !strings.Contains(out, "cannot read") {
		t.Fatalf("an unreadable pin list must fail: %v %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(pol, "pin-journal.txt")); err == nil {
		t.Fatal("a failed run must not write the journal")
	}
	if _, err := os.Stat(filepath.Join(pol, "skill-pins.txt")); err == nil {
		t.Fatal("a failed run must not write the skill pins")
	}
}

// TestRound11PinPluginAndHooks verifies plugin pinning and hook approval.
func TestRound11PinPluginAndHooks(t *testing.T) {
	t.Parallel()
	const xBody = "# x\n"
	dir, pol := pinRepo(t, map[string]string{
		"plugins/claude-leviathan/skills/x.md": xBody,
	})
	out, err := runPin(t, dir, "owner")
	if err != nil || !strings.Contains(out, "plugin-pins.txt") {
		t.Fatalf("lowercase plugin pin failed: %v\n%s", err, out)
	}
	want := sha256Hex([]byte(xBody)) +
		"  plugins/claude-leviathan/skills/x.md\n"
	got := readText(t, filepath.Join(pol, "plugin-pins.txt"))
	if got != want {
		t.Fatalf("plugin-pins.txt = %q, want %q", got, want)
	}
	dir2, pol2 := pinRepo(t, map[string]string{
		"Plugins/Claude-Leviathan/Skills/Y.md": "# y\n",
	})
	if out, err := runPin(t, dir2, "owner"); err != nil {
		t.Fatalf("mixed-case plugin pin failed: %v\n%s", err, out)
	}
	got2 := readText(t, filepath.Join(pol2, "plugin-pins.txt"))
	if !strings.Contains(got2, "Plugins/Claude-Leviathan/Skills/Y.md") {
		t.Fatalf("missing mixed-case plugin path:\n%s", got2)
	}
	const hPath = "plugins/claude-leviathan/Hooks/H.json"
	const hBody = "{}\n"
	dir3, pol3 := pinRepo(t, map[string]string{hPath: hBody})
	out3, err3 := runPin(t, dir3, "owner")
	if err3 == nil || !strings.Contains(out3, "plugin-hook-pins.txt") {
		t.Fatalf("unpinned hook must fail: %v\n%s", err3, out3)
	}
	for _, f := range []string{"plugin-pins.txt", "pin-journal.txt"} {
		if _, err := os.Stat(filepath.Join(pol3, f)); err == nil {
			t.Fatalf("failed hook run must not write %s", f)
		}
	}
	hookPins := filepath.Join(pol3, "plugin-hook-pins.txt")
	writeFile(t, hookPins, strings.Repeat("0", 64)+"  "+hPath+"\n")
	if out, err := runPin(t, dir3, "owner"); err == nil {
		t.Fatalf("wrong hook hash must fail:\n%s", out)
	}
	writeFile(t, hookPins, sha256Hex([]byte(hBody))+"  "+hPath+"\n")
	if out, err := runPin(t, dir3, "owner"); err != nil {
		t.Fatalf("matching hook hash failed: %v\n%s", err, out)
	}
	pPath := filepath.Join(pol3, "plugin-pins.txt")
	if _, err := os.Stat(pPath); err != nil {
		t.Fatalf("plugin-pins.txt missing after approval: %v", err)
	}
}
