// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"strings"
	"testing"
	"time"
)

// claimed returns a started rig with task T1 claimed by w1 on
// docs/a.md.
func claimed(t *testing.T) *rig {
	t.Helper()
	r := start(t)
	id := r.add(t, "a")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: id,
		Paths: []string{"docs/a.md"}})
	return r
}

func TestClaimRefusals(t *testing.T) {
	r := claimed(t)
	b2 := r.add(t, "b")
	many := make([]string, MaxPaths+1)
	for i := range many {
		many[i] = "x"
	}
	cases := []struct {
		agent, task string
		paths       []string
		want        string
	}{
		{"w2", "T99", []string{"a"}, `no task "T99"`},
		{"w2", "T1", []string{"a"}, "task T1 is claimed, not open"},
		{"w2", b2, nil, "1 to 64 paths"},
		{"w2", b2, many, "1 to 64 paths"},
		{"w2", b2, []string{"/abs"}, ""},
		{"w2", b2, []string{"CLAUDE.md"}, "is protected"},
		{"w2", b2, []string{"docs/"}, `overlaps "docs/a.md", ` +
			"claimed by agent w1 for task T1"},
	}
	for _, c := range cases {
		r.no(t, Request{Op: "claim", Agent: c.agent, Task: c.task,
			Paths: c.paths}, c.want)
	}
}

func TestClaimAllowed(t *testing.T) {
	r := claimed(t)
	b2, c3 := r.add(t, "b"), r.add(t, "c")
	rep := r.ok(t, Request{Op: "claim", Agent: "w1", Task: b2,
		Paths: []string{"docs/"}})
	if rep.Task.Owner != "w1" || rep.Task.State != StateClaimed ||
		!rep.Task.Lease.Equal(r.now.Add(ClaimLease)) {
		t.Fatalf("task = %+v", rep.Task)
	}
	r.ok(t, Request{Op: "claim", Agent: "boss", Task: c3,
		Paths: []string{"CLAUDE.md"}})
	r.ok(t, Request{Op: "release", Agent: "w1", Task: "T1"})
	d4 := r.add(t, "d")
	r.no(t, Request{Op: "claim", Agent: "w2", Task: d4,
		Paths: []string{"docs/a.md"}}, "claimed by agent w1 for task T2")
}

func TestTake(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "take", Agent: "w2", Task: "T9"}, "no task")
	r.no(t, Request{Op: "take", Agent: "w2", Task: "T1"},
		"task T1 is claimed, not done")
	r.ok(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree})
	r.no(t, Request{Op: "take", Agent: "w1", Task: "T1"},
		"already yours")
	r.now = r.now.Add(time.Minute)
	rep := r.ok(t, Request{Op: "take", Agent: "w2", Task: "T1"})
	n := rep.Task.Notes
	// n[0] is the done note naming the passed tree (REQ-00-169).
	if rep.Task.Owner != "w2" || len(n) != 2 ||
		n[1].Text != "taken from w1; w1: discard these edits in "+
			"your clone (git restore --staged --worktree on the "+
			"paths) before your next pull" ||
		!rep.Task.Lease.Equal(r.now.Add(ClaimLease)) {
		t.Fatalf("task = %+v", rep.Task)
	}
}

func TestDone(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree,
		Text: strings.Repeat("x", MaxNote+1)}, "at most 8192 bytes")
	rep := r.ok(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree,
		Text: "ready"})
	if rep.Task.State != StateDone || len(rep.Task.Notes) != 2 {
		t.Fatalf("task = %+v", rep.Task)
	}
	r.no(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree},
		"task T1 is done, not claimed")
	b2 := r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"x.go"}})
	rep = r.ok(t, Request{Op: "done", Agent: "w2", Task: b2,
		Tree: okTree})
	// Only the proof note: an empty done text adds no note of its own.
	if len(rep.Task.Notes) != 1 {
		t.Fatalf("empty done text made a note: %+v", rep.Task.Notes)
	}
}

