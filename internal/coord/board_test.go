// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"
)

// rig is a board with a fake clock and a recording save.
type rig struct {
	b       *Board
	now     time.Time
	saves   int
	saveErr error
	last    State
}

func newRig(t *testing.T, st State, cores int) *rig {
	t.Helper()
	r := &rig{now: time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)}
	r.b = NewBoard(st, "boss", cores, func() time.Time { return r.now },
		func(s State) error {
			r.saves++
			r.last = s
			return r.saveErr
		})
	r.b.SetTestProof(passedTree)
	return r
}

// start returns a rig with the coordinator "boss" and workers "w1"
// and "w2" registered.
func start(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, State{}, 8)
	for _, n := range []string{"boss", "w1", "w2"} {
		r.ok(t, Request{Op: "register", Agent: n, Tool: "claude"})
	}
	// Drop the "coordinator is now boss" note so tests see only
	// their own log lines; board_coord_test.go checks that note.
	r.b.st.Log = nil
	return r
}

func (r *rig) do(t *testing.T, req Request) Reply {
	t.Helper()
	rep, err := r.b.Do(req)
	if err != nil {
		t.Fatalf("Do(%+v) error: %v", req, err)
	}
	return rep
}

func (r *rig) ok(t *testing.T, req Request) Reply {
	t.Helper()
	rep := r.do(t, req)
	if !rep.OK {
		t.Fatalf("Do(%+v) refused: %s", req, rep.Error)
	}
	return rep
}

func (r *rig) no(t *testing.T, req Request, want string) {
	t.Helper()
	rep := r.do(t, req)
	if rep.OK || !strings.Contains(rep.Error, want) {
		t.Fatalf("Do(%+v) = %+v; want refusal with %q", req, rep, want)
	}
}

// add adds a task as the coordinator and returns its id.
func (r *rig) add(t *testing.T, title string) string {
	t.Helper()
	return r.ok(t, Request{Op: "add", Agent: "boss",
		Title: title}).Task.ID
}

func TestNewBoardDefaults(t *testing.T) {
	r := newRig(t, State{}, 0)
	if r.b.st.Agents == nil || r.b.st.Locks == nil || r.b.cores != 1 {
		t.Fatalf("NewBoard did not fill defaults: %+v", r.b)
	}
	if v := r.b.Snapshot("x"); v.CoreShare != 1 {
		t.Fatalf("CoreShare = %d; want 1", v.CoreShare)
	}
}

func TestDoUnknownOpAndUnregistered(t *testing.T) {
	r := newRig(t, State{}, 4)
	r.no(t, Request{Op: "dance", Agent: "w1"},
		`unknown op "dance"; use one of add, block, board`)
	r.no(t, Request{Op: "board", Agent: "w1"},
		`agent "w1" is not registered; call register first`)
	if r.saves != 0 {
		t.Fatalf("saves = %d; want 0 for refused unknown callers",
			r.saves)
	}
}

func TestDoSaveError(t *testing.T) {
	r := newRig(t, State{}, 4)
	r.saveErr = errors.New("disk full")
	_, err := r.b.Do(Request{Op: "register", Agent: "w1",
		Tool: "codex"})
	if err == nil || !strings.Contains(err.Error(), "disk full") ||
		!strings.Contains(err.Error(), "fix:") {
		t.Fatalf("err = %v; want save failure with a fix", err)
	}
	if len(r.b.st.Agents) != 0 {
		t.Fatalf("failed save kept the change: %+v", r.b.st.Agents)
	}
}

func TestDoSaveErrorRestoresExpiry(t *testing.T) {
	r := start(t)
	id := r.add(t, "a")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: id,
		Paths: []string{"docs/a.md"}})
	r.now = r.now.Add(ClaimLease + time.Second)
	r.saveErr = errors.New("disk full")
	if _, err := r.b.Do(Request{Op: "board", Agent: "w2"}); err == nil {
		t.Fatal("want a save error")
	}
	tk := r.b.st.Tasks[0]
	if tk.State != StateClaimed || tk.Owner != "w1" ||
		len(tk.Notes) != 0 {
		t.Fatalf("failed save kept the expiry: %+v", tk)
	}
	r.saveErr = nil
	r.ok(t, Request{Op: "board", Agent: "w2"})
	if r.b.st.Tasks[0].State != StateOpen {
		t.Fatalf("task = %+v", r.b.st.Tasks[0])
	}
}

