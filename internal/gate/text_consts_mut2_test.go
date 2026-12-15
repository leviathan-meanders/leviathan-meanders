// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TestTextConstsExactValues pins every rewritten message and pattern
// to its old literal value, byte for byte.
func TestTextConstsExactValues(t *testing.T) {
	cases := []struct{ name, got, want string }{
		{"flagNameMsg", flagNameMsg, "Rust and Go flag variables may " +
			"only be cleared in scripts and workflows"},
		{"flagNameFix", flagNameFix, "only clear it (export NAME= or " +
			"unset NAME); the pinned official run sets the flags"},
		{"goHiddenMsg", goHiddenMsg, "go test ./... never builds a Go " +
			"file here, so its tests never run in the official run"},
		{"goHiddenFix", goHiddenFix, "move it out of testdata/, vendor/," +
			" and any folder or file whose name starts with _ or ."},
		{"goNestedMsg", goNestedMsg, "one Go module: a nested module's " +
			"tests never run in the official run"},
		{"goNestedFix", goNestedFix, "remove this go.mod (any letter " +
			"case) and use the root go.mod"},
		{"goIgnoreMsg", goIgnoreMsg,
			"a go.mod ignore line hides packages from go test ./..."},
		{"goIgnoreFix", goIgnoreFix, "remove the ignore line; move data" +
			" out of the module tree or into testdata/ without Go files"},
		{"goTestCaseMsg", goTestCaseMsg, "Go runs tests only from files " +
			"ending in lower-case _test.go"},
		{"goBuildMsg", goBuildMsg, "a build constraint on a test file " +
			"can hide its tests from the official run"},
		{"goBuildFix", goBuildFix, "remove the //go:build line (only " +
			"//go:build integration is allowed); use a _windows_test.go" +
			" or _linux_test.go name for a platform test"},
		{"goPlatformMsg", goPlatformMsg, "a test file named for a " +
			"platform the official runs never use hides its tests"},
		{"goPlatformFix", goPlatformFix, "name it _windows_test.go, " +
			"_linux_test.go, or drop the platform suffix"},
		{"goForgedFix", goForgedFix, "remove the " + mutGotestRun +
			" / " + mutGotestPass + " text and the " + `\` +
			"x16 byte; let go test report results"},
		{"goIntegOSFix", goIntegOSFix, "drop the platform word from the" +
			" file name, or use _linux_test.go"},
		{"goDocPkgMsg", goDocPkgMsg, "Go never builds a file in package" +
			" documentation, so its tests never run"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// TestTextConstsExactPatterns pins the issue-reference patterns.
func TestTextConstsExactPatterns(t *testing.T) {
	const strict = `(?:(?:https://github\.com/([A-Za-z0-9_.-]+/` +
		`[A-Za-z0-9_.-]+)/issues/|([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#|` +
		`#)([1-9][0-9]{0,8})\b)`
	const broad = `(?:(?:https?://github\.com/([A-Za-z0-9_.-]+/` +
		`[A-Za-z0-9_.-]+)/issues/|([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#|` +
		`#)([0-9]{1,9})\b)`
	cases := []struct{ name, got, want string }{
		{"strictRefPat", strictRefPat, strict},
		{"refPat", refPat, broad},
		{"strictClosingRE", strictClosingRE.String(),
			`(?i)\b(?:close[sd]?|fix(?:es|ed)?|resolve[sd]?):?[ \t]+` +
				strict},
		{"broadClosingRE", broadClosingRE.String(),
			`(?i)\b(?:close[sd]?|fix(?:es|ed)?|resolve[sd]?):?\s+` +
				broad + `(?:\s*,\s*` + broad + `)*`},
		{"singleRefRE", singleRefRE.String(), `(?i)` + broad},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}

// TestTextConstsPlatformEdges runs goBadPlatformName on the shortest
// suffixes, where the n >= 2 and n >= 1 guards sit at their limits.
// After the first "_" the split always starts with "", which is no
// platform word, so these guards never change a verdict.
func TestTextConstsPlatformEdges(t *testing.T) {
	cases := []struct {
		p    string
		want bool
	}{
		{"x_test.go", false},         // parts [""], n == 1
		{"x_plan9_test.go", true},    // parts ["", "plan9"], n == 2
		{"x_windows_test.go", false}, // n == 2, allowed OS
		{"linux_amd64_test.go", false},
		{"x_linux_arm_test.go", true}, // OS+arch, n == 3
		{"x_linux_amd64_test.go", false},
		{"x_mips_test.go", true},
		{"plain.go", false},
	}
	for _, c := range cases {
		if got := goBadPlatformName(c.p); got != c.want {
			t.Errorf("goBadPlatformName(%q) = %v, want %v",
				c.p, got, c.want)
		}
	}
}

// TestTextConstsForgedTie covers goForgedAt with several forged
// words, where the word found later in the list starts first.
func TestTextConstsForgedTie(t *testing.T) {
	fail := "---" + " FAIL"
	cases := []struct {
		src  string
		want int
	}{
		{"ab", -1},
		{"xx" + fail + mutGotestSyn, 2},
		{"x" + mutGotestRun + mutGotestSyn, 1},
		{"zz" + mutGotestSyn, 2},
	}
	for _, c := range cases {
		if got := goForgedAt([]byte(c.src)); got != c.want {
			t.Errorf("goForgedAt(%q) = %d, want %d", c.src, got, c.want)
		}
	}
}
