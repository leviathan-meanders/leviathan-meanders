// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

const mut2HookPath = "plugins/claude-leviathan/hooks/hooks.json"

func mut2OneFinding(t *testing.T, r *Report, path, rule string) {
	t.Helper()
	if len(r.Findings) != 1 {
		t.Fatalf("want exactly one finding, got %+v", r.Findings)
	}
	f := r.Findings[0]
	if f.Path != path || f.Rule != rule {
		t.Fatalf("got %q %q, want %q %q", f.Path, f.Rule, path, rule)
	}
}

func TestMut2LoadPinFileMalformedLineNumber(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := writeAt(t, dir, "plugin-pins.txt",
		pinLine("a/b", "x")+"\nbad line\n")
	_, err := loadPinFile(p)
	want := "plugin-pins.txt:3: malformed pin line"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func TestMut2LoadPinFileDuplicateLineNumber(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := writeAt(t, dir, "plugin-pins.txt",
		pinLine("a/b", "x")+pinLine("a/b", "y"))
	_, err := loadPinFile(p)
	want := "plugin-pins.txt:2: duplicate pin for a/b"
	if err == nil || err.Error() != want {
		t.Fatalf("got %v, want %q", err, want)
	}
}

func TestMut2EmptyPinsWithoutPluginPasses(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt", "")
	if r := runPluginCheck(t, dir); len(r.Findings) != 0 {
		t.Fatalf("empty pins with no plugin must pass: %+v",
			r.Findings)
	}
}

func TestMut2BadHookPinsWithoutPluginFails(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	writeAt(t, vaultPath(dir), "policy/plugin-hook-pins.txt",
		"bad\n")
	r := runPluginCheck(t, dir)
	mut2OneFinding(t, r, "{VAULT}/policy/plugin-hook-pins.txt",
		"plugin-hook-pins.txt:1: malformed pin line")
}

func TestMut2HookWithoutHookPinsNamesHook(t *testing.T) {
	t.Parallel()
	dir := buildFixture(t)
	body := "{}\n"
	writeAt(t, dir, mut2HookPath, body)
	writeAt(t, vaultPath(dir), "policy/plugin-pins.txt",
		pinLine(mut2HookPath, body))
	runGit(t, dir, "add", "-A")
	r := runPluginCheck(t, dir)
	mut2OneFinding(t, r, mut2HookPath,
		"Claude plugin hook is not owner-pinned")
}

func TestMut2ReadFreezeChangePushWithoutCommit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q")
	_, _, _, err := readFreezeChange(dir, "", true)
	want := "cannot read the pushed commit message: "
	if err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Fatalf("got %v, want prefix %q", err, want)
	}
}

func TestMut2FetchFreezeMainKeepsStderr(t *testing.T) {
	t.Parallel()
	dir := freezeRepo(t)
	missing := filepath.ToSlash(filepath.Join(t.TempDir(), "none.git"))
	runGit(t, dir, "remote", "set-url", "--push", "origin", missing)
	err := fetchFreezeMain(context.Background(), dir,
		"refs/lm-mut2/main")
	// Git translates its own "fatal:" prefix, so only the gate's part
	// is fixed; git's stderr follows it, never the generic message.
	want := "the freeze cannot read GitHub: origin/main: "
	if err == nil || !strings.HasPrefix(err.Error(), want) ||
		len(err.Error()) == len(want) ||
		strings.Contains(err.Error(), "the command failed") {
		t.Fatalf("got %v, want prefix %q with git stderr", err, want)
	}
}