func TestDoSavesDeepCopy(t *testing.T) {
	r := start(t)
	id := r.add(t, "first")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: id,
		Paths: []string{"docs/a.md"}})
	r.last.Tasks[0].Paths[0] = "changed"
	r.last.Agents["w1"].Tool = "changed"
	if r.b.st.Tasks[0].Paths[0] != "docs/a.md" ||
		r.b.st.Agents["w1"].Tool != "claude" {
		t.Fatal("save got memory shared with the live board")
	}
}

func TestRegister(t *testing.T) {
	r := newRig(t, State{}, 4)
	cases := []struct {
		name, tool, want string
	}{
		{"", "claude", "is not allowed"},
		{"-a", "claude", "is not allowed"},
		{"Ab", "claude", "is not allowed"},
		{strings.Repeat("a", 33), "claude", "is not allowed"},
		{"ok", "vim", `unknown tool "vim"; use one of claude`},
	}
	for _, c := range cases {
		r.no(t, Request{Op: "register", Agent: c.name, Tool: c.tool},
			c.want)
	}
	r.ok(t, Request{Op: "register", Agent: "boss", Tool: "claude"})
	r.ok(t, Request{Op: "register", Agent: "w1", Tool: "gemini"})
	r.ok(t, Request{Op: "register", Agent: "w1", Tool: "codex"})
	v := r.b.Snapshot("w1")
	if len(v.Agents) != 2 || v.Agents[0].Name != "boss" ||
		!v.Agents[0].Coordinator || v.Agents[1].Coordinator ||
		v.Agents[1].Tool != "codex" {
		t.Fatalf("agents = %+v", v.Agents)
	}
}

func TestRegisterMaxAgents(t *testing.T) {
	r := newRig(t, State{}, 4)
	for i := range MaxAgents {
		r.ok(t, Request{Op: "register", Agent: fmt.Sprintf("a%d", i),
			Tool: "other"})
	}
	r.no(t, Request{Op: "register", Agent: "late", Tool: "other"},
		"the most allowed")
	r.ok(t, Request{Op: "register", Agent: "a0", Tool: "claude"})
}

func TestAdd(t *testing.T) {
	r := start(t)
	r.no(t, Request{Op: "add", Agent: "w1", Title: "x"},
		`only the coordinator "boss" may add tasks`)
	r.no(t, Request{Op: "add", Agent: "boss"}, "1 to 200 bytes")
	r.no(t, Request{Op: "add", Agent: "boss",
		Title: strings.Repeat("t", 201)}, "1 to 200 bytes")
	r.no(t, Request{Op: "add", Agent: "boss", Title: "x",
		Queue: strings.Repeat("q", 65)}, "at most 64 bytes")
	rep := r.ok(t, Request{Op: "add", Agent: "boss", Title: "one",
		Queue: "Q1"})
	if rep.Task.ID != "T1" || rep.Task.State != StateOpen ||
		rep.Task.Queue != "Q1" {
		t.Fatalf("task = %+v", rep.Task)
	}
	if id := r.add(t, "two"); id != "T2" {
		t.Fatalf("second id = %s; want T2", id)
	}
}

func TestAddMaxTasks(t *testing.T) {
	r := start(t)
	for range MaxTasks {
		r.add(t, "t")
	}
	r.no(t, Request{Op: "add", Agent: "boss", Title: "x"},
		"the board has 256 unfinished tasks, the most allowed; fix: "+
			"finish, cancel, or fail some tasks first")
}

func TestAddKeepsNextID(t *testing.T) {
	r := newRig(t, State{NextID: 7}, 4)
	r.ok(t, Request{Op: "register", Agent: "boss", Tool: "claude"})
	if id := r.add(t, "x"); id != "T7" {
		t.Fatalf("id = %s; want T7", id)
	}
}

