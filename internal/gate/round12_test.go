// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TC-18, REQ-00-084: early-warning rules for Go test files. A build
// constraint, a platform name the official runs never use, and a
// TestMain that never calls Run hide tests with no skip event.
func TestRound12GoTestFileRules(t *testing.T) {
	const tm = "package a\n\nimport \"testing\"\n\n"
	runRound9(t, []round9Case{
		{"a_test.go", "//go:build never\n\npackage a\n", goBuildMsg},
		{"a_test.go", "// +build never\n\npackage a\n", goBuildMsg},
		{"a_test.go", "package a\n  //go:build x\n", goBuildMsg},
		{"a.go", "//go:build linux\n\npackage a\n", ""},
		{"a_test.go", "package a\n// see go:build docs\n", ""},
		{"a_plan9_test.go", "package a\n", goPlatformMsg},
		{"a_darwin_amd64_test.go", "package a\n", goPlatformMsg},
		{"a_linux_arm64_test.go", "package a\n", goPlatformMsg},
		{"a_windows_test.go", "package a\n", ""},
		{"a_linux_amd64_test.go", "package a\n", ""},
		{"a_amd64_test.go", "package a\n", ""},
		{"key_acl_test.go", "package a\n", ""},
		{"x_test.go", "package a\n", ""},
		{"a_test.go", tm + "func TestMain(m *testing.M) {}\n",
			goTestMainMsg},
		{"a_test.go", tm + "func TestMain(m *testing.M) {\n" +
			"\tos.Exit(0)\n}\n\nfunc f() { m.Run() }\n", goTestMainMsg},
		{"a_test.go", tm + "func TestMain(_ *testing.M) {\n" +
			"\t_.Run()\n}\n", goTestMainMsg},
		{"a_test.go", tm + "func TestMain(t testing.M) {\n}\n",
			goTestMainMsg},
		{"a_test.go", tm + "func TestMain(m *testing.M) {\n" +
			"\tos.Exit(m.Run())\n}\n", ""},
		{"a_test.go", tm + "func TestMain(mm *testing.M) {\n" +
			"\tcode := mm.Run()\n\tos.Exit(code)\n}\n", ""},
		{"a_test.go", tm + "func TestMain(m *testing.M) {\n" +
			"\tos.Exit(m.Run())", ""},
	})
}

// TC-18: the test files of this package use platform file names, not
// build constraints.
func TestRound12NoBuildTagsHere(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test files: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if line, msg, _ := goTestFileFinding(f, b); line > 0 {
			t.Errorf("%s:%d: %s", f, line, msg)
		}
	}
}

// TC-115, E-47: package.build may only name build.rs or be a boolean,
// so every build script is a pinned build.rs.
func TestRound12CargoBuildScript(t *testing.T) {
	runRound9(t, []round9Case{
		{"Cargo.toml", "[package]\nbuild = \"src/gen.rs\"\n",
			buildScriptMsg},
		{"Cargo.toml", "package = { build = \"x.rs\" }\n", buildScriptMsg},
		{"Cargo.toml", "[package]\nbuild = \"./build.rs\"\n",
			buildScriptMsg},
		{"Cargo.toml", "[package]\nbuild = [\"build.rs\"]\n",
			buildScriptMsg},
		{"Cargo.toml", "[package]\nbuild = \"build.rs\"\n", ""},
		{"Cargo.toml", "[package]\nbuild = false\n", ""},
		{"Cargo.toml", "[package]\nbuild = true\n", ""},
		{"Cargo.toml", "[package]\nname = \"build\"\n", ""},
	})
}

