// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"testing"
	"time"
)

// TestHeartbeatDuringTestRun checks that a heartbeat during a long
// test run keeps the commit lock and claims alive as long as the
// test lock, and that silence then ends all of them together.
func TestHeartbeatDuringTestRun(t *testing.T) {
	r := claimed(t)
	t0 := r.now
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest,
		Hard: 3600})
	r.now = t0.Add(30 * time.Minute)
	r.ok(t, Request{Op: "heartbeat", Agent: "w1"})
	end := r.now.Add(time.Hour + TestExtra)
	st := r.b.st
	if !st.Locks[LockTest].Lease.Equal(end) ||
		!st.Locks[LockCommit].Lease.Equal(end) ||
		!st.Tasks[0].Lease.Equal(end) {
		t.Fatalf("leases %+v %+v %+v", st.Locks[LockTest],
			st.Locks[LockCommit], st.Tasks[0])
	}
	r.now = t0.Add(time.Hour + TestExtra + time.Minute)
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if !r.b.holds(LockCommit, "w1") || st.Tasks[0].Owner != "w1" {
		t.Fatal("commit lock or claim ended before the test lock")
	}
	r.now = end
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if !r.b.holds(LockTest, "w1") || !r.b.holds(LockCommit, "w1") {
		t.Fatal("locks ended before their lease")
	}
	r.now = end.Add(time.Nanosecond)
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if len(r.b.st.Locks) != 0 || r.b.st.Tasks[0].State != StateOpen {
		t.Fatalf("not ended together: %+v %+v", r.b.st.Locks,
			r.b.st.Tasks[0])
	}
}

// TestLockCommitRetake checks that re-taking the commit lock never
// moves its lease earlier and keeps it at least the test lease.
func TestLockCommitRetake(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest,
		Hard: 3600})
	want := r.now.Add(time.Hour + TestExtra)
	r.now = r.now.Add(time.Minute)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	l := r.b.st.Locks[LockCommit]
	if !l.Lease.Equal(want) || l.Dur != CommitLease {
		t.Fatalf("re-take shortened the commit lease: %+v", l)
	}
	l.Lease = r.now
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	if l = r.b.st.Locks[LockCommit]; !l.Lease.Equal(want) {
		t.Fatalf("re-take did not stretch to the test lease: %+v", l)
	}
}

func TestBlockKeepsWork(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "block", Agent: "w1", Task: "T1",
		Text: "need the owner"})
	b2 := r.add(t, "b")
	r.no(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"docs/a.md"}}, "claimed by agent w1 for task T1")
	r.now = r.now.Add(24 * time.Hour)
	if v := r.b.Snapshot("w2"); v.CoreShare != 8 {
		t.Fatalf("CoreShare = %d; want 8", v.CoreShare)
	}
	r.ok(t, Request{Op: "board", Agent: "w2"})
	tk := r.b.st.Tasks[0]
	if tk.State != StateBlocked || tk.Owner != "w1" ||
		len(tk.Paths) != 1 || len(tk.Notes) != 1 {
		t.Fatalf("blocked task expired: %+v", tk)
	}
	for _, who := range []string{"w2", "boss"} {
		r.no(t, Request{Op: "claim", Agent: who, Task: "T1"},
			"task T1 is blocked and kept by w1; only w1 may resume it")
	}
	rep := r.ok(t, Request{Op: "claim", Agent: "w1", Task: "T1"})
	if rep.Task.State != StateClaimed || rep.Task.Owner != "w1" ||
		len(rep.Task.Paths) != 1 || rep.Task.Paths[0] != "docs/a.md" ||
		!rep.Task.Lease.Equal(r.now.Add(ClaimLease)) {
		t.Fatalf("resume = %+v", rep.Task)
	}
}

func TestBlockResumeWithPaths(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "done", Agent: "w1", Task: "T1",
		Tree: okTree})
	r.ok(t, Request{Op: "block", Agent: "w1", Task: "T1", Text: "x"})
	if tk := r.b.st.Tasks[0]; tk.State != StateBlocked ||
		len(tk.Paths) != 1 {
		t.Fatalf("blocked done task = %+v", tk)
	}
	b2 := r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"docs/b.md"}})
	r.no(t, Request{Op: "claim", Agent: "w1", Task: "T1",
		Paths: []string{"docs/b.md"}}, "claimed by agent w2")
	rep := r.ok(t, Request{Op: "claim", Agent: "w1", Task: "T1",
		Paths: []string{"docs/a.md", "docs/c.md"}})
	if len(rep.Task.Paths) != 2 || rep.Task.State != StateClaimed {
		t.Fatalf("resume = %+v", rep.Task)
	}
	r.ok(t, Request{Op: "release", Agent: "w1", Task: "T1"})
	r.no(t, Request{Op: "claim", Agent: "w1", Task: "T1"},
		"task T1 is committed, not open or blocked")
}

