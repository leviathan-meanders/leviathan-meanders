// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"

	"leviathan-meanders/internal/gate"
)

// printUsage prints the lm-gate command list and returns the usage
// exit code. It lives here so main.go stays within 400 lines.
func printUsage() int {
	fmt.Fprintln(os.Stderr,
		"usage: lm-gate [--root DIR] "+
			"check [--ci | --no-compile [--git-dir DIR "+
			"--base REV --head REV] [--report FILE]]|"+
			"sign|verify-head|verify-push|"+
			"verify-commit SHA|commit-msg FILE|github-settings|"+
			"scan|tree|"+
			"needed [--full] [--paths]|freeze|tier2-stamp ...|"+
			"gotest [--tags a,b] [--only DIRS] FILE|"+
			"heavy-scope EVENT BASE HEAD")
	return 64
}

// commitMsg checks a commit message file: a Conventional Commits
// subject of at most 72 characters and a sign-off (spec 00
// REQ-00-147). The commit-msg hook runs it before the freeze check.
func commitMsg(args []string) int {
	if len(args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: lm-gate commit-msg FILE")
		return 64
	}
	if err := gate.CheckCommitMessageFile(args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		fmt.Fprintln(os.Stderr, "  fix: write type(scope): text in "+
			"72 characters or less, and commit with git commit -s.")
		return 1
	}
	return 0
}

// ghReader builds the read-only gh reader for a root; tests replace it
// so no test calls GitHub.
var ghReader = func(root string) func(...string) ([]byte, error) {
	return gate.GitHubSettingsReader(root)
}

// githubSettings checks the GitHub settings read-only before a
// release (spec 00 REQ-00-156, ADR-0022). Exit 1 names each problem.
func githubSettings(root string) int {
	idx, err := gate.LoadIndex(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %v\n", err)
		return 1
	}
	bad := gate.CheckGitHubSettings(idx, ghReader(root))
	for _, b := range bad {
		fmt.Fprintf(os.Stderr, "GATE FAIL: %s\n", b)
	}
	if len(bad) > 0 {
		fmt.Fprintln(os.Stderr, "  fix: in GitHub settings, protect "+
			"main against force-push and deletion (ADR-0022), turn "+
			"auto-merge off, and remove self-hosted runners; commit any "+
			"missing workflow, and remove any CODEOWNERS file.")
		return 1
	}
	fmt.Println("GitHub settings match ADR-0022.")
	return 0
}
