// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeGit answers each git call by its first two args. A key in
// code fails with that exit code.
type fakeGit struct {
	out  map[string]string
	fail map[string]bool
	code map[string]int
}

// codeErr is a failure that carries a git exit code.
type codeErr int

func (c codeErr) Error() string { return "exit " + strconv.Itoa(int(c)) }

func (c codeErr) ExitCode() int { return int(c) }

func (f fakeGit) run(root string, args ...string) ([]byte, error) {
	key := strings.Join(args[:2], " ")
	if f.fail[key] {
		return nil, errors.New("boom " + key)
	}
	if c, ok := f.code[key]; ok {
		return nil, codeErr(c)
	}
	return []byte(f.out[key]), nil
}

func verifyView() View {
	return View{
		Locks: map[string]Lock{LockCommit: {Holder: "ann"}},
		Tasks: []Task{
			{ID: "T1", State: StateClaimed, Owner: "ann",
				Paths: []string{"docs/a.md", "src/"}},
			{ID: "T2", State: StateDone, Owner: "bob",
				Paths: []string{"lib/"}},
			{ID: "T3", State: StateOpen, Owner: "",
				Paths: []string{"open/"}},
			{ID: "T4", State: StateCommitted, Owner: "ann",
				Paths: []string{"old/"}},
			{ID: "T5", State: StateDone, Owner: "ann",
				Paths: []string{"done/"}},
			{ID: "T6", State: StateBlocked, Owner: "ann",
				Paths: []string{"held/"}},
		},
	}
}

// verifyCase is one VerifyStaged table row.
type verifyCase struct {
	name  string
	agent string
	out   map[string]string
	fail  map[string]bool
	code  map[string]int
	want  string
}

const mb = "merge-base --is-ancestor"

func verifyCases() []verifyCase {
	many := strings.Repeat("x/y\x00", 25)
	staged := map[string]string{"diff --cached": "docs/a.md\x00"}
	return []verifyCase{
		{"no lock", "bob", nil, nil, nil, "take the commit lock first"},
		{"ok", "ann", map[string]string{
			"diff --cached": "docs/a.md\x00src/b.go\x00done/c\x00"},
			nil, nil, ""},
		{"nothing", "ann", nil, nil, nil, "nothing is staged"},
		{"outside", "ann", map[string]string{
			"diff --cached": "old/x\x00"}, nil, nil,
			"staged path old/x is outside your claims"},
		{"blocked", "ann", map[string]string{
			"diff --cached": "held/x\x00"}, nil, nil,
			"staged path held/x is outside your claims"},
		{"many outside", "ann", map[string]string{
			"diff --cached": many}, nil, nil, "and 5 more"},
		{"mine dirty", "ann", map[string]string{
			"diff --cached":    "docs/a.md\x00",
			"diff --name-only": "src/c.go\x00"}, nil, nil,
			"unstaged edit or untracked file src/c.go"},
		{"untracked outside", "ann", map[string]string{
			"diff --cached":     "docs/a.md\x00",
			"ls-files --others": "notes/x\x00"}, nil, nil,
			"untracked file notes/x; to keep this checkout clean"},
		{"other claim dirty", "ann", map[string]string{
			"diff --cached":     "docs/a.md\x00",
			"ls-files --others": "lib/new.go\x00"}, nil, nil,
			"stage it (if claimed) or move it aside"},
		{"staged fails", "ann", nil,
			map[string]bool{"diff --cached": true}, nil, "boom"},
		{"diff fails", "ann", staged,
			map[string]bool{"diff --name-only": true}, nil, "boom"},
		{"ls fails", "ann", staged,
			map[string]bool{"ls-files --others": true}, nil, "boom"},
		{"behind", "ann", staged, nil, map[string]int{mb: 1},
			"your clone is behind origin/main; fix: git pull " +
				"--rebase"},
		{"merge-base broken", "ann", staged, nil,
			map[string]int{mb: 128},
			"cannot compare HEAD with origin/main: exit 128"},
		{"merge-base error", "ann", staged,
			map[string]bool{mb: true}, nil,
			"cannot compare HEAD with origin/main: boom"},
	}
}

