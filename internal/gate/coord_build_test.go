// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// unlockBoard makes the read-only board program in main writable
// again, so the test's temporary folder can be removed.
func unlockBoard(t *testing.T, main string) {
	t.Helper()
	p := filepath.Join(main, ".cache", "bin", boardName("lm-coord"))
	err := os.Chmod(p, 0o755)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Errorf("unlock %s: %v", p, err)
	}
}

// buildStep runs coord-clone.sh --build and checks the exit code, the
// running count of go builds, and that the program stays read-only.
func buildStep(t *testing.T, main string, env []string, log,
	step string, wantCalls int) {
	t.Helper()
	out, code := runCoordClone(t, main, env, "--build")
	if code != 0 || !strings.Contains(out, "COORD-CLONE OK: board") {
		t.Fatalf("%s: exit %d: %s", step, code, out)
	}
	if got := len(goStubCalls(t, log)); got != wantCalls {
		t.Errorf("%s: %d go builds, want %d", step, got, wantCalls)
	}
	checkReadOnly(t, main)
}

// setMtime updates a file's access and modification times for tests.
func setMtime(t *testing.T, path string, when time.Time) {
	t.Helper()
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

// coord-clone.sh --build builds a missing board program, leaves a
// current one alone, rebuilds one older than its sources, makes no
// clone, and refuses an extra argument (TC-239).
func TestCoordCloneBuildMode(t *testing.T) {
	base, main := cloneOrigin(t)
	env, log := goStubEnv(t)
	buildStep(t, main, env, log, "missing", 1)
	buildStep(t, main, env, log, "current", 1)
	later := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	src := filepath.Join(main, "internal", "coord", "board.go")
	setMtime(t, src, later)
	buildStep(t, main, env, log, "source newer", 2)
	setMtime(t, src, past)
	gateSrc := filepath.Join(main, "internal", "gate", "a.go")
	setMtime(t, gateSrc, later)
	buildStep(t, main, env, log, "gate source newer", 3)
	setMtime(t, gateSrc, past)
	writeAt(t, main, "go.mod", "module x\n")
	writeAt(t, main, "go.sum", "")
	runGit(t, main, "add", "go.mod", "go.sum")
	runGit(t, main, "-c", "user.name=t", "-c",
		"user.email=t@example.invalid", "commit", "-q", "-m", "mod")
	goMod := filepath.Join(main, "go.mod")
	goSum := filepath.Join(main, "go.sum")
	setMtime(t, goMod, past)
	setMtime(t, goSum, past)
	buildStep(t, main, env, log, "mod current", 3)
	setMtime(t, goMod, later.Add(time.Minute))
	buildStep(t, main, env, log, "go.mod newer", 4)
	setMtime(t, goMod, past)
	setMtime(t, goSum, later.Add(2*time.Minute))
	buildStep(t, main, env, log, "go.sum newer", 5)
	setMtime(t, goSum, past)
	unlockBoard(t, main)
	bin := filepath.Join(main, ".cache", "bin", boardName("lm-coord"))
	if err := os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	buildStep(t, main, env, log, "deleted", 6)
	left, err := filepath.Glob(filepath.Join(base,
		"leviathan-meanders-*"))
	if err != nil || len(left) != 0 {
		t.Errorf("--build made a clone: %v %v", left, err)
	}
	out, code := runCoordClone(t, main, env, "--build", "codex")
	if code != 1 || !strings.Contains(out,
		"usage: coord-clone.sh --build") {
		t.Errorf("--build with an agent: exit %d: %s", code, out)
	}
}

// A board program that cannot be replaced (Windows keeps a running
// program locked) fails with a plain fix and leaves no temporary file.
func TestCoordCloneBuildMoveFails(t *testing.T) {
	_, main := cloneOrigin(t)
	env, _ := goStubEnv(t)
	stubs := t.TempDir()
	mv := filepath.Join(stubs, "mv")
	writeFile(t, mv, "#!/bin/bash\necho stub mv refused >&2\nexit 1\n")
	if err := os.Chmod(mv, 0o755); err != nil {
		t.Fatal(err)
	}
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			env[i] = "PATH=" + stubs + string(filepath.ListSeparator) +
				strings.TrimPrefix(kv, "PATH=")
		}
	}
	out, code := runCoordClone(t, main, env, "--build")
	if code != 1 || !strings.Contains(out,
		"close the agent tools that use lm-coord") {
		t.Errorf("exit %d: %s", code, out)
	}
	assertNoGlobMatches(t, "mv fail",
		filepath.Join(main, ".cache", "bin"), "lm-coord-new*")
}

// coord-clone.sh builds the board only from committed source: a
// changed or new file under internal/coord, internal/gate, or
// cmd/lm-coord, or a new go.mod or go.sum, is refused before any go
// build; a change elsewhere does not block the build.
func TestCoordCloneBuildDirty(t *testing.T) {
	cases := []struct {
		name, path, body string
		refused          bool
	}{
		{"changed source", "internal/coord/board.go",
			"package coord\n\n// edit\n", true},
		{"changed gate source", "internal/gate/a.go",
			"package gate\n\n// edit\n", true},
		{"new gate source", "internal/gate/b.go",
			"package gate\n", true},
		{"new source", "cmd/lm-coord/x.go", "package main\n", true},
		{"new go.mod", "go.mod", "module x\n", true},
		{"new go.sum", "go.sum", "", true},
		{"other path", "docs/notes.md", "notes\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, main := cloneOrigin(t)
			env, log := goStubEnv(t)
			writeAt(t, main, tc.path, tc.body)
			out, code := runCoordClone(t, main, env, "--build")
			if !tc.refused {
				if code != 0 || len(goStubCalls(t, log)) != 1 {
					t.Fatalf("exit %d: %s", code, out)
				}
				return
			}
			want := "COORD-CLONE FAIL: the board sources have " +
				"uncommitted changes"
			if code != 1 || !strings.Contains(out, want) ||
				!strings.Contains(out, "commit them (or move them "+
					"aside), then run coord-clone.sh --build") {
				t.Fatalf("exit %d: %s", code, out)
			}
			if n := len(goStubCalls(t, log)); n != 0 {
				t.Errorf("%d go builds ran on dirty sources", n)
			}
		})
	}
}
