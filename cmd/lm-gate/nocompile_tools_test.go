// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// toolsChildEnv carries the TC-152 call into a fresh test process.
const toolsChildEnv = "LM_GATE_NOCOMPILE_TOOLS_CHILD"

// buildTools are the programs no-compile must never start.
var buildTools = []string{"go", "cargo", "rustc", "lake", "pnpm",
	"nvcc", "clang-tidy", "lefthook"}

// writeToolShims puts a stand-in for each build tool first on PATH.
// Each stand-in writes a marker file if it is ever started.
func writeToolShims(t *testing.T, bin, marks string) {
	t.Helper()
	for _, name := range buildTools {
		body := "#!/bin/sh\necho ran > \"" +
			filepath.ToSlash(filepath.Join(marks, name)) + "\"\n"
		p := filepath.Join(bin, name)
		if err := os.WriteFile(p, []byte(body), 0o700); err != nil {
			t.Fatal(err)
		}
		if runtime.GOOS == "windows" {
			cmd := "@echo ran> \"" + filepath.Join(marks, name) +
				"\"\r\n"
			if err := os.WriteFile(p+".cmd", []byte(cmd),
				0o700); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// TC-152: a candidate with a build.rs and a Go init() that would write
// a sentinel is checked with --no-compile, once from a bare scratch
// repo (--git-dir) and once from the staged index (the same files
// staged with git add). The checks run, and no build tool, build
// script, or init function ever runs: no marker and no sentinel
// appear. Each call runs in its own child process.
func TestCheckNoCompileRunsNoTool(t *testing.T) {
	if call := os.Getenv(toolsChildEnv); call != "" {
		runNoCompileChild(t, strings.Split(call, "\n"))
		return
	}
	dir, base := newScopeRepo(t)
	sentinel := filepath.ToSlash(filepath.Join(t.TempDir(), "pwned"))
	buildRS := "fn main() { std::fs::write(\"" + sentinel +
		"\", b\"x\").ok(); }\n"
	initGo := "package main\n\nimport \"os\"\n\nfunc init() {\n" +
		"\t_ = os.WriteFile(\"" + sentinel + "\", nil, 0o600)\n}\n\n" +
		"func main() {}\n"
	commitScope(t, dir, "engine_rust/x/build.rs", buildRS, "build script")
	commitScope(t, dir, "tools/evil/main.go", initGo, "init sentinel")
	head := scopeHead(t, dir)
	bare := filepath.Join(dir, ".cache", "untrusted", "t.git")
	if err := os.MkdirAll(filepath.Dir(bare), 0o700); err != nil {
		t.Fatal(err)
	}
	gitScope(t, dir, "init", "-q", "--bare", "--template=", bare)
	gitScope(t, bare, "fetch", "-q", dir, "HEAD:refs/heads/main")
	bin, marks := t.TempDir(), t.TempDir()
	writeToolShims(t, bin, marks)
	path := "PATH=" + bin + string(os.PathListSeparator) +
		os.Getenv("PATH")
	rep := filepath.Join(t.TempDir(), "report.txt")
	runChild(t, "TestCheckNoCompileRunsNoTool", toolsChildEnv,
		[]string{dir, bare, base, head, rep}, path)
	assertNoToolRan(t, rep, marks, sentinel)
	writeScope(t, dir, "engine_rust/y/build.rs", buildRS)
	writeScope(t, dir, "tools/evil2/main.go", initGo)
	gitScope(t, dir, "add", "--", "engine_rust/y/build.rs",
		"tools/evil2/main.go")
	staged := filepath.Join(t.TempDir(), "staged.txt")
	runChild(t, "TestCheckNoCompileRunsNoTool", toolsChildEnv,
		[]string{dir, staged}, path)
	assertNoToolRan(t, staged, marks, sentinel)
}

// assertNoToolRan wants the report file, no tool marker, and no
// sentinel.
func assertNoToolRan(t *testing.T, rep, marks, sentinel string) {
	t.Helper()
	if _, err := os.Stat(rep); err != nil {
		t.Fatalf("checks did not run: %v", err)
	}
	ents, err := os.ReadDir(marks)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		t.Errorf("no-compile started build tool %s", e.Name())
	}
	if _, err := os.Stat(filepath.FromSlash(sentinel)); err == nil {
		t.Error("a build script or init function ran")
	}
}