func TestVerifyStaged(t *testing.T) {
	for _, tc := range verifyCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := fakeGit{out: tc.out, fail: tc.fail, code: tc.code}
			err := VerifyStaged(".", tc.agent, verifyView(), g.run)
			checkErr(t, err, tc.want)
		})
	}
}

func checkErr(t *testing.T, err error, want string) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error %v, want it to contain %q", err, want)
	}
}

func TestDefaultGitRepo(t *testing.T) {
	root := t.TempDir()
	if _, err := DefaultGit(root, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	f := filepath.Join(root, "a.txt")
	if err := os.WriteFile(f, []byte("hi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := DefaultGit(root, "add", "a.txt"); err != nil {
		t.Fatalf("git add: %v", err)
	}
	out, err := DefaultGit(root, "diff", "--cached", "--name-only",
		"-z", "--no-renames")
	if err != nil {
		t.Fatalf("git diff: %v", err)
	}
	if got := splitZ(out); len(got) != 1 || got[0] != "a.txt" {
		t.Fatalf("staged = %q, want [a.txt]", got)
	}
}

// TestDefaultGitExitCode checks that DefaultGit keeps git's exit
// code, so checkUpToDate can tell "behind" (exit 1) from a fault.
func TestDefaultGitExitCode(t *testing.T) {
	root := t.TempDir()
	if _, err := DefaultGit(root, "init", "-q"); err != nil {
		t.Fatalf("git init: %v", err)
	}
	_, err := DefaultGit(root, "config", "--get", "lm.missing")
	var ec exitCoder
	if !errors.As(err, &ec) || ec.ExitCode() != 1 {
		t.Fatalf("want exit code 1 kept, got %v", err)
	}
	err = checkUpToDate(root, DefaultGit)
	if err == nil || !strings.Contains(err.Error(), "cannot compare") {
		t.Fatalf("want a fault without origin/main, got %v", err)
	}
}

func TestDefaultGitFails(t *testing.T) {
	root := t.TempDir()
	long := strings.Repeat("z", 5000)
	_, err := DefaultGit(root, long)
	if err == nil || !strings.Contains(err.Error(), "failed") {
		t.Fatalf("want a failure, got %v", err)
	}
	if len(err.Error()) > 2*maxGitErr+len(long)+200 {
		t.Fatalf("stderr was not capped: %d bytes", len(err.Error()))
	}
}

func TestDefaultGitTimeout(t *testing.T) {
	old := gitTimeout
	gitTimeout = time.Nanosecond
	defer func() { gitTimeout = old }()
	_, err := DefaultGit(t.TempDir(), "status")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("want a timeout, got %v", err)
	}
}

// TestCheckInsideExactCap names exactly maxListed outside paths with
// no "more" note, and adds the note at one past the cap (issue #20).
func TestCheckInsideExactCap(t *testing.T) {
	staged := make([]string, maxListed)
	for i := range staged {
		staged[i] = "out/f" + strconv.Itoa(i)
	}
	err := checkInside(staged, []string{"in"})
	if err == nil || strings.Contains(err.Error(), "more") {
		t.Fatalf("at the cap: %v", err)
	}
	err = checkInside(append(staged, "out/x"), []string{"in"})
	if err == nil || !strings.Contains(err.Error(), "; and 1 more") {
		t.Fatalf("past the cap: %v", err)
	}
}

// TestGitTimedOutNamesSeconds names the limit in whole seconds.
func TestGitTimedOutNamesSeconds(t *testing.T) {
	old := gitTimeout
	t.Cleanup(func() { gitTimeout = old })
	gitTimeout = 2 * time.Second
	err := gitTimedOut([]string{"status"})
	if err == nil ||
		!strings.Contains(err.Error(), "after 2 s: git status") {
		t.Fatalf("gitTimedOut = %v", err)
	}
}
