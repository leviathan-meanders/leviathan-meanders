// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

// ign is the ignore attribute name, split so this file stays clean.
const ign = "ig" + "nore"

// TC-115 round 10 (E-48, E-49): the Rust rules read the code view, so
// a comment between the tokens of an attribute is a blank, and an
// attribute never starts inside a string or a comment.
func TestRound10RustComments(t *testing.T) {
	t.Parallel()
	runRound9(t, []round9Case{
		{"a.rs", "#/**/[allow(dead_code)]\nfn f() {}\n", "suppression"},
		{"a.rs", "#[/**/allow(dead_code)]\n", "suppression"},
		{"a.rs", "#[allow /**/ (dead_code)]\n", "suppression"},
		{"a.rs", "#[allow/**/(dead_code)]\n", "suppression"},
		{"a.rs", "#[ // x\nallow(dead_code)]\n", "suppression"},
		{"a.rs", "#[test]\n#[/**/" + ign + "]\nfn t() {}\n",
			"suppression"},
		{"a.rs", "#/**/[cfg_attr(test, allow(dead_code))]\n",
			"suppression"},
		{"a.rs", "#![/* a /* b */ */expect(x)]\n", "suppression"},
		{"a.rs", "#/**/!/**/[/**/rustfmt::skip]\n", "suppression"},
		{"a.rs", "const S: &str = \"#[cfg(\";\n" +
			"#[cfg_attr(all(), allow(dead_code))]\n" +
			"const T: &str = \")\";\n", "suppression"},
		{"a.rs", "const S: &str = \"#[cfg(\";\n#[cfg(any())]\n" +
			"#[test]\nfn t() {}\nconst T: &str = \")\";\n",
			"suppression"},
		{"a.rs", "// #[cfg( \"\n#[cfg_attr(x, allow(y))]\n// \"\n",
			"suppression"},
		{"a.rs", "const S: &str = r#\"#[cfg(\"#;\n" +
			"#[cfg_attr(x, allow(y))]\n", "suppression"},
		{"a.rs", "let s = \"open;\n", "never closed"},
		{"a.rs", "/* open\n", "never closed"},
		{"a.rs", "/// Use #[cfg(any())] never.\nfn f() {}\n", ""},
		{"a.rs", "//! #[allow(x)] is banned here.\n", ""},
		{"a.rs", "/* #[" + ign + "] */\nfn f() {}\n", ""},
		{"a.rs", "let s = \"#[allow(x)]\";\n", ""},
		{"a.rs", "let s = r#\"a \" #[allow(x)] b\"#;\n", ""},
		{"a.rs", "let c = '\\''; let d = b'\"'; let e = '#';\n", ""},
		{"a.rs", "fn f<'a>(x: &'a str) -> &'a str { x }\n", ""},
		{"a.rs", "#[cfg_attr(docsrs, doc = \"see #[cfg(any())]\")]\n",
			""},
	})
}

// TC-115 round 10 (E-50): an attribute built from a macro fragment is
// refused; #[doc = $d] is not.
func TestRound10RustMacroFragments(t *testing.T) {
	t.Parallel()
	runRound9(t, []round9Case{
		{"a.rs", "macro_rules! m { ($l:ident) => {\n" +
			"#[cfg_attr(not(feature = \"zz\"), $l(dead_code))]\n" +
			"fn f() {} } }\nm!(allow);\n", "macro fragment"},
		{"a.rs", "macro_rules! m { ($c:meta) => { #[cfg($c)] " +
			"fn f() {} } }\n", "macro fragment"},
		{"a.rs", "macro_rules! m { ($x:meta) => { #[ /**/ $x ] " +
			"fn f() {} } }\n", "macro fragment"},
		{"a.rs", "macro_rules! m { ($x:meta) => { #![$x] } }\n",
			"macro fragment"},
		{"a.rs", "macro_rules! m { ($d:expr) => { #[doc = $d] " +
			"fn f() {} } }\n", ""},
		{"a.rs", "#[cfg(feature = \"$x\")]\nfn f() {}\n", ""},
	})
}

// TC-115 round 10 (E-51): Rust may only come from a .rs file.
func TestRound10RustOutsideFiles(t *testing.T) {
	t.Parallel()
	const out = "Rust code may only come from a .rs file"
	runRound9(t, []round9Case{
		{"a.rs", "#[path = \"impl.txt\"]\nmod imp;\n", out},
		{"a.rs", "#[path = r\"x.rs\"]\nmod x;\n", out},
		{"a.rs", "#[path = \"x.r\\x73\"]\nmod x;\n", out},
		{"a.rs", "#[path = concat!(\"x\", \".rs\")]\nmod x;\n", out},
		{"a.rs", "#[cfg_attr(windows, path = \"win.txt\")]\nmod m;\n",
			out},
		{"a.rs", "include!(\"x.txt\");\n", out},
		{"a.rs", "include!(concat!(env!(\"OUT_DIR\"), \"/x.rs\"));\n",
			out},
		{"a.rs", "std::include!{\"a.rs\" \"b\"}\n", out},
		{"a.rs", "include![\"a.rs\"};\n", out},
		{"a.rs", "include!(\"a.rs\"", out},
		{"a.rs", "include!(", out},
		{"a.rs", "#[path = \"a/b.rs\"]\nmod b;\n", ""},
		{"a.rs", "#[cfg_attr(windows, path = \"win.rs\")]\nmod m;\n",
			""},
		{"a.rs", "include!(\"gen.rs\");\ninclude!( \"g.RS\", );\n", ""},
		{"a.rs", "core::include![\"a.rs\"]; include!{\"b.rs\"}\n", ""},
		{"a.rs", "let a = include_str!(\"a.txt\");\n" +
			"let b = include_bytes!(\"b.bin\");\n", ""},
		{"a.rs", "let path = 3; let v = [path];\n", ""},
	})
}

// TC-115, E-48: the code view blanks comments and literal text,
// keeps quotes and newlines, and keeps every byte offset.
func TestRustCodeView(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"a // b\nc":            "a     \nc",
		"/* a\n/* b */ */x":    "    \n          x",
		"\"ab\"":               "\"  \"",
		"r#\"a\"b\"#":          "r#\"   \"#",
		"br\"x\"":              "br\" \"",
		"'a' 'b":               "' ' 'b",
		"'\\n'":                "'  '",
		"\"é\"":                "\"  \"",
		"\"a\nb\"":             "\" \n \"",
		"x<'a>":                "x<'a>",
		"r#allow":              "r#allow",
		"let s = \"#[cfg(\";":  "let s = \"      \";",
		"#/**/[allow(x)] // y": "#    [allow(x)]     ",
	}
	for src, want := range cases {
		got, bad := rustCodeView(src)
		if bad != -1 || got != want {
			t.Errorf("rustCodeView(%q) = %q %d, want %q", src, got, bad,
				want)
		}
	}
	if _, bad := rustCodeView("x \"open"); bad != 2 {
		t.Errorf("an open string must be reported at 2, got %d", bad)
	}
	r := checkSup("a.rs", "let t = \"a\nb\";\n#[allow(x)]\n")
	if r.OK() || r.Findings[0].Line != 3 {
		t.Fatalf("the line must hold across a string: %+v", r.Findings)
	}
	if !strings.Contains(r.Findings[0].Rule, "#[allow(") {
		t.Errorf("the message must name the token: %q",
			r.Findings[0].Rule)
	}
}
