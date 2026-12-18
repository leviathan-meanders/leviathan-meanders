// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"
)

// maxHard is the longest test run a test lock may cover, in seconds.
const maxHard = 86400

// live reports a task that is being worked on (claimed or done).
func live(t *Task) bool {
	return t.State == StateClaimed || t.State == StateDone
}

// keeps reports a task that holds its paths against other agents:
// a live task, or a blocked task that kept its owner's work.
func keeps(t *Task) bool {
	return live(t) || t.State == StateBlocked
}

// freeTask drops the task's claim on its paths.
func freeTask(t *Task, state string) {
	t.State = state
	t.Paths = nil
	t.Lease = time.Time{}
}

// opClaim claims an open task, or resumes a blocked one. A blocked
// task with an owner is resumed only by that owner; with no paths
// given, it keeps the paths it kept while blocked.
func (b *Board) opClaim(req Request, now time.Time) (Reply, error) {
	t, err := b.findTask(req.Task)
	if err != nil {
		return Reply{}, err
	}
	if t.State != StateOpen && t.State != StateBlocked {
		return Reply{}, wrongState(t, "open or blocked")
	}
	if t.State == StateBlocked && t.Owner != "" &&
		t.Owner != req.Agent {
		return Reply{}, fmt.Errorf("task %s is blocked and kept by "+
			"%s; only %s may resume it, or the coordinator may take "+
			"it", t.ID, t.Owner, t.Owner)
	}
	paths := t.Paths
	if !b.isCoord(req.Agent) && len(req.Paths) == 0 &&
		slices.ContainsFunc(paths, IsProtected) {
		return Reply{}, fmt.Errorf("task %s holds protected paths; "+
			"only the coordinator may resume it (take)", t.ID)
	}
	if len(req.Paths) > 0 || len(paths) == 0 {
		paths, err = b.checkPaths(req.Agent, req.Paths)
		if err != nil {
			return Reply{}, err
		}
	}
	t.Owner = req.Agent
	t.State = StateClaimed
	t.Paths = paths
	t.Lease = now.Add(ClaimLease)
	return taskReply(t), nil
}

