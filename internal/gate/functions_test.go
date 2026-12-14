// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"strings"
	"testing"
)

func goFunc(n int) []byte {
	var b strings.Builder
	b.WriteString("package p\nfunc f() {\n")
	for i := 0; i < n; i++ {
		b.WriteString("\t_ = 1\n")
	}
	b.WriteString("}\n")
	return []byte(b.String())
}

func makeShellFunc(n int) []byte {
	var b strings.Builder
	b.WriteString("#!/usr/bin/env bash\n")
	b.WriteString("f() {\n")
	for i := 0; i < n; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("}\n")
	return []byte(b.String())
}

func TestCheckGoFunctions(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckFunctions(Entry{Path: "x.go", Content: goFunc(30)}, r)
	if !r.OK() {
		t.Fatalf("short function failed: %v", r.Findings)
	}
	r = &Report{}
	CheckFunctions(Entry{Path: "x.go", Content: goFunc(70)}, r)
	if r.OK() {
		t.Fatal("long function should fail")
	}
	r = &Report{}
	CheckFunctions(Entry{Path: "x.go",
		Content: []byte("package p\nfunc {\n")}, r)
	if r.OK() {
		t.Fatal("syntax error should fail")
	}
}

func TestCheckShellFunctions(t *testing.T) {
	t.Parallel()
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: makeShellFunc(30)}, r)
	if !r.OK() {
		t.Fatalf("short function failed: %v", r.Findings)
	}
	r = &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: makeShellFunc(70)}, r)
	if r.OK() {
		t.Fatal("long function should fail")
	}
}

func TestShellBraceOnNextLine(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("f()\n{\n")
	for i := 0; i < 70; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("}\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("brace on the next line should still count")
	}
}

func TestShellBraceInString(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("f() {\n")
	b.WriteString("echo \"}\"\n")
	for i := 0; i < 70; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("}\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("a brace in a string must not close the function")
	}
}

func TestShellHookFunction(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("#!/usr/bin/env bash\n")
	b.WriteString("f() {\n")
	for i := 0; i < 70; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("}\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "scripts/hooks/pre-commit.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("hooks are checked too")
	}
}

func TestShellIndentedCloseAndComment(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("f() { # start\n")
	for i := 0; i < 70; i++ {
		b.WriteString(":\n")
	}
	b.WriteString("  }\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.sh",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("indented close brace should count")
	}
}

func TestGoFuncLiteral(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	b.WriteString("package p\nvar f = func() {\n")
	for i := 0; i < 70; i++ {
		b.WriteString("\t_ = 1\n")
	}
	b.WriteString("}\n")
	r := &Report{}
	CheckFunctions(Entry{Path: "x.go",
		Content: []byte(b.String())}, r)
	if r.OK() {
		t.Fatal("a long function literal should fail")
	}
}