func TestBoardOpAndCoreShare(t *testing.T) {
	r := start(t)
	a, b2 := r.add(t, "a"), r.add(t, "b")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: a,
		Paths: []string{"docs/a.md"}})
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: b2,
		Paths: []string{"docs/b.md"}})
	rep := r.ok(t, Request{Op: "board", Agent: "w1"})
	if rep.Board == nil || rep.Board.CoreShare != 4 ||
		len(rep.Board.Tasks) != 2 {
		t.Fatalf("board = %+v", rep.Board)
	}
	rep.Board.Tasks[0].Paths[0] = "x"
	if r.b.st.Tasks[0].Paths[0] != "docs/a.md" {
		t.Fatal("view shares memory with the board")
	}
	r.ok(t, Request{Op: "done", Agent: "w2", Task: b2,
		Tree: okTree})
	if v := r.b.Snapshot("w1"); v.CoreShare != 4 {
		t.Fatalf("CoreShare = %d; want 4 with a done task",
			v.CoreShare)
	}
	c3 := r.add(t, "c")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: c3,
		Paths: []string{"docs/c.md"}})
	if v := r.b.Snapshot("w1"); v.CoreShare != 4 {
		t.Fatalf("CoreShare = %d; want 4 for 2 distinct owners",
			v.CoreShare)
	}
	r.ok(t, Request{Op: "release", Agent: "w2", Task: b2})
	if v := r.b.Snapshot("w1"); v.CoreShare != 8 {
		t.Fatalf("CoreShare = %d; want 8 for 1 owner", v.CoreShare)
	}
	one := newRig(t, State{}, 1)
	one.b.st = r.b.st
	if v := one.b.Snapshot("w1"); v.CoreShare != 1 {
		t.Fatalf("CoreShare = %d; want at least 1", v.CoreShare)
	}
}

func TestTaskLookupErrors(t *testing.T) {
	r := start(t)
	id := r.add(t, "a")
	r.no(t, Request{Op: "done", Agent: "w1", Task: "T99",
		Tree: okTree},
		`no task "T99"`)
	r.no(t, Request{Op: "done", Agent: "w1", Task: id,
		Tree: okTree},
		"task T1 has no owner; claim it first")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: id,
		Paths: []string{"docs/"}})
	r.no(t, Request{Op: "done", Agent: "w2", Task: id,
		Tree: okTree},
		"task T1 belongs to w1")
	r.no(t, Request{Op: "block", Agent: "w2", Task: id, Text: "x"},
		"task T1 belongs to w1")
	r.no(t, Request{Op: "cancel", Agent: "boss", Task: "T99"},
		`no task "T99"`)
}

func TestNoteTrimming(t *testing.T) {
	r := start(t)
	id := r.add(t, "a")
	for i := range maxTaskNotes + 3 {
		r.ok(t, Request{Op: "note", Agent: "w1", Task: id,
			Text: fmt.Sprintf("n%d", i)})
	}
	for i := range MaxLog + 2 {
		r.ok(t, Request{Op: "note", Agent: "w1",
			Text: fmt.Sprintf("l%d", i)})
	}
	v := r.b.Snapshot("w1")
	notes := v.Tasks[0].Notes
	if len(notes) != maxTaskNotes || notes[0].Text != "n3" {
		t.Fatalf("task notes = %d, first %q", len(notes), notes[0].Text)
	}
	if len(v.Log) != MaxLog || v.Log[0].Text != "l2" {
		t.Fatalf("log = %d, first %q", len(v.Log), v.Log[0].Text)
	}
}

// TestAddExactLimits allows a title of exactly maxTitle bytes and a
// queue of exactly maxQueue bytes (issue #20 mutation boundaries).
func TestAddExactLimits(t *testing.T) {
	r := start(t)
	rep := r.ok(t, Request{Op: "add", Agent: "boss",
		Title: strings.Repeat("t", maxTitle),
		Queue: strings.Repeat("q", maxQueue)})
	if len(rep.Task.Title) != maxTitle ||
		len(rep.Task.Queue) != maxQueue {
		t.Fatalf("task = %+v", rep.Task)
	}
}
