// SPDX-License-Identifier: Apache-2.0
package gate

import "testing"

// TestHooksMisc2LastSeg pins the cut after "$(": at index 0 and after
// separators, so a changed ">= 0", "+ 2", or "> cut" shows up.
func TestHooksMisc2LastSeg(t *testing.T) {
	cases := map[string]string{
		"$(git config ": "git config ",
		"a;b;$(config":  "config",
		"a;b config":    "b config",
		"plain config":  "plain config",
	}
	for in, want := range cases {
		if got := lastHooksPathSeg(in); got != want {
			t.Errorf("lastHooksPathSeg(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestHooksMisc2ReadBadLine pins the 1-based line of a refused depth.
func TestHooksMisc2ReadBadLine(t *testing.T) {
	keys, bad := readLefthook([]string{"  a:"})
	if keys != nil || bad != 1 {
		t.Fatalf("first line: keys %v, bad %d, want nil, 1", keys, bad)
	}
	keys, bad = readLefthook([]string{"pre-commit:", "      x:"})
	if keys != nil || bad != 2 {
		t.Fatalf("second line: keys %v, bad %d, want nil, 2", keys, bad)
	}
	// A repeated key is refused on its own 1-based line.
	keys, bad = readLefthook([]string{"pre-commit:", "pre-commit:"})
	if keys != nil || bad != 2 {
		t.Fatalf("repeated key: keys %v, bad %d, want nil, 2", keys, bad)
	}
}

// TestHooksMisc2SameCommand allows the hook's one command name again
// and refuses a second, different name.
func TestHooksMisc2SameCommand(t *testing.T) {
	cmds := map[string]string{"pre-commit": "gate"}
	same := lhKey{path: []string{"pre-commit", "commands", "gate"}}
	if !lefthookKeyOK(same, cmds) {
		t.Fatal("the same command name was refused")
	}
	other := lhKey{path: []string{"pre-commit", "commands", "other"}}
	if lefthookKeyOK(other, cmds) {
		t.Fatal("a second command name was allowed")
	}
	if cmds["pre-commit"] != "gate" {
		t.Fatalf("cmds = %v, want gate kept", cmds)
	}
}

// TestHooksMisc2HiddenFlagShort reads the shortest plain record.
func TestHooksMisc2HiddenFlagShort(t *testing.T) {
	p, hidden := hiddenFlag("H a")
	if p != "a" || hidden {
		t.Fatalf("hiddenFlag(%q) = %q, %v, want a, false", "H a", p, hidden)
	}
	p, hidden = hiddenFlag("S a")
	if p != "a" || !hidden {
		t.Fatalf("hiddenFlag(%q) = %q, %v, want a, true", "S a", p, hidden)
	}
}

// TestHooksMisc2Messages pins the cat values byte for byte.
func TestHooksMisc2Messages(t *testing.T) {
	want := "this script, workflow, or tool config is not approved by " +
		"the owner"
	if unpinnedMsg != want {
		t.Fatalf("unpinnedMsg = %q", unpinnedMsg)
	}
	keys := "ABCDEFGHIJKLMNOPQRSTUVWXYZ" +
		"abcdefghijklmnopqrstuvwxyz0123456789_-"
	if bareKeyChars != keys {
		t.Fatalf("bareKeyChars = %q", bareKeyChars)
	}
}
