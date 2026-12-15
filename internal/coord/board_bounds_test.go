// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"fmt"
	"strings"
	"testing"
)

// finish adds a task and cancels it, so it is finished.
func (r *rig) finish(t *testing.T) string {
	t.Helper()
	id := r.add(t, "f")
	r.ok(t, Request{Op: "cancel", Agent: "boss", Task: id})
	return id
}

func TestPruneFinished(t *testing.T) {
	r := start(t)
	keep := r.add(t, "open")
	for range MaxFinished {
		r.finish(t)
	}
	if len(r.b.st.Tasks) != MaxFinished+1 || len(r.b.st.Log) != 0 {
		t.Fatalf("pruned too early: %d tasks, log %+v",
			len(r.b.st.Tasks), r.b.st.Log)
	}
	saves := r.saves
	last := r.finish(t)
	st := r.last
	if r.saves != saves+2 || len(st.Tasks) != MaxFinished+1 {
		t.Fatalf("saved %d tasks", len(st.Tasks))
	}
	if st.Tasks[0].ID != keep || st.Tasks[1].ID != "T3" ||
		st.Tasks[MaxFinished].ID != last {
		t.Fatalf("kept %s %s .. %s", st.Tasks[0].ID, st.Tasks[1].ID,
			st.Tasks[MaxFinished].ID)
	}
	want := "dropped 1 finished tasks (only the newest 64 are kept)"
	if len(st.Log) != 1 || st.Log[0].Text != want ||
		st.Log[0].Agent != serverAgent {
		t.Fatalf("log = %+v", st.Log)
	}
}

func TestPruneLoadedState(t *testing.T) {
	st := State{Agents: map[string]*Agent{"w1": {Name: "w1"}}}
	for i := range MaxFinished + 5 {
		st.Tasks = append(st.Tasks, &Task{ID: fmt.Sprintf("T%d", i+1),
			State: []string{StateCommitted, StateFailed,
				StateCancelled}[i%3]})
	}
	r := newRig(t, st, 4)
	r.no(t, Request{Op: "nope", Agent: "ghost"}, "unknown op")
	if r.saves != 1 || len(r.b.st.Tasks) != MaxFinished ||
		r.b.st.Tasks[0].ID != "T6" {
		t.Fatalf("saves %d, tasks %d", r.saves, len(r.b.st.Tasks))
	}
	if !strings.Contains(r.b.st.Log[0].Text, "dropped 5 finished") {
		t.Fatalf("log = %+v", r.b.st.Log)
	}
}

func TestMaxTasksCountsUnfinished(t *testing.T) {
	r := start(t)
	for range MaxFinished {
		r.finish(t)
	}
	for range MaxTasks - 1 {
		r.add(t, "t")
	}
	id := r.add(t, "last")
	r.no(t, Request{Op: "add", Agent: "boss", Title: "x"},
		"256 unfinished tasks")
	r.ok(t, Request{Op: "cancel", Agent: "boss", Task: id})
	r.add(t, "again")
	if n := r.b.unfinished(); n != MaxTasks {
		t.Fatalf("unfinished = %d", n)
	}
	if n := len(r.b.st.Tasks); n != MaxTasks+MaxFinished {
		t.Fatalf("tasks = %d", n)
	}
}

func TestNoteByteBudget(t *testing.T) {
	r := start(t)
	id := r.add(t, "a")
	big := strings.Repeat("x", MaxNote)
	for i := range 3 {
		r.ok(t, Request{Op: "note", Agent: "w1", Task: id,
			Text: fmt.Sprint(i) + big[1:]})
	}
	n := r.b.st.Tasks[0].Notes
	if len(n) != 2 || n[0].Text[0] != '1' || n[1].Text[0] != '2' {
		t.Fatalf("task kept %d notes", len(n))
	}
	for i := range MaxLogBytes/MaxNote + 1 {
		r.ok(t, Request{Op: "note", Agent: "w1",
			Text: fmt.Sprintf("%03d", i) + big[3:]})
	}
	log := r.b.st.Log
	if len(log) != MaxLogBytes/MaxNote ||
		!strings.HasPrefix(log[0].Text, "001") {
		t.Fatalf("log kept %d notes", len(log))
	}
}

func TestTrimNotes(t *testing.T) {
	notes := []Note{{Text: "aa"}, {Text: "bbb"}, {Text: "c"}}
	cases := []struct {
		maxN, maxB int
		first      string
		n          int
	}{
		{10, 100, "aa", 3},
		{2, 100, "bbb", 2},
		{10, 4, "bbb", 2},
		{10, 3, "c", 1},
		{10, 0, "", 0},
	}
	for _, c := range cases {
		got := trimNotes(notes, c.maxN, c.maxB)
		if len(got) != c.n || (c.n > 0 && got[0].Text != c.first) {
			t.Errorf("trim(%d, %d) = %+v", c.maxN, c.maxB, got)
		}
	}
	got := trimNotes(notes, 2, 100)
	got[0].Text = "z"
	if notes[1].Text != "bbb" {
		t.Fatal("trimmed slice shares memory with the input")
	}
}
