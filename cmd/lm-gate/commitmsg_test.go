// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TC-249: lm-gate commit-msg exits 64 on bad use, 1 on a bad message,
// and 0 on a good one.
func TestCommitMsgCommand(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := write("good", "fix(gate): x\n\nSigned-off-by: A <a@b.invalid>\n")
	bad := write("bad", "Update files\n")
	hash := write("hash", "#Update stuff\n\nfix: x\n\n"+
		"Signed-off-by: A <a@b.invalid>\n")
	for _, c := range []struct {
		args []string
		want int
	}{{nil, 64}, {[]string{good, bad}, 64}, {[]string{bad}, 1},
		{[]string{hash}, 1}, {[]string{good}, 0}} {
		if got := commitMsg(c.args); got != c.want {
			t.Errorf("%v: got %d, want %d", c.args, got, c.want)
		}
	}
}

// fakeGitHub answers the three read-only settings calls; autoMerge sets
// the auto-merge field it returns.
func fakeGitHub(autoMerge bool) func(string) func(...string) ([]byte,
	error) {
	return func(string) func(...string) ([]byte, error) {
		return func(args ...string) ([]byte, error) {
			p := args[len(args)-1]
			switch {
			case strings.HasSuffix(p, "/protection"):
				return []byte(`{"allow_force_pushes":{"enabled":false},` +
					`"allow_deletions":{"enabled":false}}`), nil
			case strings.HasSuffix(p, "/runners"):
				return []byte(`{"total_count":0}`), nil
			}
			if autoMerge {
				return []byte(`{"allow_auto_merge":true}`), nil
			}
			return []byte(`{"allow_auto_merge":false}`), nil
		}
	}
}

// settingsRepo stages every workflow the release gate needs.
func settingsRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, w := range []string{"ci", "security", "heavy", "push-checks",
		"heavy-scans"} {
		writeScope(t, dir, ".github/workflows/"+w+".yml", "on: push\n")
	}
	gitScope(t, dir, "init", "-q")
	gitScope(t, dir, "add", "-A")
	return dir
}

// REQ-00-156: lm-gate github-settings exits 1 outside a repository,
// 1 naming each bad setting, and 0 when every setting is right, also
// through the run dispatch.
func TestGitHubSettingsCommand(t *testing.T) {
	old := ghReader
	t.Cleanup(func() { ghReader = old })
	ghReader = fakeGitHub(false)
	out, code := captureStderr(t, func() int {
		return githubSettings(t.TempDir())
	})
	if code != 1 || !strings.Contains(out, "GATE FAIL") {
		t.Fatalf("a non-repo root: code %d, stderr %q", code, out)
	}
	dir := settingsRepo(t)
	ghReader = fakeGitHub(true)
	out, code = captureStderr(t, func() int { return githubSettings(dir) })
	if code != 1 || !strings.Contains(out, "auto-merge is on") ||
		!strings.Contains(out, "fix:") {
		t.Fatalf("a bad setting: code %d, stderr %q", code, out)
	}
	ghReader = fakeGitHub(false)
	got, code := captureStdout(t, func() int {
		return run([]string{"--root", dir, "github-settings"})
	})
	if code != 0 || !strings.Contains(got, "match ADR-0022") {
		t.Fatalf("good settings: code %d, stdout %q", code, got)
	}
	out, code = captureStderr(t, func() int {
		return run([]string{"--root", dir, "no-such-command"})
	})
	if code != 64 || !strings.Contains(out, "github-settings") {
		t.Fatalf("usage: code %d, stderr %q", code, out)
	}
}
