// SPDX-License-Identifier: Apache-2.0
package gate

import "strings"

// This file holds the flag rules that the TOML reader uses. A flag
// that silences or caps Rust lints, or a test filter that skips tests,
// is refused. TOML strings never hold a backslash (tomlStatements
// refuses it first), so a flags value is split on plain separators.
//
// Example: rustflags = ["-D", "warnings"] passes, and
// rustflags = ["-A", "warnings"] fails.

// isFlagsName reports a variable that Cargo or rustc reads as flags:
// any name ending in RUSTFLAGS or RUSTDOCFLAGS (CARGO_ENCODED_,
// CARGO_BUILD_, CARGO_TARGET_*_, CARGO_PROFILE_*_, and so on), or a
// Cargo alias CARGO_ALIAS_<name>. Case is ignored.
func isFlagsName(name string) bool {
	n := strings.ToLower(name)
	return strings.HasSuffix(n, "rustflags") ||
		strings.HasSuffix(n, "rustdocflags") ||
		strings.HasPrefix(n, "cargo_alias_")
}

// bannedEnvNames swap or unlock the Rust compiler, swap rustdoc,
// replace the lint arguments clippy gets, or pass hidden flags to the
// Go tools.
var bannedEnvNames = map[string]bool{
	"rustc_wrapper": true, "rustc_workspace_wrapper": true,
	"rustc": true, "rustc_bootstrap": true, "cargo_build_rustc": true,
	"cargo_build_rustc_wrapper":           true,
	"cargo_build_rustc_workspace_wrapper": true,
	"goflags":                             true,
	"rustdoc":                             true,
	"cargo_build_rustdoc":                 true,
	"clippy_args":                         true,
	"clippy_conf_dir":                     true,
}

// isBannedEnvName reports a variable that must never be set, including
// a test runner swap CARGO_TARGET_<triple>_RUNNER.
func isBannedEnvName(name string) bool {
	n := strings.ToLower(name)
	return bannedEnvNames[n] || (strings.HasPrefix(n, "cargo_target_") &&
		strings.HasSuffix(n, "_runner"))
}

// flagSplit holds the bytes that split a flags value into tokens:
// blanks, quotes, brackets, braces, commas, =, and the 0x1F byte of
// CARGO_ENCODED_RUSTFLAGS.
const flagSplit = " \t\r\n\"'[]{},=\x1f"

// flagTokens splits a flags value on the flagSplit bytes.
func flagTokens(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r < 0x80 && strings.ContainsRune(flagSplit, r)
	})
}

// bannedFlag returns the first flag in s that silences or caps lints,
// or reads flags from a file: -A..., --allow, --force-warn,
// --cap-lints..., @file, or -Z...crate-attr.... It returns "" when
// there is none. --force-warn is banned because a force-warn lint
// stays a warning even under -D warnings and #![forbid].
func bannedFlag(s string) string {
	for _, t := range flagTokens(s) {
		if isBannedFlagToken(t) {
			return t
		}
	}
	return ""
}

// isBannedFlagToken reports one banned flag token.
func isBannedFlagToken(t string) bool {
	return strings.HasPrefix(t, "-A") || t == "--allow" ||
		strings.HasPrefix(t, "--allow=") ||
		t == "--force-warn" || strings.HasPrefix(t, "--force-warn=") ||
		strings.HasPrefix(t, "--cap-lints") ||
		strings.HasPrefix(t, "@") ||
		(strings.HasPrefix(t, "-Z") &&
			strings.Contains(t, "crate-attr"))
}

// isSkipToken reports a test filter that skips tests, or a flag that
// passes a filter to the doctest runner (rustdoc --test-args) or
// builds tests without running them (--no-run).
func isSkipToken(t string) bool {
	return t == "--skip" || t == "-skip" ||
		strings.HasPrefix(t, "--skip=") ||
		strings.HasPrefix(t, "-skip=") ||
		strings.HasPrefix(t, "--test-args") || t == "--no-run"
}
