// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// cleanGit runs one git command in dir with no GIT_ variable and an
// empty global config, feeds it stdin, and returns its output.
func cleanGit(t *testing.T, dir, stdin string, args ...string) []byte {
	t.Helper()
	empty := filepath.Join(t.TempDir(), "empty.gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+empty,
		"GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return out
}

// stagedEntry is one record of git ls-files -s.
type stagedEntry struct{ mode, sha, path string }

// readStaged lists the staged entries of the repo at top.
func readStaged(t *testing.T, top string) []stagedEntry {
	t.Helper()
	raw := cleanGit(t, top, "", "ls-files", "-s", "-z")
	var out []stagedEntry
	for _, rec := range strings.Split(string(raw), "\x00") {
		meta, p, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 3 {
			continue
		}
		out = append(out, stagedEntry{f[0], f[1], p})
	}
	return out
}

// readBlobs reads every blob of ents in one cat-file --batch call.
func readBlobs(t *testing.T, top string, ents []stagedEntry) [][]byte {
	t.Helper()
	var in strings.Builder
	for _, e := range ents {
		in.WriteString(e.sha + "\n")
	}
	raw := cleanGit(t, top, in.String(), "cat-file", "--batch")
	rd := bufio.NewReader(bytes.NewReader(raw))
	bodies := make([][]byte, 0, len(ents))
	for range ents {
		head, err := rd.ReadString('\n')
		f := strings.Fields(head)
		if err != nil || len(f) != 3 || f[1] != "blob" {
			t.Fatalf("bad cat-file header %q: %v", head, err)
		}
		n, err := strconv.Atoi(f[2])
		if err != nil {
			t.Fatal(err)
		}
		body := make([]byte, n+1)
		if _, err := io.ReadFull(rd, body); err != nil {
			t.Fatal(err)
		}
		bodies = append(bodies, body[:n])
	}
	return bodies
}

// stagedCopyRepo copies the staged tree of this repository into a new
// repo with one commit, so the copy is a clean staged tree. It writes
// a stub vault beside it: a deny-list with a fresh needle that no file
// holds, gate pins for every path, and skill pins for every skill.
// Example: a photocopy of the real tree, with a test key ring next to
// it.
func stagedCopyRepo(t *testing.T) string {
	t.Helper()
	top := strings.TrimSpace(string(cleanGit(t, ".", "",
		"rev-parse", "--show-toplevel")))
	ents := readStaged(t, top)
	bodies := readBlobs(t, top, ents)
	dir := t.TempDir()
	var execs []string
	var skills strings.Builder
	for i, e := range ents {
		writeScope(t, dir, e.path, string(bodies[i]))
		if strings.HasPrefix(e.path, ".opencode/skills/") {
			sum := sha256.Sum256(bodies[i])
			fmt.Fprintf(&skills, "%x %s\n", sum, e.path)
		}
		if e.mode == "100755" {
			execs = append(execs, e.path)
		}
	}
	gitScope(t, dir, "init", "-q", "--object-format=sha256")
	gitScope(t, dir, "add", "-A", "-f")
	if len(execs) > 0 {
		gitScope(t, dir, append([]string{"update-index",
			"--chmod=+x", "--"}, execs...)...)
	}
	gitScope(t, dir, "-c", "commit.gpgSign=false", "-c", "user.name=t",
		"-c", "user.email=t@example.test", "commit", "-q", "-m", "c")
	policy := filepath.Join(dir, "..", "leviathan-meanders-vault",
		"policy")
	needle := fmt.Sprintf("no-such-needle-%d\n", time.Now().UnixNano())
	writeScope(t, policy, "denylist.txt", needle)
	var pins strings.Builder
	for _, e := range readStaged(t, dir) {
		pins.WriteString(e.sha + " " + e.path + "\n")
	}
	writeScope(t, policy, "gate-pins.txt", pins.String())
	writeScope(t, policy, "skill-pins.txt", skills.String())
	return dir
}

// stageScope writes one file and stages it without a commit.
func stageScope(t *testing.T, dir, rel, body string) {
	t.Helper()
	writeScope(t, dir, rel, body)
	gitScope(t, dir, "add", "-f", "--", rel)
}

// TC-209: the staged-index mode (no --git-dir) on a clean staged tree
// with a stub vault passes with exit 0 and says it is not a commit
// pass. A staged change to lefthook.yml or a new internal/gate file
// is refused by name with exit 1, and the changed-path list is known.
// A --report into a missing folder fails with a code other than 0.
func TestCheckNoCompileStagedTree(t *testing.T) {
	dir := stagedCopyRepo(t)
	out, code := captureStdout(t, func() int {
		return check(dir, []string{"--no-compile"})
	})
	if code != 0 || !strings.Contains(out, "This is NOT a commit pass") {
		t.Fatalf("clean staged tree: exit %d\n%s", code, out)
	}
	bad := filepath.Join(t.TempDir(), "missing", "r.txt")
	out, code = captureStdout(t, func() int {
		return check(dir, []string{"--no-compile", "--report", bad})
	})
	if code == 0 || code == 64 {
		t.Errorf("report into a missing folder: exit %d\n%s", code, out)
	}
	hooks, err := os.ReadFile(filepath.Join(dir, "lefthook.yml"))
	if err != nil {
		t.Fatal(err)
	}
	stageScope(t, dir, "lefthook.yml", string(hooks)+"# x\n")
	expectStagedRefusal(t, dir, "lefthook.yml")
	stageScope(t, dir, "lefthook.yml", string(hooks))
	stageScope(t, dir, "internal/gate/x.go", "package gate\n")
	expectStagedRefusal(t, dir, "internal/gate/x.go")
}

// expectStagedRefusal runs the staged no-compile check and wants exit
// 1, the path named in a fork refusal, and a known changed-path list.
func expectStagedRefusal(t *testing.T, dir, path string) {
	t.Helper()
	out, code := captureStdout(t, func() int {
		return check(dir, []string{"--no-compile"})
	})
	if code != 1 {
		t.Errorf("%s: exit %d, want 1\n%s", path, code, out)
	}
	want := path + ": a fork may never change gate files"
	if !strings.Contains(out, want) {
		t.Errorf("%s not refused by name:\n%s", path, out)
	}
	if strings.Contains(out, "list of changed paths is unknown") {
		t.Errorf("%s: changed paths lost in staged mode:\n%s",
			path, out)
	}
}