func TestTakeBlocked(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "block", Agent: "w1", Task: "T1", Text: "x"})
	r.no(t, Request{Op: "take", Agent: "w2", Task: "T1"},
		"task T1 is blocked; only its owner may resume it (claim), "+
			"or the coordinator may take it")
	r.now = r.now.Add(time.Minute)
	rep := r.ok(t, Request{Op: "take", Agent: "boss", Task: "T1"})
	n := rep.Task.Notes
	if rep.Task.State != StateClaimed || rep.Task.Owner != "boss" ||
		len(rep.Task.Paths) != 1 || len(n) != 2 ||
		n[1].Text != "took the blocked work from w1" ||
		!rep.Task.Lease.Equal(r.now.Add(ClaimLease)) {
		t.Fatalf("take = %+v", rep.Task)
	}
}

func TestBlockOpenTask(t *testing.T) {
	r := start(t)
	id := r.add(t, "a")
	r.ok(t, Request{Op: "block", Agent: "boss", Task: id, Text: "x"})
	if v := r.b.Snapshot("w1"); v.CoreShare != 8 {
		t.Fatalf("an ownerless blocked task counted: %d", v.CoreShare)
	}
	r.no(t, Request{Op: "take", Agent: "boss", Task: id},
		"task T1 kept no paths; claim it with paths instead")
	r.no(t, Request{Op: "claim", Agent: "w2", Task: id},
		"a claim needs 1 to 64 paths")
	rep := r.ok(t, Request{Op: "claim", Agent: "w2", Task: id,
		Paths: []string{"docs/a.md"}})
	if rep.Task.Owner != "w2" || rep.Task.State != StateClaimed {
		t.Fatalf("claim = %+v", rep.Task)
	}
}

func TestCancelBlockedFrees(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "block", Agent: "w1", Task: "T1", Text: "x"})
	rep := r.ok(t, Request{Op: "cancel", Agent: "w1", Task: "T1"})
	if rep.Task.State != StateCancelled || rep.Task.Paths != nil {
		t.Fatalf("cancel = %+v", rep.Task)
	}
	b2 := r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"docs/a.md"}})
}

// A worker may not resume a blocked task that kept protected paths it
// got while it led; the coordinator takes it instead.
func TestResumeProtectedNeedsCoordinator(t *testing.T) {
	r := start(t)
	id := r.add(t, "gate")
	r.ok(t, Request{Op: "claim", Agent: "boss", Task: id,
		Paths: []string{"CLAUDE.md"}})
	r.ok(t, Request{Op: "block", Agent: "boss", Task: id, Text: "ask"})
	r.b.st.Tasks[0].Owner = "w1"
	r.no(t, Request{Op: "claim", Agent: "w1", Task: id},
		"task T1 holds protected paths; only the coordinator may "+
			"resume it (take)")
	rep := r.ok(t, Request{Op: "take", Agent: "boss", Task: id})
	if rep.Task.Owner != "boss" || rep.Task.State != StateClaimed {
		t.Fatalf("task = %+v", rep.Task)
	}
}

// A blocked task's owner runs no tests, so it does not lower the
// core share (spec 00 §3.14 Shared cores).
func TestCoreShareSkipsBlocked(t *testing.T) {
	r := start(t)
	a, b := r.add(t, "a"), r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: a,
		Paths: []string{"docs/a.md"}})
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b,
		Paths: []string{"docs/b.md"}})
	if v := r.b.Snapshot("w1"); v.CoreShare != 4 {
		t.Fatalf("two live owners: share %d, want 4", v.CoreShare)
	}
	r.ok(t, Request{Op: "block", Agent: "w2", Task: b, Text: "ask"})
	if v := r.b.Snapshot("w1"); v.CoreShare != 8 {
		t.Fatalf("w2 blocked: share %d, want 8", v.CoreShare)
	}
}
