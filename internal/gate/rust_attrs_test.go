// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TC-115, E-49: a cfg_attr attribute is read to its real end, so a ] or )
// inside a string, raw string, char, or comment cannot hide an allow.
// A raw r#ignore is caught like r#allow, and an attribute built from
// a macro fragment is refused.
func TestRustAttributeFixes(t *testing.T) {
	t.Parallel()
	runRound9(t, []round9Case{
		{"a.rs", "#[cfg_attr(feature = \"]\", allow(dead_code))]\n",
			"suppression"},
		{"a.rs", "#[cfg_attr(feature = \"a)\", allow(x))]\n",
			"suppression"},
		{"a.rs", "#[cfg_attr(x = ']', allow(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(x = '\\'', allow(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(x = r\"\\\", allow(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(x = r#\"]\"\"#, allow(y))]\n",
			"suppression"},
		{"a.rs", "#[cfg_attr(x = br\"]\", allow(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(x /* ) /* ] */ */, allow(y))]\n",
			"suppression"},
		{"a.rs", "#[cfg_attr(x // )\n, expect(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(x, r#allow(y))]\n", "suppression"},
		{"a.rs", "#[cfg_attr(all(feature = \")\"), any()), derive(D))]\n",
			"suppression"},
		{"a.rs", "#[cfg(feature = \"x\")]\n#[r#ig" + "nore]\nfn t() {}\n",
			"suppression"},
		{"a.rs", "#![ig" + "nore]\n", "suppression"},
		{"a.rs", "macro_rules! m { ($a:meta) => { #[$a] fn f() {} } }\n",
			"macro fragment"},
		{"a.rs", "#![$($t)*]\n", "macro fragment"},
		{"a.rs", "# [ $a ]\n", "macro fragment"},
		{"a.rs", "#[cfg(feature = \"x\"\n", "never closed"},
		{"a.rs", "#[cfg(x = \"open)]\n", "never closed"},
		{"a.rs", "#[cfg(feature = \"true\")]\nfn allow_x() {}\n", ""},
		{"a.rs", "#[cfg_attr(docsrs, doc(cfg(feature = \"x\")))]\n", ""},
		{"a.rs", "#[cfg(test)]\nmod t {}\nfn f<'a>(x: &'a u8) {}\n", ""},
		{"a.rs", "#[cfg(r#test)]\n#[r#cfg(unix)]\nfn f() {}\n", ""},
		{"a.rs", "#[cfg_attr(test, derive('a', 'é'))]\n", ""},
		{"a.rs", "let s = \"$x\"; let v = vec![$x];\n", ""},
		{"a.rs", "#[cfg(feature = \"#[cfg(\")]\nfn f() {}\n", ""},
	})
}

// TC-115, E-48: the small Rust token skippers.
func TestRustSkip(t *testing.T) {
	t.Parallel()
	cases := map[string]int{
		"// a\nb":            4,
		"// a":               4,
		"/* a */b":           7,
		"/* /* */":           -1,
		"/":                  0,
		"\"a\\\"b\"":         6,
		"\"a":                -1,
		"r\"a\"":             4,
		"r#\"a\"#":           6,
		"r#\"a\"":            -1,
		"rx":                 0,
		"r":                  0,
		"'a'":                3,
		"'\\n'":              4,
		"'\\u{5d}'":          8,
		"'\\":                -1,
		"'\\nnnnnnnnnnnnnnn": -1,
		"'a":                 0,
		"'":                  0,
		"x":                  0,
	}
	for src, want := range cases {
		if got := rustSkip(src, 0); got != want {
			t.Errorf("rustSkip(%q) = %d, want %d", src, got, want)
		}
	}
	if rustSkip("ar\"x\"", 1) != 0 || rustSkip("br\"x\"", 1) != 4 {
		t.Error("an r after a name byte starts a raw string only " +
			"after b or c")
	}
	if clip40("abc") != "abc" || len(clip40(string(make([]byte,
		50)))) != 40 {
		t.Error("clip40 is wrong")
	}
}
