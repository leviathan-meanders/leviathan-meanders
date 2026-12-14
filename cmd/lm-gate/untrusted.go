// Copyright 2026 The Leviathan Meanders Authors.
// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"fmt"
	"os"

	"leviathan-meanders/internal/gate"
)

// checkUsage is the one usage line for the check command.
const checkUsage = "usage: lm-gate check [--ci | --no-compile " +
	"[--git-dir DIR --base REV --head REV] [--report FILE]]"

// noCompileArgs holds the parsed no-compile flags.
type noCompileArgs struct {
	gitDir, base, head, report string
}

// hasArg reports whether args holds the exact flag want.
func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

// parseNoCompile reads the no-compile flags. It refuses --ci, a
// repeated or empty value, and a partial --git-dir/--base/--head set.
// Example: "--no-compile --base A" without --head is refused.
func parseNoCompile(args []string) (noCompileArgs, bool) {
	var a noCompileArgs
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		flag := args[i]
		if seen[flag] {
			return a, false
		}
		seen[flag] = true
		if flag == "--no-compile" {
			continue
		}
		var dst *string
		switch flag {
		case "--git-dir":
			dst = &a.gitDir
		case "--base":
			dst = &a.base
		case "--head":
			dst = &a.head
		case "--report":
			dst = &a.report
		default:
			return a, false
		}
		if i+1 >= len(args) || args[i+1] == "" {
			return a, false
		}
		*dst = args[i+1]
		i++
	}
	n := 0
	for _, v := range []string{a.gitDir, a.base, a.head} {
		if v != "" {
			n++
		}
	}
	return a, n == 0 || n == 3
}

// loadNoCompileIndex reads the full tree: from Git objects in a bare
// scratch repo when --git-dir is given, else from the local index.
// The second result is the exit code when the first is nil.
func loadNoCompileIndex(root string, a noCompileArgs) (*gate.Index,
	int) {
	if a.gitDir == "" {
		idx, err := gate.LoadIndex(root)
		if err == nil {
			idx, err = gate.FullIndex(root, idx)
		}
		if err != nil {
			return nil, fail(err)
		}
		return idx, 0
	}
	if err := gate.SetObjectGitDir(root, a.gitDir); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		fmt.Fprintln(os.Stderr, "  fix: pass a bare scratch repo "+
			"under {CACHE_ROOT}/untrusted/.")
		return nil, 64
	}
	idx, err := gate.LoadTreePair(root, a.base, a.head)
	if err != nil {
		return nil, fail(err)
	}
	return idx, 0
}

// checkNoCompile runs the pre-review checks on an untrusted candidate
// (spec 00 §3.2). It runs only the mechanical, pin, and deny-list
// checks, never builds or tests anything, and never reads or writes a
// receipt. Exit 0 means "pre-review clean", never a commit pass.
func checkNoCompile(root string, args []string) int {
	a, ok := parseNoCompile(args)
	if !ok {
		fmt.Fprintln(os.Stderr, checkUsage)
		return 64
	}
	idx, code := loadNoCompileIndex(root, a)
	if idx == nil {
		return code
	}
	report := &gate.Report{}
	gate.Check(root, idx, report, gate.Options{NoCompile: true})
	var out, warn bytes.Buffer
	report.Print(&out)
	report.PrintWarnings(&warn)
	if report.OK() {
		out.WriteString("Pre-review checks passed. This is NOT a " +
			"commit pass: no receipt is checked or written.\n")
	} else {
		out.WriteString("PRE-REVIEW CHECKS FAILED\n")
	}
	os.Stdout.Write(out.Bytes())
	os.Stderr.Write(warn.Bytes())
	if a.report != "" {
		if err := writeNoCompileReport(a, &out, &warn); err != nil {
			return fail(err)
		}
	}
	if !report.OK() {
		return 1
	}
	return 0
}

// writeNoCompileReport writes the header, the findings, and the
// warnings to the --report file. Base and head are the revs as given;
// the command runs no Git itself.
func writeNoCompileReport(a noCompileArgs, out,
	warn *bytes.Buffer) error {
	base, head := a.base, a.head
	if a.gitDir == "" {
		base, head = "(staged index)", "(staged index)"
	}
	var b bytes.Buffer
	b.WriteString("Mode: no-compile\n")
	fmt.Fprintf(&b, "Base: %s\n", base)
	fmt.Fprintf(&b, "Head: %s\n", head)
	b.Write(out.Bytes())
	b.Write(warn.Bytes())
	return os.WriteFile(a.report, b.Bytes(), 0o600)
}