// TC-115, E-41, E-53: the line rule also refuses the test runner,
// rustdoc, and clippy swaps by name; reading or clearing them passes.
func TestRound12FlagNameSwaps(t *testing.T) {
	runRound9(t, []round9Case{
		{"a.sh", "CARGO_TARGET_X86_64_PC_WINDOWS_MSVC_RUNNER=true\n",
			r9Name},
		{"a.sh", "export cargo_target_x_runner=echo\n", r9Name},
		{"a.sh", "RUSTDOC=true cargo test\n", r9Name},
		{"a.yml", "env:\n  RUSTDOC: x\n", r9Name},
		{"a.sh", "export CARGO_BUILD_RUSTDOC=x\n", r9Name},
		{"a.sh", "CLIPPY_ARGS=-Aclippy::all cargo clippy\n", r9Name},
		{"scripts/hooks/pre-commit.sh",
			"CLIPPY_CONF_DIR=/tmp cargo clippy\n", r9Name},
		{"a.sh", "export CLIPPY_ARGS=\n", ""},
		{"a.sh", "unset CLIPPY_CONF_DIR CARGO_BUILD_RUSTDOC\n", ""},
		{"a.sh", "cargo doc  # builds rustdoc output\n", ""},
		{"a.sh", "rustdoc --version\n", ""},
		{"a.sh", "my_clippy_args=1\n", ""},
		{"a.sh", "cargo_target_dir=x\n", ""},
		{"a.sh", "cargo --locked test\n", ""},
		{"a.yml", "run: cargo --locked test\n", ""},
	})
}

// E-56: the odd whitespace set is written as escapes, and it holds
// exactly the six characters rustc accepts beyond ASCII blanks.
func TestRound12RustOddSpaceEscapes(t *testing.T) {
	want := string([]rune{0x0b, 0x85, 0x200e, 0x200f, 0x2028, 0x2029})
	if rustOddSpace != want {
		t.Fatalf("rustOddSpace = %q, want %q", rustOddSpace, want)
	}
	src, err := os.ReadFile("rust_view.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range want[1:] {
		if strings.ContainsRune(string(src), r) {
			t.Errorf("rust_view.go holds a raw %U; write an escape", r)
		}
	}
}

// TC-118, E-43: the cargo-deny alternate config names are pinned
// kinds, and pin-gate.sh pins them.
func TestRound12DenyConfigsPinned(t *testing.T) {
	names := []string{".deny.toml", "deny.exceptions.toml",
		".deny.exceptions.toml", "a/.Deny.toml",
		"engine_rust/deny.exceptions.toml", "b/.deny.exceptions.toml"}
	for _, p := range names {
		if !isOwnerPinned(p) || !needsOwnerPin(p, "100644") {
			t.Errorf("%s must be owner-pinned", p)
		}
	}
	if isOwnerPinned("deny.exceptions.toml.bak") {
		t.Error("a backup copy is not a pinned kind")
	}
	files := map[string]string{}
	for _, p := range names[1:] {
		files[p] = "x = 1\n"
	}
	files[".deny.toml"] = "x = 1\n"
	files["readme.md"] = "doc\n"
	dir, pol := pinRepo(t, files)
	if out, err := runPin(t, dir, "owner"); err != nil {
		t.Fatalf("pin failed: %v\n%s", err, out)
	}
	pins := readText(t, filepath.Join(pol, "gate-pins.txt"))
	for _, p := range []string{".deny.toml", "deny.exceptions.toml",
		".deny.exceptions.toml", "a/.Deny.toml",
		"engine_rust/deny.exceptions.toml", "b/.deny.exceptions.toml"} {
		if !strings.Contains(pins, "  "+p+"\n") {
			t.Errorf("%s is not pinned:\n%s", p, pins)
		}
	}
}

// TestRound12IntegrationTagAllowed covers TC-18: only the exact
// //go:build integration constraint passes.
func TestRound12IntegrationTagAllowed(t *testing.T) {
	ok := "//go:build integration\n\npackage x\n"
	if l, m, _ := goTestFileFinding("a_test.go", []byte(ok)); m != "" {
		t.Fatalf("integration tag refused at %d: %s", l, m)
	}
	for _, bad := range []string{
		"//go:build integration && never\n\npackage x\n",
		"//go:build never\n\npackage x\n",
		"//go:build integration\n//go:build never\npackage x\n",
	} {
		if _, m, _ := goTestFileFinding("a_test.go", []byte(bad)); m == "" {
			t.Fatalf("constraint passed: %q", bad)
		}
	}
}
