// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"reflect"
	"testing"
)

// The round 9 unit tests of the old shell word reader (decodeANSI,
// the bracket scanner, heredoc lines, and the word helpers) were
// dropped with that reader under the pinned-run design (REQ-00-104).
// These tests cover the small helpers of the flag-name rule that
// replaced it, and the flag splitting the TOML reader still uses.

// TC-115, E-41: only a line that clears variables may name one.
func TestRound9OnlyClears(t *testing.T) {
	cases := map[string]bool{
		"GOFLAGS=":                      true,
		"  RUSTFLAGS=  ":                true,
		"export GOFLAGS=":               true,
		"export\tRUSTFLAGS=":            true,
		"unset RUSTFLAGS":               true,
		"unset RUSTFLAGS RUSTC GOFLAGS": true,
		"unset":                         false,
		"unset -v RUSTFLAGS":            false,
		"unset RUSTFLAGS;":              false,
		"export GOFLAGS=x":              false,
		"export A= B=":                  false,
		"GOFLAGS=x":                     false,
		"GOFLAGS= go test":              false,
		"export 1A=":                    false,
		"export =":                      false,
		"declare GOFLAGS=":              false,
		"":                              false,
	}
	for line, want := range cases {
		if got := onlyClears(line); got != want {
			t.Errorf("onlyClears(%q) = %v, want %v", line, got, want)
		}
	}
}

// TC-115, E-41: the word rustc counts only when it is set.
func TestRound9SetsRustc(t *testing.T) {
	cases := map[string]bool{
		"rustc=x": true, "rustc+=x": true, " rustc =x": true,
		"rustc: x": true, "env: {rustc: x}": true,
		"my_rustc=x": false, "rustc_x=1": false, "rustc": false,
		"rustc::lint": false, "cargo rustc -- -d x": false,
		"xrustc=1 rustc=2": true, "a rustc": false, "": false,
		"rustc2=x": false,
	}
	for s, want := range cases {
		if got := setsName(s, "rustc"); got != want {
			t.Errorf("setsName(%q) = %v, want %v", s, got, want)
		}
	}
}

// TC-115, E-41: plain names and the line finder.
func TestRound9PlainNames(t *testing.T) {
	names := map[string]bool{
		"A": true, "_a9": true, "a_B": true, "": false, "9a": false,
		"a-b": false, "a.b": false, "a$": false,
	}
	for s, want := range names {
		if got := isPlainName(s); got != want {
			t.Errorf("isPlainName(%q) = %v, want %v", s, got, want)
		}
	}
	lines := map[string]int{
		"":                           0,
		"echo hi\n":                  0,
		"a\nb\nRUSTFLAGS=-Aw":        3,
		"export GOFLAGS=\nGOFLAGS=x": 2,
		"\n\n# goflags\n":            3,
	}
	for src, want := range lines {
		if got := flagNameFinding(src); got != want {
			t.Errorf("flagNameFinding(%q) = %d, want %d", src, got,
				want)
		}
	}
}

// TC-115, E-60: flag value splitting and the banned flag tokens.
func TestRound9FlagTokens(t *testing.T) {
	cases := map[string][]string{
		"-D a,-A b":       {"-D", "a", "-A", "b"},
		"[\"-D\",'x']":    {"-D", "x"},
		"-D\x1f-Ab":       {"-D", "-Ab"},
		"{ a = \"-Ab\" }": {"a", "-Ab"},
		"-D\r\n-Ab\t-W":   {"-D", "-Ab", "-W"},
		"é -A":            {"é", "-A"},
		"":                {},
	}
	for s, want := range cases {
		if got := flagTokens(s); len(got) != len(want) ||
			(len(want) > 0 && !reflect.DeepEqual(got, want)) {
			t.Errorf("flagTokens(%q) = %q, want %q", s, got, want)
		}
	}
	banned := map[string]string{
		"-D warnings":           "",
		"-Awarnings":            "-Awarnings",
		"--allow=x":             "--allow",
		"--cap-lints allow":     "--cap-lints",
		"@args":                 "@args",
		"-Zcrate-attr=allow(x)": "-Zcrate-attr",
		"-Zfoo":                 "",
	}
	for s, want := range banned {
		if got := bannedFlag(s); got != want {
			t.Errorf("bannedFlag(%q) = %q, want %q", s, got, want)
		}
	}
	skips := map[string]bool{
		"--skip": true, "-skip": true, "--skip=x": true,
		"-skip=x": true, "--skipped": false, "skip": false,
	}
	for s, want := range skips {
		if got := isSkipToken(s); got != want {
			t.Errorf("isSkipToken(%q) = %v, want %v", s, got, want)
		}
	}
	if !isBannedEnvName("GOFLAGS") || !isBannedEnvName("Rustc") ||
		isBannedEnvName("PATH") {
		t.Error("isBannedEnvName is wrong")
	}
}
