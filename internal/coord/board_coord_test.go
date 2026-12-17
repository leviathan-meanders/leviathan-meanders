// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// testOrder is the coordinator order the handover tests use.
const testOrder = "claude, opencode,,codex"

// handRig registers claude, opencode, codex and the unlisted w1 on a
// board whose coordinator order is testOrder, then clears the log.
func handRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t, State{}, 8)
	r.b.order = splitOrder(testOrder)
	for _, n := range []string{"w1", "claude", "opencode", "codex"} {
		r.ok(t, Request{Op: "register", Agent: n, Tool: "other"})
	}
	if got := r.b.Snapshot("w1").Coordinator; got != "claude" {
		t.Fatalf("acting = %q; want claude", got)
	}
	r.b.st.Log = nil
	return r
}

// logTexts returns the board log texts.
func (r *rig) logTexts() []string {
	var out []string
	for _, n := range r.b.st.Log {
		out = append(out, n.Text)
	}
	return out
}

func TestSplitOrder(t *testing.T) {
	got := splitOrder(testOrder)
	if strings.Join(got, "|") != "claude|opencode|codex" {
		t.Fatalf("splitOrder = %q", got)
	}
	if splitOrder("") != nil {
		t.Fatal("empty order is not nil")
	}
}

func TestFirstCoordinatorNote(t *testing.T) {
	r := newRig(t, State{}, 8)
	r.ok(t, Request{Op: "register", Agent: "w1", Tool: "codex"})
	if len(r.b.st.Log) != 0 {
		t.Fatalf("a worker made a coordinator note: %+v", r.b.st.Log)
	}
	r.ok(t, Request{Op: "register", Agent: "boss", Tool: "claude"})
	lg := r.logTexts()
	if len(lg) != 1 || lg[0] != "coordinator is now boss (none was "+
		"live)" || r.b.st.Log[0].Agent != serverAgent {
		t.Fatalf("log = %q", lg)
	}
}

func TestHandoverAndReturn(t *testing.T) {
	r := handRig(t)
	t0 := r.now
	r.now = t0.Add(CoordLease / 2)
	r.ok(t, Request{Op: "board", Agent: "opencode"})
	r.ok(t, Request{Op: "board", Agent: "codex"})
	// Exactly CoordLease after claude was seen: still live.
	r.now = t0.Add(CoordLease)
	r.no(t, Request{Op: "add", Agent: "w1", Title: "x"},
		`only the coordinator "claude" may add tasks`)
	r.no(t, Request{Op: "add", Agent: "opencode", Title: "x"},
		`only the coordinator "claude" may add tasks; propose one`)
	if len(r.b.st.Log) != 0 {
		t.Fatalf("handover at the boundary: %q", r.logTexts())
	}
	// One nanosecond later the lead moves to opencode, once.
	r.now = r.now.Add(time.Nanosecond)
	rep := r.ok(t, Request{Op: "add", Agent: "opencode", Title: "x"})
	if rep.Task.ID != "T1" {
		t.Fatalf("add = %+v", rep)
	}
	v := r.ok(t, Request{Op: "board", Agent: "w1"}).Board
	want := "coordinator handed from claude to opencode (claude " +
		"silent since 2026-12-15T09:00:00Z)"
	if lg := r.logTexts(); len(lg) != 1 || lg[0] != want {
		t.Fatalf("log = %q; want %q", lg, want)
	}
	if v.Coordinator != "opencode" || !coordFlag(v, "opencode") ||
		coordFlag(v, "claude") {
		t.Fatalf("view = %+v", v)
	}
	// claude speaks again: it leads at once and may add.
	r.ok(t, Request{Op: "add", Agent: "claude", Title: "y"})
	if lg := r.logTexts(); len(lg) != 2 ||
		lg[1] != "coordinator back to claude" {
		t.Fatalf("log = %q", lg)
	}
}

func coordFlag(v *View, name string) bool {
	for _, a := range v.Agents {
		if a.Name == name {
			return a.Coordinator
		}
	}
	return false
}