func TestRelease(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "release", Agent: "w2", Task: "T1"},
		"belongs to w1")
	rep := r.ok(t, Request{Op: "release", Agent: "w1", Task: "T1"})
	if rep.Task.State != StateCommitted || rep.Task.Paths != nil ||
		!rep.Task.Lease.IsZero() {
		t.Fatalf("task = %+v", rep.Task)
	}
	r.no(t, Request{Op: "release", Agent: "w1", Task: "T1"},
		"task T1 is committed, not claimed or done")
}

func TestNote(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "note", Agent: "w2"}, "a text is required")
	r.no(t, Request{Op: "note", Agent: "w2", Task: "T9", Text: "x"},
		"no task")
	rep := r.ok(t, Request{Op: "note", Agent: "w2", Text: "hello"})
	if rep.Task != nil {
		t.Fatalf("board note returned a task: %+v", rep)
	}
	rep = r.ok(t, Request{Op: "note", Agent: "w2", Task: "T1",
		Text: "hi"})
	if len(rep.Task.Notes) != 1 || rep.Task.Notes[0].Agent != "w2" {
		t.Fatalf("notes = %+v", rep.Task.Notes)
	}
	if v := r.b.Snapshot("w2"); len(v.Log) != 1 {
		t.Fatalf("log = %+v", v.Log)
	}
}

func TestStopOps(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "block", Agent: "w1", Task: "T1"},
		"a text is required")
	r.no(t, Request{Op: "fail", Agent: "w1", Task: "T1"},
		"a text is required")
	rep := r.ok(t, Request{Op: "block", Agent: "w1", Task: "T1",
		Text: "need the owner"})
	if rep.Task.State != StateBlocked || rep.Task.Owner != "w1" ||
		len(rep.Task.Paths) != 1 || !rep.Task.Lease.IsZero() {
		t.Fatalf("task = %+v", rep.Task)
	}
	rep = r.ok(t, Request{Op: "fail", Agent: "boss", Task: "T1",
		Text: "gave up"})
	if rep.Task.State != StateFailed || len(rep.Task.Notes) != 2 ||
		rep.Task.Paths != nil {
		t.Fatalf("task = %+v", rep.Task)
	}
	r.no(t, Request{Op: "cancel", Agent: "boss", Task: "T1"},
		"task T1 is failed, not open, claimed, done or blocked")
	b2 := r.add(t, "b")
	r.no(t, Request{Op: "cancel", Agent: "w1", Task: b2},
		"has no owner")
	rep = r.ok(t, Request{Op: "cancel", Agent: "boss", Task: b2})
	if rep.Task.State != StateCancelled || len(rep.Task.Notes) != 0 {
		t.Fatalf("task = %+v", rep.Task)
	}
}

func TestHeartbeat(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.now = r.now.Add(10 * time.Minute)
	r.ok(t, Request{Op: "heartbeat", Agent: "w1"})
	r.ok(t, Request{Op: "heartbeat", Agent: "w2"})
	want := r.now.Add(ClaimLease)
	if !r.b.st.Tasks[0].Lease.Equal(want) ||
		!r.b.st.Locks[LockCommit].Lease.Equal(r.now.Add(CommitLease)) {
		t.Fatalf("leases not renewed: %+v %+v", r.b.st.Tasks[0],
			r.b.st.Locks[LockCommit])
	}
}

