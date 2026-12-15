// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSaveStateRefusesOverLimit(t *testing.T) {
	old := maxStateBytes
	maxStateBytes = 1 << 20
	t.Cleanup(func() { maxStateBytes = old })
	path := filepath.Join(t.TempDir(), "state.json")
	r := start(t)
	r.b.save = func(s State) error { return SaveState(path, s) }
	id := r.add(t, "a")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	doErr := fillBoard(r)
	want := "over the 1 MiB limit; fix: finish or cancel tasks, or " +
		"shorten notes"
	if doErr == nil || !strings.Contains(doErr.Error(), want) {
		t.Fatalf("error = %v", doErr)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(after)) > maxStateBytes {
		t.Fatalf("state file is %d bytes", len(after))
	}
	loaded, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Tasks) != len(r.b.st.Tasks) ||
		len(after) <= len(before) {
		t.Fatalf("board %d tasks, file %d", len(r.b.st.Tasks),
			len(loaded.Tasks))
	}
	left, err := filepath.Glob(filepath.Join(filepath.Dir(path),
		"*.tmp"))
	if err != nil || len(left) != 0 {
		t.Fatalf("temp files left: %v %v", left, err)
	}
	r.ok(t, Request{Op: "cancel", Agent: "boss", Task: id})
}

// fillBoard adds tasks with full notes until a save fails, and
// returns that error (nil after 200 tasks, which is a test failure).
func fillBoard(r *rig) error {
	big := strings.Repeat("x", MaxNote)
	for range 200 {
		rep, err := r.b.Do(Request{Op: "add", Agent: "boss",
			Title: "t"})
		if err != nil {
			return err
		}
		for range 2 {
			_, err = r.b.Do(Request{Op: "note", Agent: "w1",
				Task: rep.Task.ID, Text: big})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// worstState is a near-largest board for plain text: MaxAgents
// agents, MaxTasks unfinished tasks with MaxPaths paths of
// MaxPathLen bytes, MaxFinished finished tasks, every task with
// MaxTaskNoteBytes of note text and a full log. The text is "<",
// which costs one byte with HTML escaping off (state and replies
// alike). Control characters still cost six bytes, so a board of
// them can reach the 32 MiB cap; that save is refused and undone.
func worstState() State {
	at := time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	st := State{Agents: map[string]*Agent{}, Locks: map[string]*Lock{
		LockCommit: {Holder: "a00", Lease: at, Dur: CommitLease},
		LockTest:   {Holder: "a00", Lease: at, Dur: time.Hour}}}
	for i := range MaxAgents {
		n := fmt.Sprintf("a%02d", i)
		st.Agents[n] = &Agent{Name: n, Tool: "claude", Seen: at}
	}
	text := strings.Repeat("<", MaxNote)
	notes := []Note{{Agent: "a00", At: at, Text: text},
		{Agent: "a00", At: at, Text: text}}
	for i := range MaxTasks + MaxFinished {
		tk := &Task{ID: fmt.Sprintf("T%d", i+1),
			Title: strings.Repeat("<", maxTitle),
			Queue: strings.Repeat("q", maxQueue), State: StateClaimed,
			Owner: "a00", Lease: at, Notes: notes}
		if i >= MaxTasks {
			tk.State, tk.Owner = StateCommitted, ""
		} else {
			for p := range MaxPaths {
				pre := fmt.Sprintf("d%03d/%02d/", i, p)
				tk.Paths = append(tk.Paths, pre+
					strings.Repeat("p", MaxPathLen-len(pre)))
			}
		}
		st.Tasks = append(st.Tasks, tk)
	}
	for range MaxLogBytes / MaxNote {
		st.Log = append(st.Log, Note{Agent: "a00", At: at, Text: text})
	}
	st.NextID = MaxTasks + MaxFinished + 1
	return st
}

func TestWorstCaseBoardSavesAndLoads(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	in := worstState()
	if err := SaveState(path, in); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Size() > maxStateBytes {
		t.Fatalf("worst case is %d bytes", fi.Size())
	}
	out, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Tasks) != len(in.Tasks) || len(out.Log) != len(in.Log) ||
		out.Tasks[0].Notes[0].Text != in.Tasks[0].Notes[0].Text ||
		len(out.Tasks[0].Paths) != MaxPaths {
		t.Fatalf("worst case lost data")
	}
	t.Logf("worst-case state file: %d bytes", fi.Size())
}

// The worst-case board's view, encoded as a reply, fits the client's
// reply cap, because replies encode like the state (E-156, TC-242).
func TestWorstCaseReplyFits(t *testing.T) {
	r := newRig(t, worstState(), 8)
	v := r.b.Snapshot("boss")
	b, err := marshalJSON(Reply{OK: true, Board: &v})
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > MaxReply {
		t.Fatalf("worst-case reply is %d bytes, over %d", len(b),
			MaxReply)
	}
	if bytes.Contains(b, []byte("\\u003c")) {
		t.Fatal("the reply escapes HTML; it must encode like the state")
	}
	t.Logf("worst-case reply: %d bytes", len(b))
}

// A state file of exactly maxStateBytes loads; one byte more fails.
func TestLoadStateSizeEdge(t *testing.T) {
	old := maxStateBytes
	maxStateBytes = 32
	t.Cleanup(func() { maxStateBytes = old })
	dir := t.TempDir()
	ok := filepath.Join(dir, "ok.json")
	big := filepath.Join(dir, "big.json")
	if err := os.WriteFile(ok, []byte("{}"+strings.Repeat(" ", 30)),
		0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(big, []byte("{}"+strings.Repeat(" ", 31)),
		0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadState(ok); err != nil {
		t.Fatalf("a file of exactly the limit must load: %v", err)
	}
	if _, err := LoadState(big); err == nil {
		t.Fatal("a file one byte over the limit must fail")
	}
}
