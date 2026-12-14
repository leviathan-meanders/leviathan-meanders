// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gateShRepo makes a temp repository holding the live scripts/gate.sh
// and the extra files given, all staged. There is no vault next to it.
func gateShRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "scripts",
		"gate.sh"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "repo")
	files["scripts/gate.sh"] = string(src)
	for rel, body := range files {
		writeAt(t, dir, rel, body)
	}
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "config", "core.autocrlf", "false")
	runGit(t, dir, "add", "-f", "-A")
	return dir
}

// runGateSh runs scripts/gate.sh in dir with a clean Git setup plus
// the extra environment given, and returns its combined output.
func runGateSh(t *testing.T, dir string, extra ...string) (string,
	error) {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	writeFile(t, empty, "")
	cmd := exec.Command(gitBash(t), filepath.FromSlash("scripts/gate.sh"),
		"check", "--no-compile")
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	cmd.Env = append(cmd.Env, extra...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// TC-204: a tracked .cache file makes gate.sh fail before it writes to
// the cache or builds anything, whatever the case of the folder name
// and even when Git is told to read pathspecs literally.
func TestGateShRefusesTrackedCache(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, path string
		extra      []string
	}{
		{"plain", ".cache/x", nil},
		{"upper", ".CACHE/go-build/x", nil},
		{"literal", ".cache/x", []string{"GIT_LITERAL_PATHSPECS=1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := gateShRepo(t, map[string]string{tc.path: "plant\n"})
			out, err := runGateSh(t, dir, tc.extra...)
			if err == nil {
				t.Fatalf("gate.sh passed with a tracked cache: %s", out)
			}
			if !strings.Contains(out, "GATE FAIL: the cache folder "+
				".cache is tracked in Git") {
				t.Fatalf("wrong refusal: %s", out)
			}
			if strings.Contains(out, "pins are missing") ||
				strings.Contains(out, "cannot build") {
				t.Fatalf("gate.sh went past the cache check: %s", out)
			}
			tmp := filepath.Join(dir, ".cache", "tmp")
			if _, err := os.Stat(tmp); err == nil {
				t.Fatalf("gate.sh wrote %s before refusing", tmp)
			}
		})
	}
}

// TC-204 control: with no tracked cache, gate.sh passes the cache
// check and stops at the missing vault pins, so the check above is
// the one that refused.
func TestGateShUntrackedCacheReachesPins(t *testing.T) {
	t.Parallel()
	dir := gateShRepo(t, map[string]string{"readme.md": "doc\n"})
	out, err := runGateSh(t, dir)
	if err == nil {
		t.Fatalf("gate.sh passed with no vault: %s", out)
	}
	if strings.Contains(out, "is tracked in Git") {
		t.Fatalf("untracked cache was refused: %s", out)
	}
	if !strings.Contains(out, "GATE FAIL: the gate pins are missing") {
		t.Fatalf("gate.sh did not reach the pin check: %s", out)
	}
}
