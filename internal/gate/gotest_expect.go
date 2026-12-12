// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The official run must show every test the repository declares.
// The gate reads each tracked _test.go file itself, lists every Test
// and Fuzz function that go test would build on this platform with
// these tags, and requires a run event for each. That catches every
// way Go drops a buildable test file without a build constraint: a
// go.mod ignore line, a package documentation file, a folder go test
// ./... skips, a nested module, and cgo turned off in the run. A build
// line or a platform file name hides a file from this list too, so
// those stay with the text rules (spec 00 3.4.1, E-65).

// ExpectedGoTests lists "importpath TestName" for every Test and Fuzz
// function in a tracked _test.go file that go test builds on this
// platform with the given build tags. Cgo counts as on, so a cgo test
// file that a cgo-off run drops is still expected.
func ExpectedGoTests(root string, tags []string) ([]string, error) {
	mod, err := goModulePath(root)
	if err != nil {
		return nil, err
	}
	out, err := git(root, "-c", "core.quotePath=false", "ls-files",
		"-z", "--", "*_test.go")
	if err != nil {
		return nil, err
	}
	ctx := build.Default
	ctx.CgoEnabled = true
	ctx.BuildTags = tags
	var want []string
	for _, rel := range strings.Split(out, "\x00") {
		if !strings.HasSuffix(rel, "_test.go") {
			continue
		}
		names, err := goFileTests(&ctx, root, rel)
		if err != nil {
			return nil, err
		}
		pkg := mod
		if dir := path.Dir(rel); dir != "." {
			pkg = mod + "/" + dir
		}
		for _, n := range names {
			want = append(want, pkg+" "+n)
		}
	}
	return want, nil
}

// goFileTests returns the Test and Fuzz functions of one file, or none
// when go test would not build the file on this platform. A file over
// the size limit is refused before parsing, so a large file cannot
// exhaust memory (spec 00 §3.4).
func goFileTests(ctx *build.Context, root, rel string) ([]string,
	error) {
	abs := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("cannot read test file %s: %v",
			showPath(rel), err)
	}
	if limit := sizeLimit(rel); info.Size() > limit {
		return nil, fmt.Errorf("cannot read test file %s: "+
			"file is %d bytes; limit is %d bytes",
			showPath(rel), info.Size(), limit)
	}
	ok, err := ctx.MatchFile(filepath.Dir(abs), filepath.Base(abs))
	if err != nil {
		return nil, fmt.Errorf("cannot read test file %s: %v",
			showPath(rel), err)
	}
	if !ok {
		return nil, nil
	}
	f, err := parser.ParseFile(token.NewFileSet(), abs, nil,
		parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("cannot parse test file %s: %v",
			showPath(rel), err)
	}
	var names []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Type.TypeParams != nil {
			continue
		}
		n := fn.Name.Name
		if !goIsTestMainM(fn) && (goTestName(n, "Test") ||
			goTestName(n, "Fuzz")) {
			names = append(names, n)
		}
	}
	return names, nil
}

// goIsTestMainM reports the package entry point, TestMain(m
// *testing.M); a TestMain(t *testing.T) is an ordinary test.
func goIsTestMainM(fn *ast.FuncDecl) bool {
	p := fn.Type.Params
	if fn.Name.Name != "TestMain" || p == nil || len(p.List) != 1 {
		return false
	}
	star, ok := p.List[0].Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "M"
}

// goTestName reports whether name is a test function name for the
// prefix, the way go test decides it: the prefix alone, or the prefix
// followed by a rune that is not lower case.
func goTestName(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	if len(name) == len(prefix) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}

// goModulePath reads the module line of the root go.mod.
func goModulePath(root string) (string, error) {
	p := filepath.Join(root, "go.mod")
	info, err := os.Stat(p)
	if err != nil {
		return "", fmt.Errorf("cannot read go.mod: %v", err)
	}
	if limit := sizeLimit("go.mod"); info.Size() > limit {
		return "", fmt.Errorf("cannot read go.mod: "+
			"file is %d bytes; limit is %d bytes",
			info.Size(), limit)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", fmt.Errorf("cannot read go.mod: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "//")
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`), nil
		}
	}
	return "", fmt.Errorf("go.mod has no module line")
}

// CheckGoTestsRan refuses every expected test with no run event.
func CheckGoTestsRan(run GoTestRun, want []string, r *Report) {
	for _, k := range want {
		if !run.Ran[k] {
			r.Fail(k, 0, "test "+k+" never ran in the official run",
				"make go test build and run it: check go.mod ignore "+
					"lines, the package line, the folder, and cgo "+
					"(the official run turns cgo off)")
		}
	}
}
