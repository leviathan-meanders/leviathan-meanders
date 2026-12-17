// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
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

// TestNoOperatorInPackageInit: no package-level const or var value in
// the board's production files holds an arithmetic operator or a
// leading minus, because Go coverage never counts one and the
// mutation run reports it uncovered (issue #20, lesson L-062; the
// gate has the same scan, lesson L-051, TC-228).
func TestNoOperatorInPackageInit(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob: %v %d", err, len(files))
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, pos := range initOperators(file) {
			t.Errorf("%s: operator in a package-level value",
				fset.Position(pos))
		}
	}
}

// TestInitOperatorsFindsEach: the scanner finds each operator in a
// package-level value once, and skips one inside a function.
func TestInitOperatorsFindsEach(t *testing.T) {
	src := "package p\nconst a = 1 + 2\nvar b = 3 - 4\n" +
		"const (\n\tc = 5 * 6\n\td = 7 / 8\n\te = 9 % 5\n" +
		"\tf = -1\n)\nvar g = func() int { return 1 + 1 }\n" +
		"var h = \"x\"\nfunc k() int { return 2 * 3 }\n"
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(initOperators(file)); got != 6 {
		t.Errorf("found %d operators, want 6", got)
	}
}

// initOperators returns the position of every + - * / % and leading
// minus in a package-level const or var value.
func initOperators(file *ast.File) []token.Pos {
	var out []token.Pos
	for _, d := range file.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || (g.Tok != token.CONST && g.Tok != token.VAR) {
			continue
		}
		ast.Inspect(g, func(n ast.Node) bool {
			if _, lit := n.(*ast.FuncLit); lit {
				return false
			}
			if b, ok := n.(*ast.BinaryExpr); ok && isArith(b.Op) {
				out = append(out, b.OpPos)
			}
			if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.SUB {
				out = append(out, u.OpPos)
			}
			return true
		})
	}
	return out
}

// isArith reports whether op is + - * / or %.
func isArith(op token.Token) bool {
	return op == token.ADD || op == token.SUB || op == token.MUL ||
		op == token.QUO || op == token.REM
}

// taskLease returns the lease of task id.
func taskLease(t *testing.T, r *rig, id string) time.Time {
	t.Helper()
	for _, k := range r.b.st.Tasks {
		if k.ID == id {
			return k.Lease
		}
	}
	t.Fatalf("no task %s", id)
	return time.Time{}
}

// TestClaimExactMaxPaths allows a claim of exactly MaxPaths paths
// (issue #20 mutation boundary).
func TestClaimExactMaxPaths(t *testing.T) {
	r := start(t)
	id := r.add(t, "many")
	paths := make([]string, MaxPaths)
	for i := range paths {
		paths[i] = "d" + strconv.Itoa(i) + "/"
	}
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: id, Paths: paths})
}

// TestHeartbeatRenewsOnlyOwnTasks: a heartbeat renews the caller's
// tasks and leaves another agent's lease alone (issue #20).
func TestHeartbeatRenewsOnlyOwnTasks(t *testing.T) {
	r := start(t)
	a, c := r.add(t, "a"), r.add(t, "c")
	r.ok(t, Request{Op: "claim", Agent: "w1", Task: a,
		Paths: []string{"a/"}})
	r.ok(t, Request{Op: "claim", Agent: "w2", Task: c,
		Paths: []string{"c/"}})
	before := taskLease(t, r, c)
	r.now = r.now.Add(time.Minute)
	r.ok(t, Request{Op: "heartbeat", Agent: "w1"})
	if !taskLease(t, r, c).Equal(before) {
		t.Fatal("w1's heartbeat renewed w2's task")
	}
	if !taskLease(t, r, a).Equal(r.now.Add(ClaimLease)) {
		t.Fatal("w1's heartbeat did not renew its own task")
	}
}

// TestRetakeTestLockShrinks: taking the test lock again with a
// smaller hard limit shortens its lease, while the commit lock keeps
// the later lease (issue #20).
func TestRetakeTestLockShrinks(t *testing.T) {
	r := claimed(t)
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockCommit})
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 600})
	commit := r.b.st.Locks[LockCommit].Lease
	r.ok(t, Request{Op: "lock", Agent: "w1", Lock: LockTest, Hard: 60})
	if got := r.b.st.Locks[LockCommit].Lease; !got.Equal(commit) {
		t.Fatalf("commit lease = %v, want %v", got, commit)
	}
	want := r.now.Add(60*time.Second + TestExtra)
	if got := r.b.st.Locks[LockTest].Lease; !got.Equal(want) {
		t.Fatalf("test lease = %v, want %v", got, want)
	}
}
