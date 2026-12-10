// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"path"
	"strings"
)

// The official Go runs use go test ./... in the one root module. Go
// never builds a .go file under a testdata or vendor folder, under a
// folder or file whose name starts with "_" or ".", or inside a nested
// module. A test there never runs and leaves no skip event, so the
// gate refuses those places (spec 00 3.4.1).

var (
	goHiddenMsg = cat("go test ./... never builds a Go file here, so its ",
		"tests never run in the official run")
	goHiddenFix = cat("move it out of testdata/, vendor/, and any folder ",
		"or file whose name starts with _ or .")
	goNestedMsg = cat("one Go module: a nested module's tests never run ",
		"in the official run")
	goNestedFix = cat("remove this go.mod (any letter case) and use the ",
		"root go.mod")
	goIgnoreMsg = cat("a go.mod ignore line hides packages from ",
		"go test ./...")
	goIgnoreFix = cat("remove the ignore line; move data out of the ",
		"module tree or into testdata/ without Go files")
	goTestCaseMsg = cat("Go runs tests only from files ending in lower-case ",
		"_test.go")
	goTestCaseFix = "rename the file to end in _test.go"
)

// CheckGoLayout refuses a Go file in a place go test ./... skips, and
// any go.mod other than the repository root one, in any letter case
// (Windows finds GO.MOD as go.mod).
func CheckGoLayout(e Entry, r *Report) {
	if e.Deleted {
		return
	}
	p := e.Path
	if strings.EqualFold(path.Base(p), "go.mod") && p != "go.mod" {
		r.Fail(p, 0, goNestedMsg, goNestedFix)
		return
	}
	if p == "go.mod" {
		if n := goModIgnoreLine(e.Content); n > 0 {
			r.Fail(p, n, goIgnoreMsg, goIgnoreFix)
		}
		return
	}
	if !strings.HasSuffix(strings.ToLower(p), ".go") {
		return
	}
	if base := path.Base(p); strings.HasSuffix(
		strings.ToLower(base), "_test.go") &&
		!strings.HasSuffix(base, "_test.go") {
		r.Fail(p, 0, goTestCaseMsg, goTestCaseFix)
		return
	}
	for _, part := range strings.Split(p, "/") {
		if part == "testdata" || part == "vendor" ||
			strings.HasPrefix(part, "_") ||
			strings.HasPrefix(part, ".") {
			r.Fail(p, 0, goHiddenMsg, goHiddenFix)
			return
		}
	}
}

// goModIgnoreLine returns the line of the first ignore directive in a
// go.mod, single-line or block form, or 0.
func goModIgnoreLine(src []byte) int {
	for i, line := range strings.Split(string(src), "\n") {
		f := strings.Fields(line)
		if len(f) > 0 && (f[0] == "ignore" ||
			strings.HasPrefix(f[0], "ignore(")) {
			return i + 1
		}
	}
	return 0
}
