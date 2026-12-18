// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

// drivePath matches an absolute Windows drive path with at least one
// folder segment, such as {DRIVE}:\data, {DRIVE}:\.cache,
// {DRIVE}:\repo\bin, or {DRIVE}:/data/x (spec 00 REQ-00-144). A single
// character after the separator needs a second separator so escapes
// like x:\n pass, and pure dots like {DRIVE}:/... are ignored.
var drivePath = regexp.MustCompile(cat(
	`(^|[^A-Za-z0-9])[A-Za-z]:(\\\\|\\|/)`,
	`(\.[A-Za-z0-9_]|[A-Za-z0-9_][A-Za-z0-9_.-]|`,
	`[A-Za-z0-9_](\\\\|\\|/))`))

// CheckDrivePath refuses an absolute drive path in code, a script, or
// a config (TC-246, E-160). Tests and Markdown may name one: tests
// feed path parsers, and docs explain the platform. A machine user
// path is refused everywhere by CheckSecrets.
func CheckDrivePath(e Entry, r *Report) {
	if strings.HasSuffix(e.Path, "_test.go") || IsDoc(e.Path) {
		return
	}
	if at := drivePath.FindIndex(e.Content); at != nil {
		r.Fail(e.Path, lineAt(e.Content, at[0]), "absolute drive path",
			"use a placeholder such as {CACHE_ROOT} or a setting")
	}
}

// CheckTestSleep refuses a fixed wait in a Go test: time.Sleep is
// allowed only inside a loop, where it paces a poll that ends on a
// condition or a deadline (spec 00 REQ-00-145, TC-247, E-161). A fixed
// sleep makes a test slow and flaky. The "time" import is followed
// under any name, and a dot import's bare Sleep counts too. A file
// that does not parse is warned about, because go vet refuses it.
// Example: "time.Sleep(50ms) so the child can exit" is refused; "for
// !done() { time.Sleep(10ms) }" and "tm.Sleep" in a poll loop pass.
func CheckTestSleep(e Entry, r *Report) {
	if !strings.HasSuffix(e.Path, "_test.go") {
		return
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, e.Path, e.Content, 0)
	if err != nil {
		r.Warn(e.Path, 1, "test file does not parse; sleep check skipped",
			"fix the syntax; go vet refuses the file too")
		return
	}
	for _, pos := range fixedSleeps(f) {
		r.Fail(e.Path, fset.Position(pos).Line, "fixed sleep in a test",
			"wait for a condition in a loop with a deadline")
	}
}

// timeNames returns the local names of the "time" import, and whether
// it is dot-imported. A blank import adds no name.
func timeNames(f *ast.File) (map[string]bool, bool) {
	names, dot := map[string]bool{}, false
	for _, im := range f.Imports {
		if im.Path == nil || im.Path.Value != `"time"` {
			continue
		}
		switch {
		case im.Name == nil:
			names["time"] = true
		case im.Name.Name == ".":
			dot = true
		case im.Name.Name != "_":
			names[im.Name.Name] = true
		}
	}
	return names, dot
}

// fixedSleeps returns each time.Sleep call that no for or range loop
// encloses.
func fixedSleeps(f *ast.File) []token.Pos {
	names, dot := timeNames(f)
	var out []token.Pos
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		if isTimeSleep(n, names, dot) && !inLoop(stack) {
			out = append(out, n.Pos())
		}
		return true
	})
	return out
}

func isTimeSleep(n ast.Node, names map[string]bool, dot bool) bool {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return false
	}
	if id, ok := call.Fun.(*ast.Ident); ok {
		return dot && id.Name == "Sleep"
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Sleep" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && names[id.Name]
}

// inLoop is true when a loop encloses the node, inside the same
// function (a closure resets the search).
func inLoop(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		switch stack[i].(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		}
	}
	return false
}
