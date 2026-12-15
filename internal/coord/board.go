// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// serverAgent is the agent name the board uses for its own notes.
const serverAgent = "lm-coord"

// maxTaskNotes is how many notes a task keeps (the newest).
const maxTaskNotes = 50

// maxTitle and maxQueue bound the add op's fields in bytes.
const (
	maxTitle = 200
	maxQueue = 64
)

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// opFunc runs one op under b.mu. A returned error is a refusal: it
// becomes Reply{OK:false, Error: err.Error()}.
type opFunc func(b *Board, req Request, now time.Time) (Reply, error)

var ops = map[string]opFunc{
	"board":     (*Board).opBoard,
	"register":  (*Board).opRegister,
	"add":       (*Board).opAdd,
	"claim":     (*Board).opClaim,
	"take":      (*Board).opTake,
	"heartbeat": (*Board).opHeartbeat,
	"lock":      (*Board).opLock,
	"unlock":    (*Board).opUnlock,
	"release":   (*Board).opRelease,
	"done":      (*Board).opDone,
	"note":      (*Board).opNote,
	"block":     (*Board).opBlock,
	"cancel":    (*Board).opCancel,
	"fail":      (*Board).opFail,
}

// NewBoard builds a board from a loaded state. Nil maps become
// empty, and a core count below 1 becomes 1. coordinator is the
// comma-separated coordinator order; the first live name leads.
func NewBoard(st State, coordinator string, cores int,
	now func() time.Time, save func(State) error) *Board {
	if st.Agents == nil {
		st.Agents = map[string]*Agent{}
	}
	if st.Locks == nil {
		st.Locks = map[string]*Lock{}
	}
	if cores < 1 {
		cores = 1
	}
	b := &Board{st: st, order: splitOrder(coordinator), cores: cores,
		now: now, save: save}
	b.acting = b.actingAt(now())
	return b
}

// Do runs one request. The error is only for a failed save; a
// refused op is Reply{OK:false} with a plain-English reason. When
// the save fails, the board goes back to the state before the
// request, so the live board never differs from state.json.
func (b *Board) Do(req Request) (Reply, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	prev, prevActing := copyState(b.st), b.acting
	now := b.now()
	changed := b.expire(now)
	rep, seen := b.dispatch(req, now)
	if b.pruneFinished(now) {
		changed = true
	}
	if !changed && !seen {
		return rep, nil
	}
	if err := b.save(copyState(b.st)); err != nil {
		b.st, b.acting = prev, prevActing
		return Reply{}, fmt.Errorf("cannot save the board state: %w; "+
			"fix: check the disk and the vault folder ({VAULT}/coord)", err)
	}
	return rep, nil
}

// dispatch runs the op. seen reports that the board changed (a
// registered agent was seen, so at least its Seen time moved).
func (b *Board) dispatch(req Request, now time.Time) (Reply, bool) {
	op, ok := ops[req.Op]
	if !ok {
		return refuse(fmt.Errorf("unknown op %q; use one of %s",
			req.Op, strings.Join(opNames(), ", "))), false
	}
	if req.Op != "register" {
		a, ok := b.st.Agents[req.Agent]
		if !ok {
			return refuse(fmt.Errorf("agent %q is not registered; "+
				"call register first", req.Agent)), false
		}
		a.Seen = now
		b.updateActing(now)
	}
	rep, err := op(b, req, now)
	if req.Op == "register" {
		b.updateActing(now)
	}
	if err != nil {
		return refuse(err), true
	}
	return rep, true
}

