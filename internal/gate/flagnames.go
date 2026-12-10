// SPDX-License-Identifier: Apache-2.0
package gate

import "strings"

// This file holds the simple flag-name rule for shell scripts, Git
// hooks, and YAML files such as workflows. It is defence in depth.
// The real authority is the owner-pinned official run: every script
// and workflow is approved by hash (CheckGatePins), and the official
// run clears inherited tool settings before it runs Go or Rust tools.
//
// The rule is a plain linear line scan. It does not read shell words
// or YAML values. A line that names a Rust or Go flag variable is
// refused unless it only clears it.
//
// Example: `export GOFLAGS=` passes. `GOFLAGS=-skip=x go test` fails,
// and so does a comment that names RUSTFLAGS.

// flagNameWords are the lower-case texts that name a tool-settings
// variable anywhere in a line.
var flagNameWords = []string{
	"rustflags", "rustdocflags", "goflags", "cargo_alias_",
	"rustc_wrapper", "rustc_workspace_wrapper", "rustc_bootstrap",
	"cargo_build_rustc",
}

// flagNameMsg and flagNameFix are the finding for a refused line.
var (
	flagNameMsg = cat("Rust and Go flag variables may only be cleared ",
		"in scripts and workflows")
	flagNameFix = cat("only clear it (export NAME= or unset NAME); ",
		"the pinned official run sets the flags")
)

// flagNameFinding returns the 1-based line of the first line that
// names a flag variable without only clearing it, or 0.
func flagNameFinding(src string) int {
	for n, line := range strings.Split(src, "\n") {
		if lineNamesFlag(line) {
			return n + 1
		}
	}
	return 0
}

// lineNamesFlag reports one line that names a flag variable and does
// not only clear it.
func lineNamesFlag(line string) bool {
	lower := strings.ToLower(line)
	named := setsName(lower, "rustc") || setsName(lower, "rustdoc") ||
		namesBannedEnv(lower)
	for _, w := range flagNameWords {
		if named {
			break
		}
		named = strings.Contains(lower, w)
	}
	return named && !onlyClears(line)
}

// namesBannedEnv reports a line with a whole name that must never be
// set, as isBannedEnvName lists it: GOFLAGS, CLIPPY_ARGS,
// CLIPPY_CONF_DIR, CARGO_BUILD_RUSTDOC, CARGO_TARGET_<triple>_RUNNER,
// and the rustc wrappers. The bare words rustc and rustdoc count only
// when set (setsName), so `rustc --version` passes.
func namesBannedEnv(lower string) bool {
	// A rune that does not fit one byte ends a name, so byte(r)
	// cannot fold it onto an ASCII letter.
	notName := func(r rune) bool {
		return r != rune(byte(r)) || !isNameByte(byte(r))
	}
	for _, tok := range strings.FieldsFunc(lower, notName) {
		if tok != "rustc" && tok != "rustdoc" && isBannedEnvName(tok) {
			return true
		}
	}
	return false
}

// setsName reports the word name used as a variable: followed by =,
// +=, or a YAML key colon, after optional blanks. A longer name such
// as my_rustc or rustc_x is not the word.
func setsName(lower, name string) bool {
	// Each pass moves from past one match, so len(lower) passes are
	// enough; the bound stops a slip from looping forever.
	from := 0
	for range len(lower) {
		j := strings.Index(lower[from:], name)
		if j < 0 {
			return false
		}
		at := from + j
		end := at + len(name)
		from = end
		if at > 0 && isNameByte(lower[at-1]) {
			continue
		}
		if end < len(lower) && isNameByte(lower[end]) {
			continue
		}
		rest := strings.TrimLeft(lower[end:], " \t")
		if strings.HasPrefix(rest, "=") ||
			strings.HasPrefix(rest, "+=") ||
			(strings.HasPrefix(rest, ":") &&
				!strings.HasPrefix(rest, "::")) {
			return true
		}
	}
	return false
}

// onlyClears reports a line that only clears variables: `NAME=` on
// its own, `export NAME=`, or `unset NAME...`.
func onlyClears(line string) bool {
	f := strings.Fields(line)
	switch {
	case len(f) == 1:
		return isClearWord(f[0])
	case len(f) == 2 && f[0] == "export":
		return isClearWord(f[1])
	case len(f) >= 2 && f[0] == "unset":
		for _, name := range f[1:] {
			if !isPlainName(name) {
				return false
			}
		}
		return true
	}
	return false
}

// isClearWord reports NAME= with an empty value.
func isClearWord(w string) bool {
	name, ok := strings.CutSuffix(w, "=")
	return ok && isPlainName(name)
}

// isPlainName reports a shell variable name: letters, digits, and
// underscores, not starting with a digit.
func isPlainName(s string) bool {
	if s == "" || (s[0] >= '0' && s[0] <= '9') {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isNameByte(s[i]) {
			return false
		}
	}
	return true
}

// isNameByte reports a byte that may appear in a variable name.
func isNameByte(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}
