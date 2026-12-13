// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"leviathan-meanders/internal/gate"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if runtime.GOOS != "windows" && runtime.GOOS != "linux" {
		fmt.Fprintf(os.Stderr,
			"GATE FAIL: unsupported platform %q\n", runtime.GOOS)
		fmt.Fprintln(os.Stderr,
			"  fix: run on Windows 11, Ubuntu, or Debian.")
		return 1
	}
	root := ""
	if len(args) >= 2 && args[0] == "--root" {
		root = args[1]
		args = args[2:]
	}
	root, err := resolveRoot(root)
	if err != nil {
		return fail(err)
	}
	cmd := "check"
	if len(args) > 0 {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "check":
		return check(root, args)
	case "sign":
		return sign(root, args)
	case "verify-head":
		return verifyHead(root)
	case "verify-push":
		return verifyPush(root)
	case "verify-commit":
		return verifyCommit(root, args)
	case "scan":
		return scan(root)
	case "gotest":
		return goTest(root, args)
	case "heavy-scope":
		return heavyScope(root, args)
	case "tree":
		return treeHash(root)
	case "freeze":
		return freeze(root, args)
	default:
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate [--root DIR] "+
				"check|sign|verify-head|verify-push|"+
				"verify-commit SHA|scan|tree|freeze|"+
				"gotest [--tags a,b] [--only DIRS] FILE|"+
				"heavy-scope EVENT BASE HEAD")
		return 64
	}
}

func check(root string, args []string) int {
	ci := false
	for _, a := range args {
		if a == "--ci" {
			ci = true
			continue
		}
		fmt.Fprintln(os.Stderr, "usage: lm-gate check [--ci]")
		return 64
	}
	idx, err := gate.LoadIndex(root)
	if err != nil {
		return fail(err)
	}
	report := &gate.Report{}
	if ci {
		gate.CheckCI(root, idx, report)
	} else {
		gate.CheckAll(root, idx, report)
	}
	report.Print(os.Stdout)
	if !report.OK() {
		fmt.Println("GATE FAILED")
		return 1
	}
	fmt.Println("Mechanical checks passed.")
	if ci {
		fmt.Println(
			"Public checks passed; no receipt is checked in CI.")
		return resultCode(report, true)
	}
	// The report is clean here, so only the receipt decides the code.
	if err := gate.Verify(root, idx); err != nil {
		fmt.Printf("Review receipt: %v\n", err)
		fmt.Println(
			"Review receipt is not verified; commit blocked.")
		return 2
	}
	fmt.Println("Review receipt verified.")
	return resultCode(report, true)
}

func sign(root string, args []string) int {
	reviews := ""
	for i := 0; i < len(args); i++ {
		if args[i] == "--reviews" && i+1 < len(args) {
			reviews = args[i+1]
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--reviews=") {
			reviews = strings.TrimPrefix(args[i], "--reviews=")
			continue
		}
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate sign --reviews FILE")
		return 64
	}
	if reviews == "" {
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate sign --reviews FILE")
		return 64
	}
	idx, err := gate.LoadIndex(root)
	if err != nil {
		return fail(err)
	}
	if err := gate.Sign(root, idx, reviews); err != nil {
		return fail(err)
	}
	fmt.Printf("Receipt written for tree %s\n", gate.TreeHash(idx))
	return 0
}

func verifyHead(root string) int {
	if err := gate.VerifyRef(root, "HEAD"); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		fmt.Fprintln(os.Stderr,
			"  fix: run every needed review, then sign the tree.")
		return 2
	}
	fmt.Println("Receipt verified for HEAD.")
	return 0
}

func verifyPush(root string) int {
	if err := gate.VerifyPush(root, os.Stdin); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		fmt.Fprintln(os.Stderr,
			"  fix: sign every commit in the push range.")
		return 2
	}
	fmt.Println("Receipt verified for every pushed commit.")
	return 0
}

func verifyCommit(root string, args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: lm-gate verify-commit SHA")
		return 64
	}
	if err := gate.VerifyRef(root, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		return 2
	}
	fmt.Printf("Receipt verified for %s.\n", args[0])
	return 0
}

func scan(root string) int {
	// Read at most one byte past the document cap, so a huge input is
	// refused instead of filling memory.
	data, err := io.ReadAll(io.LimitReader(os.Stdin, gate.MaxScanBytes+1))
	if err != nil {
		return fail(err)
	}
	if len(data) > gate.MaxScanBytes {
		fmt.Fprintln(os.Stderr, "GATE FAIL: text too large to scan")
		return 1
	}
	if err := gate.ScanText(root, string(data)); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		return 1
	}
	fmt.Println("Text passed.")
	return 0
}

