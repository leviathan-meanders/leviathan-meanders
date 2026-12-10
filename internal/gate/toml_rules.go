// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"strings"
)

// These TOML rules sit beside the lint rules in lints.go. They refuse
// flags that silence lints or skip tests, keys that switch tests off,
// and keys that swap the Rust compiler for a wrapper.
//
// Example: `[lib] test = false` quietly stops `cargo test` from running
// the library tests, so the gate refuses it like `#[ignore]`.

// flagValueFinding checks the raw text of a rustflags, rustdocflags,
// or alias value: banned lint flags, nightly -Z flags, and a test
// filter that skips tests. The filter rule runs on every flags value,
// so rustdocflags = ["--test-args=--skip=x"] is refused too.
func flagValueFinding(p *tomlPath, value string) string {
	if tok := bannedFlag(value); tok != "" {
		return fmt.Sprintf("suppression %q is banned", tok)
	}
	for _, tok := range flagTokens(value) {
		if strings.HasPrefix(tok, "-Z") {
			return "nightly -Z flags are not allowed in rustflags"
		}
		if isSkipToken(tok) {
			return fmt.Sprintf("test filter %q is banned", tok)
		}
	}
	return ""
}

// testSwitchKeys turn a target's tests off when set to false.
// harness is not here: it has its own rule (harnessFinding).
var testSwitchKeys = map[string]bool{
	"test": true, "doctest": true, "autotests": true,
}

// harnessMsg is the finding for harness = false outside [[bench]].
const harnessMsg = "switching the test harness off is not allowed"

// harnessFinding refuses a harness key set to anything but true,
// unless it sits under a [[bench]] target: criterion benchmarks need
// harness = false. On [lib], [[test]], [[bin]], or [[example]] it
// drops every #[test] function, so the run passes with no tests.
func harnessFinding(p *tomlPath, lf tomlLeaf) string {
	if p.last() != "harness" || p.lower(0) == "bench" {
		return ""
	}
	if lf.isString || lf.text != "true" {
		return harnessMsg
	}
	return ""
}

// wrapperKeys are Cargo config keys that replace or wrap rustc.
var wrapperKeys = map[string]bool{
	"build.rustc":                   true,
	"build.rustc-wrapper":           true,
	"build.rustc-workspace-wrapper": true,
}

// runnerMsg is the finding for a key that swaps the program that runs
// the tests or the doctests: target.<any>.runner or build.rustdoc.
// Example: runner = "true" makes every test binary "pass" unrun.
const runnerMsg = "a test or lint runner swap is not allowed"

// buildScriptMsg is the finding for a build script with another name.
// Only a file named build.rs is an owner-pinned kind, so
// build = "src/gen.rs" would run an unpinned build script.
var buildScriptMsg = cat("a build script must be named build.rs so the ",
	"owner pins it")

// buildScriptOK reports a package.build value Cargo may use: the
// string "build.rs", or a boolean (true finds build.rs, false turns
// the build script off).
func buildScriptOK(lf tomlLeaf) bool {
	if lf.isString {
		return lf.text == "build.rs"
	}
	return lf.text == "true" || lf.text == "false"
}

// maxWrapperKey is longer than every wrapperKeys key.
const maxWrapperKey = 64

// keyRuleFinding refuses a test switch set to anything but true, a
// rustc wrapper key, a test or lint runner swap, a top-level include,
// a build script not named build.rs,
// and a banned name under [env].
func keyRuleFinding(p *tomlPath, lf tomlLeaf) string {
	n := len(p.parts)
	if n == 0 {
		return ""
	}
	joined := p.joinedLower(maxWrapperKey)
	if wrapperKeys[joined] {
		return "a rustc wrapper is not allowed"
	}
	first := p.lower(0)
	if joined == "build.rustdoc" ||
		(first == "target" && n >= 3 && p.lower(2) == "runner") {
		return runnerMsg
	}
	if n == 1 && first == "include" {
		return "a Cargo config include is not allowed"
	}
	if joined == "package.build" && !buildScriptOK(lf) {
		return buildScriptMsg
	}
	if first == "env" && n >= 2 && isBannedEnvName(p.lower(1)) {
		return fmt.Sprintf("setting %s in [env] is not allowed",
			p.parts[1])
	}
	if first == "env" || first == "features" || p.isAlias() {
		return ""
	}
	if msg := harnessFinding(p, lf); msg != "" {
		return msg
	}
	if testSwitchKeys[p.last()] && !lf.isString && lf.text != "true" &&
		!(p.fuzz && first == "bin") {
		return "switching tests off is not allowed"
	}
	return ""
}

// isFuzzManifest reports the manifest of a cargo-fuzz crate: its path
// is fuzz/Cargo.toml or ends in /fuzz/Cargo.toml, and it sets
// [package.metadata] cargo-fuzz = true. Only there may a [[bin]]
// fuzz target say test = false, as cargo fuzz init writes it.
func isFuzzManifest(path string, stmts []tomlStatement) bool {
	if path != "fuzz/Cargo.toml" &&
		!strings.HasSuffix(path, "/fuzz/Cargo.toml") {
		return false
	}
	inMeta := false
	for _, st := range stmts {
		if name, ok := tomlHeader(st.text); ok {
			inMeta = len(name) == 2 && name[0] == "package" &&
				name[1] == "metadata"
			continue
		}
		eq := indexOutsideQuotes(st.text, '=')
		if inMeta && eq >= 0 &&
			strings.TrimSpace(st.text[:eq]) == "cargo-fuzz" &&
			strings.TrimSpace(st.text[eq+1:]) == "true" {
			return true
		}
	}
	return false
}

// riskyValue reports whether an unreadable value must be refused.
func riskyValue(p *tomlPath, value string) bool {
	return p.lintRest() >= 0 || p.isFlagKey() || p.risky > 0 ||
		hasRiskyWord(strings.ToLower(value))
}