func TestNoneLive(t *testing.T) {
	r := handRig(t)
	r.now = r.now.Add(CoordLease + time.Second)
	r.no(t, Request{Op: "add", Agent: "w1", Title: "x"},
		"only the coordinator may add tasks, and no coordinator is "+
			"live; the first of claude, opencode, codex to make any "+
			"call leads")
	r.no(t, Request{Op: "claim", Agent: "w1", Paths: []string{"x"},
		Task: "T9"}, "no task")
	want := "no coordinator is live (claude silent since " +
		"2026-12-15T09:00:00Z); add and protected paths wait for one " +
		"of: claude, opencode, codex"
	if lg := r.logTexts(); len(lg) != 1 || lg[0] != want {
		t.Fatalf("log = %q", lg)
	}
	if v := r.b.Snapshot("w1"); v.Coordinator != "" ||
		coordFlag(&v, "claude") {
		t.Fatalf("view = %+v", v)
	}
	r.ok(t, Request{Op: "board", Agent: "codex"})
	if lg := r.logTexts(); len(lg) != 2 ||
		lg[1] != "coordinator is now codex (none was live)" {
		t.Fatalf("log = %q", lg)
	}
}

func TestUnlistedNeverLeads(t *testing.T) {
	r := newRig(t, State{}, 8)
	r.b.order = splitOrder("claude")
	r.ok(t, Request{Op: "register", Agent: "w1", Tool: "claude"})
	r.no(t, Request{Op: "add", Agent: "w1", Title: "x"},
		"no coordinator is live")
	if v := r.b.Snapshot("w1"); v.Coordinator != "" {
		t.Fatalf("unlisted agent leads: %+v", v)
	}
}

func TestCoordProtectedAfterHandover(t *testing.T) {
	r := handRig(t)
	r.now = r.now.Add(CoordLease + time.Second)
	id := r.ok(t, Request{Op: "add", Agent: "opencode",
		Title: "gate"}).Task.ID
	r.no(t, Request{Op: "claim", Agent: "w1", Task: id,
		Paths: []string{"internal/gate/x.go"}}, "is protected")
	// claude speaks, so claude leads again and may claim.
	r.ok(t, Request{Op: "claim", Agent: "claude", Task: id,
		Paths: []string{"internal/gate/x.go"}})
}

func TestNewBoardActingFromState(t *testing.T) {
	now := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	st := State{Agents: map[string]*Agent{
		"codex": {Name: "codex", Seen: now}}}
	b := NewBoard(st, DefaultCoordinators, 4,
		func() time.Time { return now },
		func(State) error { return nil })
	if b.acting != "codex" || len(b.st.Log) != 0 {
		t.Fatalf("acting = %q log = %+v", b.acting, b.st.Log)
	}
}

func TestSilentSinceUnknown(t *testing.T) {
	r := newRig(t, State{}, 1)
	if got := r.b.silentSince("ghost"); got != "an unknown time" {
		t.Fatalf("silentSince = %q", got)
	}
}

func TestSaveFailRestoresActing(t *testing.T) {
	r := handRig(t)
	r.now = r.now.Add(CoordLease + time.Second)
	r.saveErr = errors.New("disk full")
	if _, err := r.b.Do(Request{Op: "board",
		Agent: "opencode"}); err == nil {
		t.Fatal("want a save error")
	}
	if r.b.acting != "claude" || len(r.b.st.Log) != 0 {
		t.Fatalf("acting = %q log = %q", r.b.acting, r.logTexts())
	}
}

// TestHandoverTextSameAgent: a hand-over to the same agent is not
// "back to" (issue #20 mutation boundary).
func TestHandoverTextSameAgent(t *testing.T) {
	r := start(t)
	got := r.b.handoverText("boss", "boss")
	if !strings.HasPrefix(got, "coordinator handed from boss to boss") {
		t.Fatalf("handoverText = %q", got)
	}
}