func TestLockCommit(t *testing.T) {
	r := claimed(t)
	b2 := r.add(t, "b")
	r.no(t, Request{Op: "lock", Agent: "w2", Lock: LockCommit},
		"claim a task before you take the commit lock")
	r.no(t, Request{Op: "lock", Agent: "w1", Lock: "door"},
		`unknown lock "door"; use commit or test`)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"b.go"}})
	r.no(t, Request{Op: "lock", Agent: "w2", Lock: LockCommit},
		"the commit lock is held by w1 until 2026-12-15T09:15:00Z")
	r.now = r.now.Add(time.Minute)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	l := r.b.st.Locks[LockCommit]
	if !l.Lease.Equal(r.now.Add(CommitLease)) || l.Dur != CommitLease {
		t.Fatalf("lock = %+v", l)
	}
	if v := r.b.Snapshot("w2"); v.Locks[LockCommit].Holder != "w1" {
		t.Fatalf("view locks = %+v", v.Locks)
	}
}

func TestLockTest(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 60},
		"take the commit lock first")
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	for _, h := range []int{0, maxHard + 1} {
		r.no(t, Request{Op: "lock", Agent: "w1", Lock: LockTest,
			Hard: h}, "1 to 86400 seconds")
	}
	for _, h := range []int{1, maxHard} {
		r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest,
			Hard: h})
		want := time.Duration(h)*time.Second + TestExtra
		l := r.b.st.Locks[LockTest]
		if l.Dur != want || !l.Lease.Equal(r.now.Add(want)) {
			t.Fatalf("hard %d: test lock = %+v", h, l)
		}
		r.ok(t, Request{Op: "unlock", Agent: "w1", Lock: LockTest})
	}
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 600})
	l := r.b.st.Locks[LockTest]
	if l.Dur != 10*time.Minute+TestExtra {
		t.Fatalf("test lock = %+v", l)
	}
	r.b.st.Locks[LockTest] = &Lock{Holder: "w2",
		Lease: r.now.Add(time.Hour), Dur: time.Hour}
	r.no(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 60},
		"the test lock is held by w2")
}

func TestUnlock(t *testing.T) {
	r := claimed(t)
	r.no(t, Request{Op: "unlock", Agent: "w1", Lock: "door"},
		"unknown lock")
	r.no(t, Request{Op: "unlock", Agent: "w1", Lock: LockCommit},
		"the commit lock is not held")
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 60})
	r.no(t, Request{Op: "unlock", Agent: "w2", Lock: LockCommit},
		"the commit lock belongs to w1")
	r.ok(t, Request{Op: "unlock", Agent: "w1", Lock: LockTest})
	if !r.b.holds(LockCommit, "w1") || len(r.b.st.Locks) != 1 {
		t.Fatalf("locks = %+v", r.b.st.Locks)
	}
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 60})
	r.ok(t, Request{Op: "unlock", Agent: "w1", Lock: LockCommit})
	if len(r.b.st.Locks) != 0 {
		t.Fatalf("commit unlock kept locks: %+v", r.b.st.Locks)
	}
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.b.st.Locks[LockTest] = &Lock{Holder: "w2",
		Lease: r.now.Add(time.Hour), Dur: time.Hour}
	r.ok(t, Request{Op: "unlock", Agent: "w1", Lock: LockCommit})
	if !r.b.holds(LockTest, "w2") {
		t.Fatal("commit unlock freed another agent's test lock")
	}
}

func TestExpire(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.b.st.Locks["old"] = &Lock{Holder: "w2", Lease: r.now}
	saves := r.saves
	r.now = r.now.Add(ClaimLease + time.Second)
	r.no(t, Request{Op: "dance", Agent: "w2"}, "unknown op")
	if r.saves != saves+1 {
		t.Fatalf("expiry did not save: %d -> %d", saves, r.saves)
	}
	tk := r.b.st.Tasks[0]
	if tk.State != StateOpen || tk.Owner != "" || tk.Paths != nil ||
		!tk.Lease.IsZero() || len(tk.Notes) != 1 ||
		tk.Notes[0].Agent != serverAgent || tk.Notes[0].Text !=
		"lease ran out: agent w1 went silent; task reopened" {
		t.Fatalf("task = %+v", tk)
	}
	lg := r.b.st.Log
	if len(r.b.st.Locks) != 0 || len(lg) != 2 ||
		lg[0].Text != "lock commit freed: agent w1 went silent" ||
		lg[1].Text != "lock old freed: agent w2 went silent" {
		t.Fatalf("locks %+v log %+v", r.b.st.Locks, lg)
	}
}

