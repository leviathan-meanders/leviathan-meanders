// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// gitBash finds the native Bash. On Windows it is the Git Bash next
// to git, never the WSL launcher in System32 (ADR-0010).
func gitBash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		p, err := exec.LookPath("bash")
		if err != nil {
			t.Fatalf("bash is missing: %v", err)
		}
		return p
	}
	out, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		t.Fatalf("git is missing: %v", err)
	}
	dir := filepath.FromSlash(strings.TrimSpace(string(out)))
	p := filepath.Join(dir, "..", "..", "..", "usr", "bin", "bash.exe")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("Git Bash is missing: %v", err)
	}
	return p
}

func TestRustAndBuckFilesAllowed(t *testing.T) {
	paths := []string{
		"engine_rust/src/lib.rs", "engine_rust/Cargo.lock",
		"engine_rust/Cargo.toml", "BUCK", ".buckconfig",
		"build/defs.bzl", "engine_cuda/kernels/bm25.cu",
	}
	for _, p := range paths {
		r := &Report{}
		CheckName(Entry{Path: p}, r)
		if !r.OK() {
			t.Errorf("%s must be allowed: %+v", p, r.Findings)
		}
	}
	if !IsSource("engine_rust/src/lib.rs") {
		t.Error(".rs must get the source geometry rules")
	}
}

func TestCheckLangFolders(t *testing.T) {
	cases := []struct {
		path string
		fail bool
	}{
		{"engine_rust/src/lib.rs", false},
		{"engine_cuda/src/k.cu", false},
		{"engine_cuda/src/k.hpp", false},
		{"modules/x/y.rs", true},
		{"engine_cpp/bm25.cpp", true},
		{"engine_rust/src/x.cpp", true},
		{"ui/a.h", true},
	}
	for _, c := range cases {
		r := &Report{}
		CheckLangFolders(Entry{Path: c.path}, r)
		if c.fail == r.OK() {
			t.Errorf("%s: want fail=%v", c.path, c.fail)
		}
	}
	r := &Report{}
	CheckLangFolders(Entry{Path: "x.rs", Deleted: true}, r)
	if !r.OK() {
		t.Error("a deleted file must not fail")
	}
}

// TestWSLRefused covers TC-106: the gate and Tier 2 refuse WSL.
func TestWSLRefused(t *testing.T) {
	bash := gitBash(t)
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"scripts/gate.sh", "scripts/tier2.sh",
		"scripts/ci-check.sh"} {
		for _, v := range []string{"WSL_DISTRO_NAME", "WSL_INTEROP"} {
			cmd := exec.Command(bash, filepath.FromSlash(s))
			cmd.Dir = root
			cmd.Env = append(os.Environ(), v+"=test")
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("%s with %s must fail", s, v)
			}
			if !strings.Contains(string(out), "WSL is banned") {
				t.Fatalf("%s with %s: wrong reason: %s", s, v, out)
			}
		}
	}
}

func TestBuckFilesChecked(t *testing.T) {
	if !IsSource("BUCK") || !IsGeometry("BUCK") {
		t.Error("BUCK is Starlark source")
	}
	for _, p := range []string{".buckconfig", ".buckroot"} {
		if !IsGeometry(p) || !scanText(p) {
			t.Errorf("%s must get the config checks", p)
		}
	}
	if IsGeometry("engine_rust/Cargo.lock") {
		t.Error("Cargo.lock is generated; geometry does not apply")
	}
	long := "x = \"" + strings.Repeat("a", 80) + "\"\n"
	for _, p := range []string{"BUCK", ".buckconfig"} {
		r := &Report{}
		CheckGeometry(Entry{Path: p, Content: []byte(long)}, r)
		if r.OK() {
			t.Errorf("%s: an 85-character line must fail", p)
		}
	}
	r := &Report{}
	CheckLicense(Entry{Path: "BUCK", Content: []byte("x = 1\n")}, r)
	if r.OK() {
		t.Error("BUCK without an SPDX header must fail")
	}
}

func TestRustSuppressions(t *testing.T) {
	bad := []string{
		"#[allow(dead_code)]\nfn f() {}\n",
		"#![allow(clippy::all)]\n",
		"#[expect(unused)]\nfn f() {}\n",
		"#[test]\n#[ig" + "nore]\nfn t() {}\n",
		"#[cfg_attr(test, allow(dead_code))]\n",
		"#[cfg_attr(not(ci), ig" + "nore)]\nfn t() {}\n",
	}
	for _, s := range bad {
		r := &Report{}
		CheckSuppressions(Entry{Path: "engine_rust/src/a.rs",
			Content: []byte(s)}, r)
		if r.OK() {
			t.Errorf("must fail: %q", s)
		}
	}
	for _, s := range []string{
		"[lints.rust]\nunused = \"allow\"\n",
		"[lints.clippy]\nall = { level = \"allow\", priority = -1 }\n",
		"[build]\nrustflags = [\"-A\", \"warnings\"]\n",
		"[build]\nrustflags = [\"--cap-lints\", \"warn\"]\n",
	} {
		r := &Report{}
		CheckSuppressions(Entry{Path: "engine_rust/Cargo.toml",
			Content: []byte(s)}, r)
		if r.OK() {
			t.Errorf("must fail: %q", s)
		}
	}
	good := "fn allow_list() -> bool { true }\n"
	r := &Report{}
	CheckSuppressions(Entry{Path: "engine_rust/src/a.rs",
		Content: []byte(good)}, r)
	if !r.OK() {
		t.Errorf("a name containing allow must pass: %+v", r.Findings)
	}
}
