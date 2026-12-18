// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// ghSettingsReader runs one read-only gh call; tests replace it.
type ghSettingsReader func(args ...string) ([]byte, error)

// requiredWorkflows must be in the tree the release is cut from.
var requiredWorkflows = []string{".github/workflows/ci.yml",
	".github/workflows/security.yml", ".github/workflows/heavy.yml",
	".github/workflows/push-checks.yml",
	".github/workflows/heavy-scans.yml"}

// codeOwnersPaths are the places GitHub reads a CODEOWNERS file from.
var codeOwnersPaths = []string{"CODEOWNERS", ".github/CODEOWNERS",
	"docs/CODEOWNERS"}

// The fields are pointers so a field GitHub leaves out (for example
// when the token has no admin rights) reads as nil, never as a quiet
// false or 0: a missing value is a problem, not a pass.
type ghToggle struct {
	Enabled *bool `json:"enabled"`
}

type ghProtection struct {
	AllowForcePushes *ghToggle `json:"allow_force_pushes"`
	AllowDeletions   *ghToggle `json:"allow_deletions"`
}

type ghRepoSettings struct {
	AllowAutoMerge *bool `json:"allow_auto_merge"`
}

type ghRunners struct {
	TotalCount *int `json:"total_count"`
}

// toggleProblem names a protection toggle that is on or unreadable.
func toggleProblem(t *ghToggle, name, on string) []string {
	if t == nil || t.Enabled == nil {
		return []string{"cannot read the " + name + " setting of main"}
	}
	if *t.Enabled {
		return []string{on}
	}
	return nil
}

// CheckGitHubSettings reads the repository settings with gh, read
// only, and returns every problem in plain English (spec 00 §3.9.2,
// REQ-00-156, ADR-0022, gate import row 30): main must block
// force-push and deletion, auto-merge must be off, no self-hosted
// runner may be registered, the five workflows in requiredWorkflows
// must be in the tree, and no CODEOWNERS file may exist. A read that
// fails, or an answer that leaves a setting out, is a problem: the
// check fails closed. GitHub cannot switch off every merge method,
// so the merge button stays a process rule (rulebook section 13.1).
func CheckGitHubSettings(idx *Index, read ghSettingsReader) []string {
	var bad []string
	var prot ghProtection
	if err := ghJSON(read, &prot, "api",
		"repos/{owner}/{repo}/branches/main/protection"); err != nil {
		bad = append(bad, "cannot read the branch protection of main "+
			"(is it on?): "+err.Error())
	} else {
		bad = append(bad, toggleProblem(prot.AllowForcePushes,
			"force-push", "main allows force-push")...)
		bad = append(bad, toggleProblem(prot.AllowDeletions,
			"deletion", "main allows deletion")...)
	}
	var repo ghRepoSettings
	if err := ghJSON(read, &repo, "api", "repos/{owner}/{repo}"); err != nil {
		bad = append(bad, "cannot read the repository settings: "+
			err.Error())
	} else if repo.AllowAutoMerge == nil {
		bad = append(bad, "cannot read the auto-merge setting "+
			"(does the token have admin rights?)")
	} else if *repo.AllowAutoMerge {
		bad = append(bad, "auto-merge is on")
	}
	var run ghRunners
	if err := ghJSON(read, &run, "api",
		"repos/{owner}/{repo}/actions/runners"); err != nil {
		bad = append(bad, "cannot read the runners: "+err.Error())
	} else if run.TotalCount == nil {
		bad = append(bad, "cannot read the runner count")
	} else if *run.TotalCount != 0 {
		bad = append(bad, fmt.Sprintf("%d self-hosted runner(s) are "+
			"registered", *run.TotalCount))
	}
	for _, w := range requiredWorkflows {
		if _, ok := idx.SHAs[w]; !ok {
			bad = append(bad, "the workflow "+w+" is missing")
		}
	}
	for p := range idx.SHAs {
		for _, c := range codeOwnersPaths {
			if strings.EqualFold(p, c) {
				bad = append(bad, "a CODEOWNERS file exists: "+p)
			}
		}
	}
	return bad
}

// ghJSON runs one gh read and decodes its JSON into v.
func ghJSON(read ghSettingsReader, v any, args ...string) error {
	out, err := read(args...)
	if err != nil {
		return err
	}
	return json.Unmarshal(out, v)
}

// GitHubSettingsReader is the real reader: gh in root, bounded by the
// freeze timeout.
func GitHubSettingsReader(root string) ghSettingsReader {
	return func(args ...string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(context.Background(),
			freezeTimeout)
		defer cancel()
		return ghRead(ctx, root, args...)
	}
}
