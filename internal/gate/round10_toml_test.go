// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// fuzzInit is the manifest that cargo fuzz init writes.
const fuzzInit = `[package]
name = "demo-fuzz"
version = "0.0.0"
publish = false
edition = "2021"

[package.metadata]
cargo-fuzz = true

[dependencies]
libfuzzer-sys = "0.4"

[dependencies.demo]
path = ".."

[[bin]]
name = "fuzz_target_1"
path = "fuzz_targets/fuzz_target_1.rs"
test = false
doc = false
bench = false
`

// TC-115 round 10 (E-52): the TOML reader walks into arrays, so each
// inline table inside an array is checked at its key path.
func TestRound10TOMLArrays(t *testing.T) {
	const off = "switching tests off"
	runRound9(t, []round9Case{
		{"Cargo.toml", "bin = [{ name = \"c\", path = \"src/main.rs\"," +
			" test = false, doctest = false }]\n", off},
		{"Cargo.toml", "example = [{ name = \"a\" }, { doctest = 0 }]\n",
			off},
		{"Cargo.toml", "lints = [{ rust = { dead_code = \"allow\" } }]\n",
			"Cargo lint"},
		{"Cargo.toml", "env = [{ RUSTC_WRAPPER = \"x\" }]\n", "[env]"},
		{"Cargo.toml", "x = [{ rustflags = [\"-A\", \"warnings\"] }]\n",
			"suppression"},
		{"Cargo.toml", "x = [[{ test = false }]]\n", off},
		{"Cargo.toml", "x = { a = [ { test = false } ] }\n", off},
		{"Cargo.toml", "deny = [{ name = \"x\", reason = \"y\" }]\n", ""},
		{"Cargo.toml", "x = [1, 2, [3, 4], ]\ny = []\nz = [{}]\n", ""},
		{"Cargo.toml", "x = [\n  { a = 1 },\n  { b = \"]\" },\n]\n", ""},
		{"Cargo.toml", "[package]\ninclude = [\"src/**\"]\n", ""},
		{"Cargo.toml", "[[test]]\nname = \"t\"\n" +
			"required-features = [\"never\"]\n", ""},
	})
	q := pathOf("x")
	if f := tomlValueFinding(q, "[{ a = [ { b = 1 } ] }, 2]"); f != "" ||
		len(q.parts) != 1 {
		t.Fatalf("the path must be put back: %q %v", f, q.parts)
	}
	for _, bad := range []string{"[{ a = 1 }}", "{ a = 1 ]", "[1 2]",
		"[,]", "]", "[1,"} {
		w := leafWalker{src: bad, path: pathOf("x"),
			onLeaf: func(tomlLeaf) string { return "" }}
		if w.walk() {
			t.Errorf("%q must not be read", bad)
		}
	}
}

// TC-115 round 10 (E-53): a test or lint runner swap is refused.
func TestRound10RunnerSwap(t *testing.T) {
	const swap = "runner swap"
	runRound9(t, []round9Case{
		{".cargo/config.toml", "[target.'cfg(all())']\n" +
			"runner = \"true\"\n", swap},
		{".cargo/config.toml", "[target.x86_64-unknown-linux-gnu]\n" +
			"runner = [\"a\", \"b\"]\n", swap},
		{".cargo/config.toml", "[target]\n\"x\".runner = \"t\"\n", swap},
		{".cargo/config.toml", "[build]\nrustdoc = \"true\"\n", swap},
		{".cargo/config.toml", "build = { rustdoc = \"x\" }\n", swap},
		{".cargo/config.toml", "[env]\nCLIPPY_ARGS = { value = " +
			"\"-Dwarnings\", force = true }\n", "[env]"},
		{".cargo/config.toml", "[env]\nCLIPPY_CONF_DIR = \"x\"\n",
			"[env]"},
		{".cargo/config.toml", "[env]\nRUSTDOC = \"x\"\n", "[env]"},
		{".cargo/config.toml", "[env]\n" +
			"CARGO_TARGET_X86_64_UNKNOWN_LINUX_GNU_RUNNER = \"t\"\n",
			"[env]"},
		{".cargo/config.toml", "include = [\"other.cfg\"]\n",
			"include"},
		{".cargo/config.toml", "[target.x86_64-pc-windows-msvc]\n" +
			"linker = \"x\"\n", ""},
		{".cargo/config.toml", "[env]\nCARGO_TARGET_DIR = \"x\"\n", ""},
	})
	if isBannedEnvName("CARGO_TARGET_DIR") ||
		!isBannedEnvName("cargo_target_x_runner") {
		t.Error("isBannedEnvName runner rule is wrong")
	}
}

// TC-115 round 10 (E-54): only a cargo-fuzz manifest may switch a
// [[bin]] fuzz target's tests off.
func TestRound10FuzzManifest(t *testing.T) {
	const off = "switching tests off"
	noMeta := "[[bin]]\nname = \"a\"\ntest = false\n"
	lib := fuzzInit + "\n[lib]\ntest = false\n"
	inline := "[package]\nmetadata = { cargo-fuzz = true }\n" + noMeta
	runRound9(t, []round9Case{
		{"fuzz/Cargo.toml", fuzzInit, ""},
		{"engine_rust/parse/fuzz/Cargo.toml", fuzzInit, ""},
		{"Cargo.toml", fuzzInit, off},
		{"xfuzz/Cargo.toml", fuzzInit, off},
		{"fuzz/Cargo.toml.bak", fuzzInit, ""},
		{"fuzz/Cargo.toml", noMeta, off},
		{"fuzz/Cargo.toml", lib, off},
		{"fuzz/Cargo.toml", inline, off},
		{"fuzz/Cargo.toml", "[package.metadata]\ncargo-fuzz = false\n" +
			noMeta, off},
	})
}
