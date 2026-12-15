// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// TestCatJoinsParts pins cat: parts join in order with nothing between.
func TestCatJoinsParts(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		parts []string
		want  string
	}{{nil, ""}, {[]string{"a"}, "a"}, {[]string{"ab ", "c", "", "d"},
		"ab cd"}} {
		if got := cat(c.parts...); got != c.want {
			t.Errorf("cat(%q) = %q, want %q", c.parts, got, c.want)
		}
	}
}

// TC-228: no package-level const or var initializer in the gate's
// production files holds an arithmetic operator, because Go's coverage
// never counts one and the mutation tool would report it uncovered
// (E-142).
func TestNoOperatorInPackageInit(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v %d", err, len(files))
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, pos := range initOperators(file) {
			t.Errorf("%s: operator in a package-level initializer",
				fset.Position(pos))
		}
	}
}

// initOperators returns the position of every + - * / % and leading
// minus in a package-level const or var value.
func initOperators(file *ast.File) []token.Pos {
	var out []token.Pos
	for _, d := range file.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) {
			continue
		}
		ast.Inspect(g, func(n ast.Node) bool {
			if _, lit := n.(*ast.FuncLit); lit {
				return false
			}
			if b, ok := n.(*ast.BinaryExpr); ok && isArith(b.Op) {
				out = append(out, b.OpPos)
			}
			if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.SUB {
				out = append(out, u.OpPos)
			}
			return true
		})
	}
	return out
}

// TC-228: the scanner finds each operator in a package-level value
// once, and skips one inside a function literal or a function body.
func TestInitOperatorsFindsEach(t *testing.T) {
	t.Parallel()
	src := cat("package p\n",
		"const a = 1 + 2\nvar b = 3 - 4\n",
		"const (\n\tc = 5 * 6\n\td = 7 / 8\n\te = 9 % 5\n\tf = -1\n)\n",
		"var g = func() int { return 1 + 1 }\n",
		"var h = \"x\"\nfunc k() int { return 2 * 3 }\n")
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(initOperators(file)); got != 6 {
		t.Errorf("found %d operators, want 6", got)
	}
}

func isArith(op token.Token) bool {
	return op == token.ADD || op == token.SUB || op == token.MUL ||
		op == token.QUO || op == token.REM
}