func TestTakeProtected(t *testing.T) {
	r := start(t)
	id := r.add(t, "gate")
	r.ok(t, Request{Op: "claim", Agent: "boss", Task: id,
		Paths: []string{"docs/x.md", "CLAUDE.md"}})
	r.ok(t, Request{Op: "done", Agent: "boss", Task: id,
		Tree: okTree})
	r.no(t, Request{Op: "take", Agent: "w1", Task: id},
		"task T1 holds protected paths; only the coordinator may "+
			"take it")
	r.b.st.Tasks[0].Owner = "w2"
	rep := r.ok(t, Request{Op: "take", Agent: "boss", Task: id})
	if rep.Task.Owner != "boss" {
		t.Fatalf("task = %+v", rep.Task)
	}
}

func TestLockTestStretchesLeases(t *testing.T) {
	r := claimed(t)
	b2 := r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: b2,
		Paths: []string{"docs/b.md"}})
	r.ok(t, Request{Op: "done", Agent: "w1", Task: b2,
		Tree: okTree})
	c3 := r.add(t, "c")
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: c3,
		Paths: []string{"docs/c.md"}})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest,
		Hard: 3600})
	want := r.now.Add(time.Hour + TestExtra)
	st := r.b.st
	if !st.Locks[LockCommit].Lease.Equal(want) ||
		!st.Tasks[0].Lease.Equal(want) {
		t.Fatalf("leases not stretched: %+v %+v",
			st.Locks[LockCommit], st.Tasks[0])
	}
	if st.Locks[LockCommit].Dur != CommitLease {
		t.Fatalf("commit Dur changed: %+v", st.Locks[LockCommit])
	}
	if !st.Tasks[2].Lease.Equal(r.now.Add(ClaimLease)) {
		t.Fatalf("other agent's lease moved: %+v", st.Tasks[2])
	}
	r.now = r.now.Add(time.Minute)
	r.ok(t, Request{Op: "heartbeat", Agent: "w1"})
	want = r.now.Add(time.Hour + TestExtra)
	if !st.Locks[LockCommit].Lease.Equal(want) ||
		!st.Tasks[0].Lease.Equal(want) {
		t.Fatal("heartbeat did not keep leases with the test lock")
	}
	r.now = want
	r.ok(t, Request{Op: "board", Agent: "w1"})
	if !r.b.holds(LockCommit, "w1") || st.Tasks[0].Owner != "w1" {
		t.Fatal("commit lock or claim expired under the test run")
	}
}

func TestLockTestKeepsLongerLease(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 1})
	if !r.b.st.Locks[LockCommit].Lease.Equal(
		r.now.Add(CommitLease)) {
		t.Fatalf("short test lock shrank the commit lease: %+v",
			r.b.st.Locks[LockCommit])
	}
}

func TestDoneNeverExpires(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree})
	r.now = r.now.Add(24 * time.Hour)
	r.ok(t, Request{Op: "board", Agent: "w2"})
	tk := r.b.st.Tasks[0]
	if tk.State != StateDone || tk.Owner != "w1" ||
		len(tk.Paths) != 1 || len(tk.Notes) != 1 {
		t.Fatalf("done task expired: %+v", tk)
	}
}

func TestLeaseBoundary(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.now = r.now.Add(ClaimLease)
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if r.b.st.Tasks[0].State != StateClaimed ||
		!r.b.holds(LockCommit, "w1") {
		t.Fatal("a lease equal to now must still be live")
	}
	r.now = r.now.Add(time.Nanosecond)
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if r.b.st.Tasks[0].State != StateOpen ||
		r.b.holds(LockCommit, "w1") {
		t.Fatal("a lease 1ns before now must be expired")
	}
}
