// Copyright 2026 The Leviathan Meanders Authors
// SPDX-License-Identifier: Apache-2.0

package coord

import (
	"errors"
	"strings"
	"testing"
)

// okTree is the one tree the test proof accepts as fully passed.
var okTree = strings.Repeat("ab", 32)

// passedTree stands in for the signed Tier 2 stamp check.
func passedTree(tree string) error {
	if tree != okTree {
		return errors.New("no Tier 2 stamp for this tree")
	}
	return nil
}

// TC-276: a done with no tree, a bad tree, or a tree with no passing
// full test run is refused and the task stays claimed; a done with a
// passing run is kept and noted.
func TestDoneNeedsFullTestRun(t *testing.T) {
	r := claimed(t)
	other := strings.Repeat("cd", 32)
	for _, tree := range []string{"", "ABC", okTree[:40], other} {
		r.no(t, Request{Op: "done", Agent: "w1", Task: "T1",
			Tree: tree}, "only after a full test run passes")
	}
	r.no(t, Request{Op: "done", Agent: "w1", Task: "T1", Tree: other},
		"no Tier 2 stamp for this tree")
	if s := r.b.st.Tasks[0].State; s != StateClaimed {
		t.Fatalf("a refused done changed the state to %s", s)
	}
	rep := r.ok(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree})
	notes := rep.Task.Notes
	if rep.Task.State != StateDone || len(notes) == 0 ||
		!strings.Contains(notes[len(notes)-1].Text, okTree) {
		t.Fatalf("done must be kept and name the tree: %+v", rep.Task)
	}
}

// TC-276: a board with no proof check set refuses every done.
func TestDoneFailsClosedWithoutProof(t *testing.T) {
	r := claimed(t)
	r.b.SetTestProof(nil)
	r.no(t, Request{Op: "done", Agent: "w1", Task: "T1", Tree: okTree},
		"only after a full test run passes")
}