func opNames() []string {
	names := make([]string, 0, len(ops))
	for k := range ops {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

func refuse(err error) Reply {
	return Reply{OK: false, Error: err.Error()}
}

func taskReply(t *Task) Reply {
	c := copyTask(t)
	return Reply{OK: true, Task: &c}
}

func (b *Board) opBoard(req Request, _ time.Time) (Reply, error) {
	v := b.view(req.Agent)
	return Reply{OK: true, Board: &v}, nil
}

func (b *Board) opRegister(req Request, now time.Time) (Reply, error) {
	if !nameRE.MatchString(req.Agent) {
		return Reply{}, fmt.Errorf("agent name %q is not allowed; use 1 "+
			"to 32 of a-z, 0-9 and -, starting with a letter or digit",
			req.Agent)
	}
	if !slices.Contains(Tools, req.Tool) {
		return Reply{}, fmt.Errorf("unknown tool %q; use one of %s",
			req.Tool, strings.Join(Tools, ", "))
	}
	a, ok := b.st.Agents[req.Agent]
	if !ok {
		if len(b.st.Agents) >= MaxAgents {
			return Reply{}, fmt.Errorf("the board already has %d "+
				"agents, the most allowed; reuse a name", MaxAgents)
		}
		a = &Agent{Name: req.Agent}
		b.st.Agents[req.Agent] = a
	}
	a.Tool = req.Tool
	a.Seen = now
	return Reply{OK: true}, nil
}

func (b *Board) opAdd(req Request, _ time.Time) (Reply, error) {
	if !b.isCoord(req.Agent) {
		return Reply{}, fmt.Errorf("%w; propose one with a note",
			b.notCoord("add tasks"))
	}
	if req.Title == "" || len(req.Title) > maxTitle {
		return Reply{}, fmt.Errorf("a task title needs 1 to %d bytes",
			maxTitle)
	}
	if len(req.Queue) > maxQueue {
		return Reply{}, fmt.Errorf("a queue name is at most %d bytes",
			maxQueue)
	}
	if b.unfinished() >= MaxTasks {
		return Reply{}, fmt.Errorf("the board has %d unfinished "+
			"tasks, the most allowed; fix: finish, cancel, or fail "+
			"some tasks first", MaxTasks)
	}
	if b.st.NextID < 1 {
		b.st.NextID = 1
	}
	t := &Task{ID: "T" + strconv.Itoa(b.st.NextID), Title: req.Title,
		Queue: req.Queue, State: StateOpen}
	b.st.NextID++
	b.st.Tasks = append(b.st.Tasks, t)
	return taskReply(t), nil
}

// findTask returns the task with the id, or a refusal.
func (b *Board) findTask(id string) (*Task, error) {
	for _, t := range b.st.Tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return nil, fmt.Errorf("no task %q", id)
}

// ownTask returns the task when agent owns it.
func (b *Board) ownTask(id, agent string) (*Task, error) {
	t, err := b.findTask(id)
	if err != nil {
		return nil, err
	}
	if t.Owner != agent {
		return nil, notOwner(t)
	}
	return t, nil
}

// ownOrCoordTask returns the task when agent owns it or is the
// coordinator.
func (b *Board) ownOrCoordTask(id, agent string) (*Task, error) {
	if !b.isCoord(agent) {
		return b.ownTask(id, agent)
	}
	return b.findTask(id)
}

func notOwner(t *Task) error {
	if t.Owner == "" {
		return fmt.Errorf("task %s has no owner; claim it first", t.ID)
	}
	return fmt.Errorf("task %s belongs to %s", t.ID, t.Owner)
}

func wrongState(t *Task, want string) error {
	return fmt.Errorf("task %s is %s, not %s", t.ID, t.State, want)
}

// checkText checks a note text: required when need, at most MaxNote.
func checkText(text string, need bool) error {
	if need && text == "" {
		return errors.New("a text is required; say what happened")
	}
	if len(text) > MaxNote {
		return fmt.Errorf("a note is at most %d bytes; shorten it",
			MaxNote)
	}
	return nil
}

// addTaskNote appends a note and keeps the newest notes: at most
// maxTaskNotes of them, with at most MaxTaskNoteBytes of text.
func addTaskNote(t *Task, agent, text string, now time.Time) {
	t.Notes = append(t.Notes, Note{Agent: agent, At: now, Text: text})
	t.Notes = trimNotes(t.Notes, maxTaskNotes, MaxTaskNoteBytes)
}

// addLog appends a board log note and keeps the newest notes: at
// most MaxLog of them, with at most MaxLogBytes of text.
func (b *Board) addLog(agent, text string, now time.Time) {
	b.st.Log = append(b.st.Log, Note{Agent: agent, At: now, Text: text})
	b.st.Log = trimNotes(b.st.Log, MaxLog, MaxLogBytes)
}

// trimNotes keeps the newest notes that fit both budgets: at most
// maxN notes and at most maxBytes of text in total. It returns the
// slice unchanged when nothing is dropped.
func trimNotes(notes []Note, maxN, maxBytes int) []Note {
	keep, size := 0, 0
	for i := len(notes) - 1; i >= 0 && keep < maxN; i-- {
		if size+len(notes[i].Text) > maxBytes {
			break
		}
		size += len(notes[i].Text)
		keep++
	}
	if keep == len(notes) {
		return notes
	}
	return slices.Clone(notes[len(notes)-keep:])
}

// finished reports a task that is over: committed, cancelled or
// failed. It holds no paths and no owner's work.
func finished(t *Task) bool {
	return t.State == StateCommitted || t.State == StateCancelled ||
		t.State == StateFailed
}

// unfinished counts the open, claimed, done and blocked tasks.
func (b *Board) unfinished() int {
	n := 0
	for _, t := range b.st.Tasks {
		if !finished(t) {
			n++
		}
	}
	return n
}

// pruneFinished keeps only the newest MaxFinished finished tasks (by
// ID, which is their order in st.Tasks) and logs one note when it
// drops any. It reports whether it dropped any.
func (b *Board) pruneFinished(now time.Time) bool {
	extra := len(b.st.Tasks) - b.unfinished() - MaxFinished
	if extra <= 0 {
		return false
	}
	kept := make([]*Task, 0, len(b.st.Tasks)-extra)
	drop := extra
	for _, t := range b.st.Tasks {
		if drop > 0 && finished(t) {
			drop--
			continue
		}
		kept = append(kept, t)
	}
	b.st.Tasks = kept
	b.addLog(serverAgent, fmt.Sprintf("dropped %d finished tasks "+
		"(only the newest %d are kept)", extra, MaxFinished), now)
	return true
}

// Snapshot returns a deep copy of the board for one agent.
func (b *Board) Snapshot(agent string) View {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.view(agent)
}

// view builds the View; b.mu must be held. Every agent sees the same
// board today; agent is kept for a later per-agent view. CoreShare
// divides the cores by the distinct owners of live tasks (claimed or
// done) only; a blocked task's owner is not working, so it does not
// count. CoreShare is at least 1.
func (b *Board) view(agent string) View {
	v := View{Agents: make([]Agent, 0, len(b.st.Agents)),
		Tasks:       make([]Task, 0, len(b.st.Tasks)),
		Locks:       make(map[string]Lock, len(b.st.Locks)),
		Log:         slices.Clone(b.st.Log),
		Coordinator: b.actingAt(b.now())}
	for _, a := range b.st.Agents {
		c := *a
		c.Coordinator = a.Name == v.Coordinator
		v.Agents = append(v.Agents, c)
	}
	sort.Slice(v.Agents, func(i, j int) bool {
		return v.Agents[i].Name < v.Agents[j].Name
	})
	owners := map[string]bool{}
	for _, t := range b.st.Tasks {
		v.Tasks = append(v.Tasks, copyTask(t))
		if live(t) && t.Owner != "" {
			owners[t.Owner] = true
		}
	}
	for k, l := range b.st.Locks {
		v.Locks[k] = *l
	}
	v.CoreShare = max(b.cores/max(len(owners), 1), 1)
	return v
}

func copyTask(t *Task) Task {
	c := *t
	c.Paths = slices.Clone(t.Paths)
	c.Notes = slices.Clone(t.Notes)
	return c
}

// copyState deep-copies the state so save never shares memory with
// the live board.
func copyState(st State) State {
	c := State{Agents: make(map[string]*Agent, len(st.Agents)),
		Tasks:  make([]*Task, 0, len(st.Tasks)),
		Locks:  make(map[string]*Lock, len(st.Locks)),
		Log:    slices.Clone(st.Log),
		NextID: st.NextID}
	for k, a := range st.Agents {
		ac := *a
		c.Agents[k] = &ac
	}
	for _, t := range st.Tasks {
		tc := copyTask(t)
		c.Tasks = append(c.Tasks, &tc)
	}
	for k, l := range st.Locks {
		lc := *l
		c.Locks[k] = &lc
	}
	return c
}
