// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"

	"leviathan-meanders/internal/gate"
)

// needed prints the domain-scoped skills required for the staged
// index, or all 52 skills when --full is passed (spec 00 §3.2). With
// --paths it prints each reviewer's own paths instead (REQ-00-133).
func needed(root string, args []string) int {
	full, paths := false, false
	for _, a := range args {
		switch {
		case a == "--full" && !full:
			full = true
		case a == "--paths" && !paths:
			paths = true
		default:
			fmt.Fprintln(os.Stderr,
				"usage: lm-gate needed [--full] [--paths]")
			return 64
		}
	}
	idx, err := gate.LoadIndex(root)
	if err != nil {
		return fail(err)
	}
	if paths {
		fmt.Print(gate.FormatNeededPaths(gate.NeededPaths(idx, full)))
		return 0
	}
	fmt.Print(gate.FormatNeeded(gate.NeededSkills(idx, full)))
	return 0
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
