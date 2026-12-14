// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// goCommand finds a go command on a line that is not a comment.
var goCommand = regexp.MustCompile(
	`(^|[\s(;&|])go (test|build|vet|run|install|tool|env)\b`)

// firstGoLine returns the offset of the first non-comment line that
// runs a go command, or -1.
func firstGoLine(body string) int {
	at := 0
	for _, line := range strings.SplitAfter(body, "\n") {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "#") && goCommand.MatchString(trim) {
			return at
		}
		at += len(line)
	}
	return -1
}

// TC-118 round 10: every pinned script that runs a go command clears
// the inherited Go settings first, and every workflow that runs one
// sets GOENV, GOWORK, and GO111MODULE at workflow level.
func TestRound10GoEnvCleared(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	want := map[string][]string{
		"scripts/*.sh": {"\nexport GOFLAGS=\n", "\nexport GOENV=off\n",
			"\nexport GOWORK=off\n", "\nexport GO111MODULE=on\n"},
		".github/workflows/*.yml": {"\nenv:\n  GOENV: 'off'\n" +
			"  GOWORK: 'off'\n  GO111MODULE: 'on'\n"},
	}
	seen := 0
	for glob, needs := range want {
		files, err := filepath.Glob(filepath.Join(root, glob))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files for %s: %v", glob, err)
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			body := string(data)
			first := firstGoLine(body)
			if first < 0 {
				continue
			}
			seen++
			for _, n := range needs {
				if at := strings.Index(body, n); at < 0 || at > first {
					t.Errorf("%s runs go before it sets %q", f,
						strings.TrimSpace(n))
				}
			}
		}
	}
	if seen < 6 {
		t.Fatalf("too few files run go: %d", seen)
	}
	if firstGoLine("# go test x\necho\n") != -1 ||
		firstGoLine("a\n( cd x && go test ./... )\n") != 2 {
		t.Error("firstGoLine is wrong")
	}
}

// TC-118 round 10: pin-gate.sh pins the owner-pinned folders and the
// .sh and .bash files in any case, as isOwnerPinned reads them.
func TestRound10PinGateIgnoresCase(t *testing.T) {
	t.Parallel()
	bash := gitBash(t)
	src, err := os.ReadFile(filepath.Join("..", "..", "scripts",
		"pin-gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	dir := filepath.Join(parent, "repo")
	files := map[string]string{
		"scripts/pin-gate.sh":         string(src),
		"tools/x.SH":                  "echo x\n",
		"docs/run.Bash":               "echo y\n",
		"LefTHook.YML":                "pre-commit:\n",
		"docs/readme.txt":             "plain\n",
		".opencode/skills/a/SKILL.md": "# a\n",
	}
	for p, body := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "core.autocrlf", "false")
	runGit(t, dir, "add", "-A")
	cmd := exec.Command(bash, filepath.FromSlash("scripts/pin-gate.sh"))
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "PIN_ACTOR=test")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pin-gate failed: %v\n%s", err, out)
	}
	pins, err := os.ReadFile(filepath.Join(parent,
		"leviathan-meanders-vault", "policy", "gate-pins.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"tools/x.SH", "docs/run.Bash",
		"LefTHook.YML", "scripts/pin-gate.sh"} {
		if !strings.Contains(string(pins), "  "+p+"\n") {
			t.Errorf("%s is not pinned:\n%s", p, pins)
		}
	}
	if strings.Contains(string(pins), "readme.txt") {
		t.Error("a plain doc must not be pinned")
	}
}
