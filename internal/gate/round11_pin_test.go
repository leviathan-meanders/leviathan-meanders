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
