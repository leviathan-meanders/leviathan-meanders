// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// rustCase is one Rust source and the finding text it must give, or
// "" when it must pass.
type rustCase struct{ src, want string }

// runRustCases checks every case with rustFinding.
func runRustCases(t *testing.T, cases []rustCase) {
	t.Helper()
	for _, c := range cases {
		line, msg := rustFinding(c.src)
		if c.want == "" {
			if line != 0 {
				t.Errorf("%q must pass, got %d %q", c.src, line, msg)
			}
			continue
		}
		if line == 0 || !strings.Contains(msg, c.want) {
			t.Errorf("%q: got %d %q, want %q", c.src, line, msg, c.want)
		}
	}
}

// TC-115 round 11: r, br, and cr start a raw string only as a whole
// token, so xbr"\" " is a name and a plain string with an escape.
func TestRound11RawPrefix(t *testing.T) {
	allow := "#[allow(dead_code)]\nfn f() {}\n"
	runRustCases(t, []rustCase{
		{"macro_rules! eat { ($($t:tt)*) => {}; }\neat!(xbr\"\\\" \");\n" +
			allow + "const S: &str = \"\";\n// \"\n", "allow"},
		{"m!(abr#\"x\" " + allow + "const _S: &str = \"#\";);\n// \"\n",
			"allow"},
		{"let a = br\"x\\\"; let b = r\"y\"; let c = cr#\"z\"#;\n", ""},
		{"let d = b\"q\"; let e = (r\"s\", br#\"t\"#);\n", ""},
	})
	for _, c := range []struct {
		src string
		at  int
		ok  bool
	}{{"r", 0, true}, {"br", 1, true}, {" cr", 2, true}, {"ar", 1, false},
		{"xbr", 2, false}, {"ér", 2, false}, {"(r", 1, true}} {
		if rawPrefixOK(c.src, c.at) != c.ok {
			t.Errorf("rawPrefixOK(%q, %d) must be %v", c.src, c.at, c.ok)
		}
	}
}

// TC-115 round 11: a shebang line is refused unless it is #![.
func TestRound11Shebang(t *testing.T) {
	runRustCases(t, []rustCase{
		{"#!/x\"\n#[allow(dead_code)]\nfn f() {}\n// \"\n", rustShebangMsg},
		{"#!/usr/bin/env run\nfn main() {}\n", rustShebangMsg},
		{"#!", rustShebangMsg},
		{"#![forbid(unsafe_code)]\nfn main() {}\n", ""},
		{"#! [forbid(unsafe_code)]\n", ""},
		{"#!\n[forbid(unsafe_code)]\n", ""},
	})
}

// TC-115 round 11: whitespace rustc accepts beyond ASCII is refused
// outside strings, chars, and comments.
func TestRound11OddSpace(t *testing.T) {
	var cases []rustCase
	for _, c := range []string{"\v", "\u0085", "‎", "‏",
		" ", " "} {
		cases = append(cases,
			rustCase{"#[" + c + "allow(dead_code)]\nfn f() {}\n",
				rustSpaceMsg},
			rustCase{"fn f() {}" + c + "\n", rustSpaceMsg},
			rustCase{"let s = \"a" + c + "b\"; // " + c + "\n", ""},
			rustCase{"/* " + c + " */ fn g() {}\n", ""})
	}
	runRustCases(t, cases)
}

// TC-115 round 11: include only as a direct include!("x.rs") call,
// and no macro call whose name is a $ fragment.
func TestRound11RenamedInclude(t *testing.T) {
	runRustCases(t, []rustCase{
		{"use core::include as inc;\ninc!(\"evil.txt\");\n", rustOutsideMsg},
		{"macro_rules! m { ($i:ident) => { $i!(\"evil.txt\"); }; }\n" +
			"m!(include);\n", rustOutsideMsg},
		{"macro_rules! m { ($i:ident) => { $i !(\"a.rs\") }; }\n",
			rustOutsideMsg},
		{"macro_rules! m { () => { $crate::$m!() }; }\n", rustOutsideMsg},
		{"let include = 1;\n", rustOutsideMsg},
		{"m!(include!x);\n", rustOutsideMsg},
		{"m!(x) include", rustOutsideMsg},
		{"m!(x) include !", rustOutsideMsg},
		{"include!(\"gen.rs\");\nstd::include!(\"x.rs\");\n", ""},
		{"include! [ \"a.rs\" ];\ninclude!{\"b.rs\",}\n", ""},
		{"let a = include_str!(\"a.txt\");\n" +
			"let b = include_bytes!(\"a.bin\");\n", ""},
		{"macro_rules! ne { ($a:expr, $b:expr) => { $a != $b }; }\n", ""},
		{"macro_rules! ne { ($a:expr) => { $a!= 1 }; }\n", ""},
		{"fn my_include() {}\n", ""},
	})
}

// TC-115 round 11: an attribute built from a tt fragment is refused:
// # followed by $, and a bare [allow( or [ignore group.
func TestRound11TokenTreeAttr(t *testing.T) {
	runRustCases(t, []rustCase{
		{"macro_rules! m { ($t:tt) => { # $t fn f() {} }; }\n" +
			"m!([allow(dead_code)]);\n", rustFragMsg},
		{"macro_rules! m { ($t:tt) => { #! $t }; }\n", rustFragMsg},
		{"macro_rules! m { ($h:tt) => { $h [ignore] #[test] fn f() {} " +
			"}; }\nm!(#);\n", "suppression"},
		{"m!([expect (x)]);\n", "suppression"},
		{"m!([rustfmt :: skip]);\n", "suppression"},
		{"let v = [ignored, allowed];\nlet w = [1, 2];\n", ""},
		{"macro_rules! d { ($d:expr) => { #[doc = $d] fn f() {} }; }\n", ""},
	})
}

// TC-115 round 11: a cfg or cfg_attr may not name clippy or rustfmt.
func TestRound11ToolCfg(t *testing.T) {
	runRustCases(t, []rustCase{
		{"#[cfg(not(clippy))]\npub fn bad() {}\n", rustToolMsg},
		{"#[cfg(clippy)]\nfn f() {}\n", rustToolMsg},
		{"#[cfg_attr(not(clippy), derive(Debug))]\nstruct S;\n",
			rustToolMsg},
		{"#[cfg_attr(test, rustfmt::skip)]\nfn f() {}\n", rustToolMsg},
		{"#![cfg_attr(rustfmt, rustfmt::skip)]\n", rustToolMsg},
		{"#[cfg_attr(test, rustfmt_skip)]\nfn f() {}\n", rustToolMsg},
		{"#[rustfmt_skip]\nfn f() {}\n", "suppression"},
		{"#[cfg(feature = \"clippy\")]\nfn f() {}\n", ""},
		{"#[cfg_attr(test, derive(Debug))]\nstruct S;\n", ""},
	})
}