// goTest reads the go test -json file of a pinned official run. It
// prints the output of every failure, refuses every skipped test and
// every package that ran no test, and reads every tracked _test.go
// file to refuse each declared Test or Fuzz function that never ran.
// The official run, not a text pattern, decides.
func goTest(root string, args []string) int {
	var tags []string
	if len(args) >= 3 && args[0] == "--tags" {
		tags = strings.Split(args[1], ",")
		args = args[2:]
	}
	only, all := []string(nil), true
	if len(args) >= 3 && args[0] == "--only" {
		if strings.TrimSpace(args[1]) == "" {
			fmt.Fprintln(os.Stderr,
				"usage: lm-gate gotest [--tags a,b] [--only DIRS] FILE")
			return 64
		}
		only, all = strings.Fields(args[1]), false
		args = args[2:]
	}
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate gotest [--tags a,b] [--only DIRS] FILE")
		return 64
	}
	if !all {
		if err := gate.CheckPackageDirs(root, only); err != nil {
			fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
			fmt.Fprintln(os.Stderr,
				"  fix: pass only folders that hold a tracked Go package.")
			return 64
		}
	}
	want, err := gate.ExpectedGoTests(root, tags)
	if err == nil && !all {
		want, err = gate.GoTestsIn(root, want, only)
	}
	if err != nil {
		return fail(err)
	}
	f, err := os.Open(args[0])
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	run, err := gate.ReadGoTestJSON(f)
	if err != nil {
		return fail(err)
	}
	fmt.Fprint(os.Stderr, run.Output)
	report := &gate.Report{}
	gate.GoTestVerdict(run, report)
	gate.CheckGoTestsRan(run, want, report)
	report.Print(os.Stdout)
	if !report.OK() {
		fmt.Println("GO TESTS FAILED")
		return 1
	}
	fmt.Println("Go tests passed with no skipped test.")
	return 0
}

// treeHash prints the receipt tree hash for the staged tree.
func treeHash(root string) int {
	idx, err := gate.LoadIndex(root)
	if err != nil {
		return fail(err)
	}
	fmt.Println(gate.TreeHash(idx))
	return 0
}

func resultCode(r *gate.Report, verified bool) int {
	if !r.OK() {
		return 1
	}
	if !verified {
		return 2
	}
	return 0
}

func fail(err error) int {
	fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
	fmt.Fprintln(os.Stderr,
		"  fix: read the error above and retry.")
	return 1
}

func resolveRoot(root string) (string, error) {
	if root == "" {
		if err := gate.CheckEnclosingTools("."); err != nil {
			return "", err
		}
		r, err := gate.Root()
		if err != nil {
			return "", err
		}
		root = r
	}
	if err := gate.CheckEnclosingTools(root); err != nil {
		return "", err
	}
	return root, nil
}

// freeze checks the GitHub state before a commit or a push (spec 00
// §3.9.1). While main is red it accepts only the fix commit.
func freeze(root string, args []string) int {
	push, message, pushURL, ok := parseFreezeArgs(args)
	if !ok {
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate freeze [--push [--url URL]] "+
				"[--message FILE]")
		return 64
	}
	err := gate.CheckFreezeWithURL(root, message, pushURL, push)
	if err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		if push {
			fmt.Fprintln(os.Stderr,
				"  fix: make main green, or push only the fix: "+
					"Fixes #N when a blocking issue is open, a "+
					"regression test when the change is more than "+
					"documentation, and a test path with no closing "+
					"keyword when no blocking issue is open.")
		} else {
			fmt.Fprintln(os.Stderr,
				"  fix: make main green, or commit only the fix: "+
					"Fixes #N when a blocking issue is open, a "+
					"regression test when the change is more than "+
					"documentation, and a test path with no closing "+
					"keyword when no blocking issue is open.")
		}
		return 1
	}
	if push {
		fmt.Println("Freeze check passed: the push is allowed, and " +
			"main is green or this push is the fix.")
	} else {
		fmt.Println("Freeze check passed: main is green, or this " +
			"commit is the fix.")
	}
	return 0
}

func parseFreezeArgs(args []string) (bool, string, string, bool) {
	push, hasMessage, hasURL := false, false, false
	message, pushURL := "", ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--push":
			push = true
		case "--message":
			if i+1 >= len(args) {
				return false, "", "", false
			}
			hasMessage = true
			message = args[i+1]
			i++
		case "--url":
			if i+1 >= len(args) {
				return false, "", "", false
			}
			hasURL = true
			pushURL = args[i+1]
			i++
		default:
			return false, "", "", false
		}
	}
	if push && hasMessage {
		return false, "", "", false
	}
	if hasURL && strings.TrimSpace(pushURL) == "" {
		return false, "", "", false
	}
	if !push && (message == "" || hasURL) {
		return false, "", "", false
	}
	return push, message, pushURL, true
}

// heavyScope prints what one heavy run tests, as GitHub step output
// lines (spec 00 §3.9.3).
func heavyScope(root string, args []string) int {
	if len(args) != 3 {
		fmt.Fprintln(os.Stderr,
			"usage: lm-gate heavy-scope EVENT BASE HEAD")
		return 64
	}
	s, err := gate.ScopeHeavy(root, args[0], args[1], args[2])
	if err != nil {
		return fail(err)
	}
	fmt.Print(s.Output())
	return 0
}
