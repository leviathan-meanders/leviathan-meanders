// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
)

var shellFunc = regexp.MustCompile(
	`^[[:space:]]*(function[[:space:]]+[A-Za-z_][A-Za-z0-9_]*` +
		`[[:space:]]*(\(\))?` +
		`|[A-Za-z_][A-Za-z0-9_]*[[:space:]]*\(\))` +
		`[[:space:]]*\{?[[:space:]]*(#.*)?$`)

// CheckFunctions enforces the 60-line function rule.
func CheckFunctions(e Entry, r *Report) {
	switch {
	case extOf(e.Path) == "go":
		checkGoFunctions(e, r)
	case IsShell(e.Path):
		checkShellFunctions(e, r)
	}
}

func checkGoFunctions(e Entry, r *Report) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, e.Path, e.Content, 0)
	if err != nil {
		r.Fail(e.Path, 0, "cannot parse Go file", "fix the syntax")
		return
	}
	ast.Inspect(f, func(n ast.Node) bool {
		var start, end token.Pos
		switch x := n.(type) {
		case *ast.FuncDecl:
			start, end = x.Pos(), x.End()
		case *ast.FuncLit:
			start, end = x.Pos(), x.End()
		default:
			return true
		}
		s := fset.Position(start).Line
		en := fset.Position(end).Line
		if en-s+1 > 60 {
			r.Fail(e.Path, s,
				fmt.Sprintf("function is %d lines; limit is 60",
					en-s+1), "split the function")
		}
		return true
	})
}

// checkShellFunctions tracks brace depth to 60 lines.
func checkShellFunctions(e Entry, r *Report) {
	lines := splitLines(e.Content)
	start, depth := 0, 0
	heredoc := ""
	for n, line := range lines {
		trim := strings.TrimSpace(line)
		if heredoc != "" {
			if trim == heredoc {
				heredoc = ""
			}
			continue
		}
		if start == 0 {
			if !shellFunc.MatchString(line) {
				continue
			}
			start = n + 1
			depth = 0
		}
		if marker := heredocStart(line); marker != "" {
			heredoc = marker
			continue
		}
		delta, closes := braceDelta(line)
		depth += delta
		if closes > 0 && depth <= 0 {
			if n+1-start+1 > 60 {
				r.Fail(e.Path, start,
					"function is longer than 60 lines",
					"split the function")
			}
			start = 0
		}
	}
}

func braceDelta(line string) (int, int) {
	delta, closes := 0, 0
	var single, double, escape bool
	for i := 0; i < len(line); i++ {
		c := line[i]
		if escape {
			escape = false
			continue
		}
		if c == '\\' && (single || double) {
			escape = true
			continue
		}
		if c == '\'' && !double {
			single = !single
			continue
		}
		if c == '"' && !single {
			double = !double
			continue
		}
		if single || double {
			continue
		}
		if c == '#' {
			break
		}
		if c == '{' {
			delta++
		}
		if c == '}' {
			delta--
			closes++
		}
	}
	return delta, closes
}

func heredocStart(line string) string {
	i := strings.Index(line, "<<")
	if i < 0 {
		return ""
	}
	s := strings.TrimSpace(line[i+2:])
	s = strings.TrimPrefix(s, "-")
	s = strings.Trim(s, "'\"")
	if j := strings.IndexAny(s, " \t;"); j >= 0 {
		s = s[:j]
	}
	return s
}
