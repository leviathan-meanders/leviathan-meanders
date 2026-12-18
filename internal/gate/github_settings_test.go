// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"errors"
	"strings"
	"testing"
)

// settingsGH answers each gh api path from a map; a missing path fails.
func settingsGH(answers map[string]string) ghSettingsReader {
	return func(args ...string) ([]byte, error) {
		a, ok := answers[args[len(args)-1]]
		if !ok {
			return nil, errors.New("HTTP 404")
		}
		return []byte(a), nil
	}
}

// ghProtPath is the gh api path of the main branch protection.
const ghProtPath = "repos/{owner}/{repo}/branches/main/protection"

func goodGHIndex() *Index {
	idx := &Index{SHAs: map[string]string{}}
	for _, w := range requiredWorkflows {
		idx.SHAs[w] = "x"
	}
	return idx
}

func goodGHAnswers() map[string]string {
	return map[string]string{
		"repos/{owner}/{repo}/branches/main/protection": `{
			"allow_force_pushes":{"enabled":false},
			"allow_deletions":{"enabled":false}}`,
		"repos/{owner}/{repo}":                 `{"allow_auto_merge":false}`,
		"repos/{owner}/{repo}/actions/runners": `{"total_count":0}`,
	}
}

// TC-256, REQ-00-156: correct settings pass; each wrong setting, a
// missing protection, a failed read, a setting GitHub left out, a
// missing workflow, and a CODEOWNERS file are named.
func TestCheckGitHubSettings(t *testing.T) {
	t.Parallel()
	if bad := CheckGitHubSettings(goodGHIndex(),
		settingsGH(goodGHAnswers())); len(bad) != 0 {
		t.Fatalf("good settings: %v", bad)
	}
	for want, change := range ghSettingsCases() {
		a, idx := goodGHAnswers(), goodGHIndex()
		change(a, idx)
		bad := CheckGitHubSettings(idx, settingsGH(a))
		if len(bad) != 1 || !strings.Contains(bad[0], want) {
			t.Errorf("%s: got %v", want, bad)
		}
	}
}

// ghSettingsCases maps each expected problem to the change that
// causes it, starting from the good answers and index.
func ghSettingsCases() map[string]func(map[string]string, *Index) {
	return map[string]func(map[string]string, *Index){
		"allows force-push": func(a map[string]string, _ *Index) {
			a[ghProtPath] = `{"allow_force_pushes":{"enabled":true},
				"allow_deletions":{"enabled":false}}`
		},
		"allows deletion": func(a map[string]string, _ *Index) {
			a[ghProtPath] = `{"allow_force_pushes":{"enabled":false},
				"allow_deletions":{"enabled":true}}`
		},
		"cannot read the force-push": func(a map[string]string,
			_ *Index) {
			a[ghProtPath] = `{"allow_deletions":{"enabled":false}}`
		},
		"cannot read the deletion": func(a map[string]string, _ *Index) {
			a[ghProtPath] = `{"allow_force_pushes":{"enabled":false},
				"allow_deletions":{}}`
		},
		"cannot read the repository settings": func(
			a map[string]string, _ *Index) {
			delete(a, "repos/{owner}/{repo}")
		},
		"cannot read the auto-merge": func(a map[string]string,
			_ *Index) {
			a["repos/{owner}/{repo}"] = `{"name":"x"}`
		},
		"cannot read the runner count": func(a map[string]string,
			_ *Index) {
			a["repos/{owner}/{repo}/actions/runners"] = `{}`
		},
		"is it on?": func(a map[string]string, _ *Index) {
			delete(a, "repos/{owner}/{repo}/branches/main/protection")
		},
		"auto-merge is on": func(a map[string]string, _ *Index) {
			a["repos/{owner}/{repo}"] = `{"allow_auto_merge":true}`
		},
		"self-hosted": func(a map[string]string, _ *Index) {
			a["repos/{owner}/{repo}/actions/runners"] = `{"total_count":1}`
		},
		"cannot read the runners": func(a map[string]string, _ *Index) {
			a["repos/{owner}/{repo}/actions/runners"] = `not json`
		},
		"heavy-scans.yml is missing": func(_ map[string]string,
			i *Index) {
			delete(i.SHAs, ".github/workflows/heavy-scans.yml")
		},
		"CODEOWNERS file exists": func(_ map[string]string, i *Index) {
			i.SHAs[".github/codeowners"] = "x"
		},
	}
}
