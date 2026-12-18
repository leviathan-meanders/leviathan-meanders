// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A commit-msg hook runs the pinned blob, never the worktree script.
func TestCommitMsgHookRunsPinnedBlob(t *testing.T) {
	t.Parallel()
	dir := commitMsgRepo(t, "exit 0\n")
	writeAt(t, dir, "scripts/gate.sh",
		"#!/bin/bash\ntouch ran-gate\nexit 9\n")
	msg := messageFile(t, "feat: x\n")
	if out, code := runHook(t, dir, "commit-msg",
		[]string{msg}, ""); code != 0 {
		t.Fatalf("want the pinned blob to pass, got %d: %s", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran-gate")); err == nil {
		t.Fatal("the hook ran the worktree script")
	}
}

// A pre-push hook runs the pinned gate and Tier 2 scripts.
func TestPrePushHookRunsPinnedBlobs(t *testing.T) {
	t.Parallel()
	dir := prePushFreezeRepo(t, "exit 0")
	writeAt(t, dir, "scripts/gate.sh",
		"#!/bin/bash\ntouch ran-gate\nexit 9\n")
	writeAt(t, dir, "scripts/tier2.sh",
		"#!/bin/bash\ntouch ran-tier2\nexit 9\n")
	writeAt(t, dir, "scripts/watch-run.sh",
		"#!/bin/bash\ntouch ran-watch\nexit 9\n")
	runGit(t, dir, "update-index", "--assume-unchanged",
		"scripts/gate.sh", "scripts/tier2.sh", "scripts/watch-run.sh")
	head := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	zero := strings.Repeat("0", len(head))
	log := filepath.Join(t.TempDir(), "args.log")
	t2 := filepath.Join(t.TempDir(), "tier2.log")
	main := "refs/heads/main " + head + " refs/heads/main " + zero + "\n"
	out, code := runHook(t, dir, "pre-push", []string{"origin", "x"},
		main, "LOG="+log, "T2LOG="+t2)
	if code != 0 {
		t.Fatalf("want the pinned blobs to pass, got %d: %s", code, out)
	}
	for _, name := range []string{"ran-gate", "ran-tier2", "ran-watch"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Fatalf("the hook ran the worktree %s", name)
		}
	}
	if data, err := os.ReadFile(log); err != nil ||
		!strings.Contains(string(data), "freeze --push") {
		t.Fatalf("the pinned gate did not run: %v %s", err, data)
	}
	if data, err := os.ReadFile(t2); err != nil ||
		!strings.Contains(string(data), "tier2") {
		t.Fatalf("the pinned Tier 2 did not run: %v %s", err, data)
	}
}