// checkPaths cleans the claim paths and refuses protected paths for
// a worker and paths that overlap another agent's live claim.
func (b *Board) checkPaths(agent string, in []string) ([]string,
	error) {
	if len(in) < 1 || len(in) > MaxPaths {
		return nil, fmt.Errorf("a claim needs 1 to %d paths", MaxPaths)
	}
	out := make([]string, 0, len(in))
	for _, p := range in {
		c, err := CleanPath(p)
		if err != nil {
			return nil, err
		}
		if !b.isCoord(agent) && IsProtected(c) {
			return nil, fmt.Errorf("path %q is protected; only the "+
				"coordinator may claim it, with the owner's yes", c)
		}
		if err := b.overlap(agent, c); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// overlap refuses p when it overlaps a live claim of another agent.
func (b *Board) overlap(agent, p string) error {
	for _, t := range b.st.Tasks {
		if !keeps(t) || t.Owner == agent {
			continue
		}
		for _, q := range t.Paths {
			if Overlaps(p, q) {
				return fmt.Errorf("path %q overlaps %q, claimed by "+
					"agent %s for task %s; pick other paths or wait",
					p, q, t.Owner, t.ID)
			}
		}
	}
	return nil
}

func (b *Board) opTake(req Request, now time.Time) (Reply, error) {
	t, err := b.findTask(req.Task)
	if err != nil {
		return Reply{}, err
	}
	coord := b.isCoord(req.Agent)
	switch {
	case t.State == StateBlocked && !coord:
		return Reply{}, fmt.Errorf("task %s is blocked; only its "+
			"owner may resume it (claim), or the coordinator may "+
			"take it", t.ID)
	case t.State != StateDone && t.State != StateBlocked:
		return Reply{}, wrongState(t, "done or blocked")
	case len(t.Paths) == 0:
		return Reply{}, fmt.Errorf("task %s kept no paths; claim it "+
			"with paths instead", t.ID)
	case t.Owner == req.Agent:
		return Reply{}, fmt.Errorf("task %s is already yours", t.ID)
	case !coord && slices.ContainsFunc(t.Paths, IsProtected):
		return Reply{}, fmt.Errorf("task %s holds protected paths; "+
			"only the coordinator may take it", t.ID)
	}
	from := t.Owner
	text := "taken from " + from + "; " + from + ": discard these " +
		"edits in your clone (git restore --staged --worktree on " +
		"the paths) before your next pull"
	if t.State == StateBlocked {
		text = "took the blocked work from " + from
		t.State = StateClaimed
	}
	t.Owner = req.Agent
	t.Lease = now.Add(ClaimLease)
	addTaskNote(t, req.Agent, text, now)
	return taskReply(t), nil
}

func (b *Board) opDone(req Request, now time.Time) (Reply, error) {
	t, err := b.ownTask(req.Task, req.Agent)
	if err != nil {
		return Reply{}, err
	}
	if t.State != StateClaimed {
		return Reply{}, wrongState(t, StateClaimed)
	}
	if err := checkText(req.Text, false); err != nil {
		return Reply{}, err
	}
	if err := b.checkProof(req.Tree); err != nil {
		return Reply{}, err
	}
	t.State = StateDone
	addTaskNote(t, req.Agent, "full test run passed on tree "+
		req.Tree, now)
	if req.Text != "" {
		addTaskNote(t, req.Agent, req.Text, now)
	}
	return taskReply(t), nil
}

func (b *Board) opRelease(req Request, _ time.Time) (Reply, error) {
	t, err := b.ownTask(req.Task, req.Agent)
	if err != nil {
		return Reply{}, err
	}
	if !live(t) {
		return Reply{}, wrongState(t, "claimed or done")
	}
	freeTask(t, StateCommitted)
	return taskReply(t), nil
}

func (b *Board) opNote(req Request, now time.Time) (Reply, error) {
	if err := checkText(req.Text, true); err != nil {
		return Reply{}, err
	}
	if req.Task == "" {
		b.addLog(req.Agent, req.Text, now)
		return Reply{OK: true}, nil
	}
	t, err := b.findTask(req.Task)
	if err != nil {
		return Reply{}, err
	}
	addTaskNote(t, req.Agent, req.Text, now)
	return taskReply(t), nil
}

func (b *Board) opBlock(req Request, now time.Time) (Reply, error) {
	return b.stop(req, now, StateBlocked, true)
}

func (b *Board) opFail(req Request, now time.Time) (Reply, error) {
	return b.stop(req, now, StateFailed, true)
}

func (b *Board) opCancel(req Request, now time.Time) (Reply, error) {
	return b.stop(req, now, StateCancelled, false)
}

// stop moves an unfinished task (open, claimed, done or blocked) to
// state for its owner or the coordinator. Fail and cancel free its
// paths. Block keeps its owner and paths, so the owner can resume
// the work with claim; a blocked task never expires.
func (b *Board) stop(req Request, now time.Time, state string,
	needText bool) (Reply, error) {
	t, err := b.ownOrCoordTask(req.Task, req.Agent)
	if err != nil {
		return Reply{}, err
	}
	if !keeps(t) && t.State != StateOpen {
		return Reply{}, wrongState(t, "open, claimed, done or blocked")
	}
	if err := checkText(req.Text, needText); err != nil {
		return Reply{}, err
	}
	if state == StateBlocked {
		t.State = StateBlocked
		t.Lease = time.Time{}
	} else {
		freeTask(t, state)
	}
	if req.Text != "" {
		addTaskNote(t, req.Agent, req.Text, now)
	}
	return taskReply(t), nil
}

// opHeartbeat renews the agent's claim and lock leases. A lease
// never moves earlier, so a lease the test lock stretched stays.
// When the agent holds the test lock, its commit lock and claims
// are stretched to the renewed test lease, so they never end first.
func (b *Board) opHeartbeat(req Request, now time.Time) (Reply,
	error) {
	for _, t := range b.st.Tasks {
		if live(t) && t.Owner == req.Agent {
			t.Lease = later(t.Lease, now.Add(ClaimLease))
		}
	}
	for _, l := range b.st.Locks {
		if l.Holder == req.Agent {
			l.Lease = later(l.Lease, now.Add(l.Dur))
		}
	}
	b.stretchToTest(req.Agent)
	return Reply{OK: true}, nil
}

// stretchToTest stretches the agent's commit lock and claims to its
// test lock lease, when it holds the test lock.
func (b *Board) stretchToTest(agent string) {
	if l, ok := b.st.Locks[LockTest]; ok && l.Holder == agent {
		b.stretch(agent, l.Lease)
	}
}

// later returns the later of two times.
func later(a, c time.Time) time.Time {
	if c.After(a) {
		return c
	}
	return a
}

// stretch moves the agent's commit lock lease and the leases of its
// claimed tasks to at least until, so they outlive its test run.
func (b *Board) stretch(agent string, until time.Time) {
	if l, ok := b.st.Locks[LockCommit]; ok && l.Holder == agent {
		l.Lease = later(l.Lease, until)
	}
	for _, t := range b.st.Tasks {
		if t.State == StateClaimed && t.Owner == agent {
			t.Lease = later(t.Lease, until)
		}
	}
}

func (b *Board) opLock(req Request, now time.Time) (Reply, error) {
	var dur time.Duration
	switch req.Lock {
	case LockCommit:
		if !b.ownsLive(req.Agent) {
			return Reply{}, errors.New("claim a task before you take " +
				"the commit lock")
		}
		dur = CommitLease
	case LockTest:
		if !b.holds(LockCommit, req.Agent) {
			return Reply{}, errors.New("take the commit lock first " +
				"(lock commit); the test run needs a frozen tree")
		}
		if req.Hard < 1 || req.Hard > maxHard {
			return Reply{}, fmt.Errorf("hard must be the test run's "+
				"watch-run hard limit, 1 to %d seconds", maxHard)
		}
		dur = time.Duration(req.Hard)*time.Second + TestExtra
	default:
		return Reply{}, badLock(req.Lock)
	}
	lease := now.Add(dur)
	if l, ok := b.st.Locks[req.Lock]; ok {
		if l.Holder != req.Agent {
			return Reply{}, fmt.Errorf("the %s lock is held by %s "+
				"until %s; wait and retry", req.Lock, l.Holder,
				l.Lease.UTC().Format(time.RFC3339))
		}
		if req.Lock == LockCommit {
			lease = later(l.Lease, lease)
		}
	}
	b.st.Locks[req.Lock] = &Lock{Holder: req.Agent, Lease: lease,
		Dur: dur}
	b.stretchToTest(req.Agent)
	return Reply{OK: true}, nil
}

func badLock(name string) error {
	return fmt.Errorf("unknown lock %q; use %s or %s", name,
		LockCommit, LockTest)
}

// ownsLive reports that agent owns a claimed or done task.
func (b *Board) ownsLive(agent string) bool {
	for _, t := range b.st.Tasks {
		if live(t) && t.Owner == agent {
			return true
		}
	}
	return false
}

func (b *Board) holds(lock, agent string) bool {
	l, ok := b.st.Locks[lock]
	return ok && l.Holder == agent
}

func (b *Board) opUnlock(req Request, _ time.Time) (Reply, error) {
	if req.Lock != LockCommit && req.Lock != LockTest {
		return Reply{}, badLock(req.Lock)
	}
	l, ok := b.st.Locks[req.Lock]
	if !ok {
		return Reply{}, fmt.Errorf("the %s lock is not held", req.Lock)
	}
	if l.Holder != req.Agent {
		return Reply{}, fmt.Errorf("the %s lock belongs to %s",
			req.Lock, l.Holder)
	}
	delete(b.st.Locks, req.Lock)
	if req.Lock == LockCommit && b.holds(LockTest, req.Agent) {
		delete(b.st.Locks, LockTest)
	}
	return Reply{OK: true}, nil
}

// expire reopens claimed tasks and frees locks whose lease ran out
// before now; a lease equal to now is still live. A done or blocked
// task never expires: it keeps its owner and paths until release,
// take, claim (blocked), cancel or fail. It reports whether anything
// changed.
func (b *Board) expire(now time.Time) bool {
	changed := false
	for _, t := range b.st.Tasks {
		if t.State != StateClaimed || !t.Lease.Before(now) {
			continue
		}
		who := t.Owner
		freeTask(t, StateOpen)
		t.Owner = ""
		addTaskNote(t, serverAgent, "lease ran out: agent "+who+
			" went silent; task reopened", now)
		changed = true
	}
	for _, name := range slices.Sorted(maps.Keys(b.st.Locks)) {
		l := b.st.Locks[name]
		if !l.Lease.Before(now) {
			continue
		}
		delete(b.st.Locks, name)
		b.addLog(serverAgent, "lock "+name+" freed: agent "+l.Holder+
			" went silent", now)
		changed = true
	}
	return changed
}
