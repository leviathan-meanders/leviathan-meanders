// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TC-229: a command that ends on its own keeps its exit code, and its
// output reaches both the caller and the log.
func TestWatchRunPassesExitCode(t *testing.T) {
	t.Parallel()
	for _, want := range []int{0, 3} {
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh",
			"echo hello\nexit "+strconv.Itoa(want)+"\n")
		out, code := runWatch(t, dir, "30", "30", nil, cmd)
		if code != want || out != "hello" {
			t.Errorf("exit %d: got %q exit %d", want, out, code)
		}
		if got := strings.TrimSpace(watchLog(t, dir)); got != "hello" {
			t.Errorf("exit %d: log %q, want hello", want, got)
		}
	}
}

// TC-229: a chatty command that passes its hard limit exits 124, the
// log names the limit, and its whole tree stops, grandchild included.
func TestWatchRunHardLimitStopsTree(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := watchStub(t, dir, "stub.sh", watchTreeStub)
	_, code := runWatch(t, dir, "3", "30", nil, cmd)
	if code != 124 {
		t.Fatalf("got exit %d, want 124 for the hard limit", code)
	}
	log := watchLog(t, dir)
	// On Windows the Git Bash runtime may log a signal note after the
	// last tick; the last line is then that note, not the tick.
	last := strings.Contains(log, "Last log line: tick") ||
		strings.Contains(log, "Last log line: ") &&
			strings.Contains(log, "sigpacket::process")
	if !strings.Contains(log, "hard limit of 3 seconds") || !last {
		t.Errorf("log does not name the hard limit: %q", log)
	}
	if strings.Contains(log, "did not stop, even after KILL") ||
		strings.Contains(log, "also got") {
		t.Errorf("unexpected stuck or signal note in log: %q", log)
	}
	watchPidGone(t, dir, "gpid")
}

// TC-229: a command that ignores TERM is killed after the grace, and
// the watchdog still exits 124 in bounded time.
func TestWatchRunKillsTermIgnorer(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := watchStub(t, dir, "stub.sh", "trap '' TERM\necho $$ > cpid\n"+
		"while :; do echo x; sleep 0.2; done\n")
	start := time.Now()
	_, code := runWatch(t, dir, "3", "30", nil, cmd)
	if code != 124 || time.Since(start) > 25*time.Second {
		t.Fatalf("got exit %d after %v, want 124 within 25s", code,
			time.Since(start))
	}
	watchPidGone(t, dir, "cpid")
}

// TC-229: the tree is still found when ps has no -o and its plain table
// has a one-letter status flag on every row and a user name with a
// space, as Git Bash can print it. A ps stand-in on PATH prints such
// a table. (On Linux the child's own process group is signalled too,
// so this case mainly guards the Git Bash path.)
func TestWatchRunReadsPlainPsTable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "ps"), "#!/bin/bash\n"+
		"case \" $* \" in *\" -o \"*) exit 1 ;; esac\n"+
		"for r in /usr/bin/ps /bin/ps; do [ -x \"$r\" ] && break; done\n"+
		"if \"$r\" -e -o pid= >/dev/null 2>&1; then\n"+
		"  \"$r\" -e -o pid= -o ppid= -o pgid= | awk '\n"+
		"    BEGIN { print \"  PID PPID PGID WINPID TTY UID STIME CMD\" }\n"+
		"    { print \"I\", $1, $2, $3, $1, \"?\",\n"+
		"      \"John Smith\", \"x\" }'\n"+
		"else\n"+
		"  \"$r\" -e | awk 'NR > 1 { $0 = \"S\" substr($0, 2) }\n"+
		"    { print }'\n"+
		"fi\n")
	path := "PATH=" + filepath.ToSlash(bin) +
		string(os.PathListSeparator) + os.Getenv("PATH")
	cmd := watchStub(t, dir, "stub.sh", watchTreeStub)
	if _, code := runWatch(t, dir, "3", "30", []string{path},
		cmd); code != 124 {
		t.Fatalf("got exit %d, want 124 for the hard limit", code)
	}
	watchPidGone(t, dir, "gpid")
}

// TC-229: a quiet command is stopped at the idle limit with exit 125,
// while a chatty one under a short idle limit runs to its end.
func TestWatchRunIdleLimit(t *testing.T) {
	t.Parallel()
	t.Run("quiet", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh", "echo start\nsleep 30\n")
		_, code := runWatch(t, dir, "60", "2", nil, cmd)
		log := watchLog(t, dir)
		if code != 125 || !strings.Contains(log, "idle limit") ||
			!strings.Contains(log, "Last log line: start") {
			t.Errorf("got exit %d, log %q; want 125 naming idle", code, log)
		}
	})
	t.Run("chatty", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh",
			"for i in $(seq 1 14); do echo $i; sleep 0.2; done\n")
		out, code := runWatch(t, dir, "60", "3", nil, cmd)
		lines := strings.Fields(out)
		if code != 0 || len(lines) != 14 || lines[13] != "14" {
			t.Errorf("got exit %d, output %q; want 0 and 1 to 14",
				code, out)
		}
	})
}

// TC-229: bad arguments exit 64 with no output, run nothing, and leave
// no log behind.
func TestWatchRunRefusesBadArguments(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := watchStub(t, dir, "stub.sh", ": > ran\n")
	cases := [][]string{
		{},
		{"5", "5", "run.log", "--"},
		append([]string{"0", "5", "run.log", "--"}, cmd...),
		append([]string{"5", "0", "run.log", "--"}, cmd...),
		append([]string{"05", "5", "run.log", "--"}, cmd...),
		append([]string{"x", "5", "run.log", "--"}, cmd...),
		append([]string{"5", "-1", "run.log", "--"}, cmd...),
		append([]string{"1234567", "5", "run.log", "--"}, cmd...),
		append([]string{"5", "5", "", "--"}, cmd...),
		append([]string{"5", "5", "run.log", "-"}, cmd...),
		append([]string{"5", "5", "run.log"}, cmd...),
		append([]string{"5", "5", ".", "--"}, cmd...),
		append([]string{"5", "5", "no/such/run.log", "--"}, cmd...),
		{"5", "5", "run.log", "--", ""},
	}
	script := repoScript(t, "watch-run.sh")
	for _, args := range cases {
		out, code := runShardScript(t, dir, script, nil, args...)
		if code != 64 || out != "" {
			t.Errorf("%q: got %q exit %d, want 64", args, out, code)
		}
	}
	if watchFileExists(dir, "ran") || watchFileExists(dir, "run.log") {
		t.Error("a refused call ran the command or made the log")
	}
}

// TC-229: with awk missing from PATH, the watchdog exits 64, names
// awk, makes no log, and never runs the command. PATH holds only
// stand-ins for the other tools it checks; bash is called by its full
// path, and kill is a Bash builtin.
func TestWatchRunRefusesMissingAwk(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	for _, n := range []string{"ps", "tail", "wc", "sleep", "tr", "cut",
		"uname", "mktemp", "rm"} {
		writeExec(t, filepath.Join(bin, n), "#!/bin/bash\nexit 99\n")
	}
	watchStub(t, dir, "stub.sh", ": > ran\n")
	out, code := runWatchDriver(t, dir,
		"\"$BASH\" \"$1\" 5 5 run.log -- \"$BASH\" stub.sh 2> w.err\n"+
			"echo $?\n", "PATH="+bin)
	if code != 0 || out != "64" {
		t.Errorf("got %q exit %d, want 64", out, code)
	}
	b, err := os.ReadFile(filepath.Join(dir, "w.err"))
	if err != nil || !strings.Contains(string(b), "awk is missing") {
		t.Errorf("stderr %q does not name awk: %v", b, err)
	}
	if watchFileExists(dir, "ran") || watchFileExists(dir, "run.log") {
		t.Error("the refused call ran the command or made the log")
	}
}

// TC-229: the watchdog refuses a log that is also its own standard
// output or error (it would feed the idle rule forever) and a closed
// standard input, with exit 64 and without running the command.
func TestWatchRunRefusesSelfFeedAndClosedInput(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	watchStub(t, dir, "stub.sh", ": > ran\n")
	out, code := runWatchDriver(t, dir,
		"\"$BASH\" \"$1\" 5 5 run.log -- \"$BASH\" stub.sh >> run.log\n"+
			"a=$?\n"+
			"\"$BASH\" \"$1\" 5 5 err.log -- \"$BASH\" stub.sh 2>> err.log\n"+
			"b=$?\n"+
			"\"$BASH\" \"$1\" 5 5 in.log -- \"$BASH\" stub.sh <&-\n"+
			"echo \"$a $b $?\"\n")
	if code != 0 || out != "64 64 64" {
		t.Errorf("got %q exit %d, want \"64 64 64\"", out, code)
	}
	if watchFileExists(dir, "ran") {
		t.Error("a refused call ran the command")
	}
	if watchFileExists(dir, "in.log") {
		t.Error("the closed-stdin refusal made a log")
	}
}

// TC-229: the caller's standard input reaches the command, as the
// pre-push hook needs for the pushed refs.
func TestWatchRunPassesStdin(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	out, code := runWatchDriver(t, dir,
		"printf 'refs/heads/main x\\n' |\n"+
			"  \"$BASH\" \"$1\" 30 30 run.log -- \"$BASH\" -c cat\n")
	if code != 0 || out != "refs/heads/main x" {
		t.Errorf("got %q exit %d, want the refs line", out, code)
	}
}

// TC-229: TERM, INT, or HUP sent to the watchdog stops the command's
// tree, the watchdog names the signal, and it exits 143, 130, or 129.
// set -m keeps INT live in the background watchdog.
func TestWatchRunStopsOnSignal(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ sig, code string }{{"TERM", "143"},
		{"INT", "130"}, {"HUP", "129"}} {
		t.Run(c.sig, func(t *testing.T) {
			t.Parallel()
			watchSignalCase(t, c.sig, c.code)
		})
	}
}

// watchSignalCase runs one TestWatchRunStopsOnSignal case.
func watchSignalCase(t *testing.T, sig, want string) {
	dir := t.TempDir()
	watchStub(t, dir, "stub.sh",
		"( echo $BASHPID > gpid.tmp; mv gpid.tmp gpid; sleep 30 ) &\n"+
			"wait\n")
	out, code := runWatchDriver(t, dir, "set -m\n"+
		"\"$BASH\" \"$1\" 60 60 run.log -- \"$BASH\" stub.sh 2> w.err &\n"+
		"pid=$!\n"+
		"for i in $(seq 1 100); do\n"+
		"  [ -s gpid ] && break\n  sleep 0.1\ndone\n"+
		"kill -"+sig+" \"$pid\"\n"+
		"code=0\nwait \"$pid\" || code=$?\necho \"$code\"\n")
	if code != 0 || out != want {
		t.Fatalf("%s: got %q exit %d, want the watchdog to exit %s",
			sig, out, code, want)
	}
	b, err := os.ReadFile(filepath.Join(dir, "w.err"))
	if err != nil || !strings.Contains(string(b),
		"WATCH STOP: the watchdog got "+sig) {
		t.Errorf("stderr %q does not name %s: %v", b, sig, err)
	}
	watchPidGone(t, dir, "gpid")
	watchNoTemp(t, dir)
}

// TC-229: a reader that stops reading cannot stall the limit checks:
// with standard output piped into a sleeping reader, a command that
// prints 5 MB and then hangs is still stopped with exit 124 well
// before the reader wakes up.
func TestWatchRunStuckReaderKeepsLimits(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "tail"), "#!/bin/bash\n"+
		"case \" $* \" in *\" -f \"*) echo $$ > tpid.tmp; "+
		"mv tpid.tmp tpid ;; esac\n"+
		"for r in /usr/bin/tail /bin/tail; do "+
		"[ -x \"$r\" ] && break; done\n"+
		"exec \"$r\" \"$@\"\n")
	path := "PATH=" + filepath.ToSlash(bin) +
		string(os.PathListSeparator) + os.Getenv("PATH")
	watchStub(t, dir, "big.sh", "yes | head -c 5000000\nsleep 30\n")
	out, code := runWatchDriver(t, dir,
		"{ \"$BASH\" \"$1\" 2 60 run.log -- \"$BASH\" big.sh 2>/dev/null\n"+
			"  echo $? > code; } | sleep 40 >/dev/null 2>&1 &\n"+
			"r=$!\n"+
			"for i in $(seq 1 300); do\n"+
			"  [ -s code ] && break\n  sleep 0.1\ndone\n"+
			"al=1\nif [ -s tpid ]; then\n"+
			"  tp=$(cat tpid 2>/dev/null || true)\n"+
			"  if [ -n \"$tp\" ] && ! kill -0 \"$tp\" 2>/dev/null; then "+
			"al=0; fi\nfi\n"+
			"kill \"$r\" 2>/dev/null || true\n"+
			"printf '%s %s\\n' \"$(cat code 2>/dev/null || echo none)\" "+
			"\"$al\"\n", path)
	if code != 0 || out != "124 0" {
		t.Errorf("got %q exit %d, want \"124 0\"", out, code)
	}
}

// TC-229: a background process the command leaves behind when it ends
// normally is stopped with a WATCH NOTE, and the command's own exit
// code is kept.
func TestWatchRunStopsLeftovers(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	watchStub(t, dir, "stub.sh",
		"( echo $BASHPID > lpid.tmp; mv lpid.tmp lpid; sleep 30 ) &\n"+
			"while [ ! -s lpid ]; do sleep 0.1; done\n"+
			"sleep 5\necho bye\n")
	out, code := runWatchDriver(t, dir,
		"\"$BASH\" \"$1\" 30 30 run.log -- \"$BASH\" stub.sh 2> w.err\n")
	if code != 0 || out != "bye" {
		t.Fatalf("got %q exit %d, want bye and exit 0", out, code)
	}
	b, err := os.ReadFile(filepath.Join(dir, "w.err"))
	if err != nil || !strings.Contains(string(b), "WATCH NOTE") {
		t.Errorf("stderr %q has no WATCH NOTE: %v", b, err)
	}
	watchPidGone(t, dir, "lpid")
}

// TC-229: a log that already holds text is appended to, and only the
// new output reaches the caller.
func TestWatchRunAppendsToOldLog(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeAt(t, dir, "run.log", "old\n")
	cmd := watchStub(t, dir, "stub.sh", "echo new\n")
	out, code := runWatch(t, dir, "30", "30", nil, cmd)
	if code != 0 || out != "new" {
		t.Errorf("got %q exit %d, want only new and exit 0", out, code)
	}
	if got := watchLog(t, dir); got != "old\nnew\n" {
		t.Errorf("log %q, want old then new", got)
	}
}

// TC-229: an orphan the hung command left earlier (parent now PID 1,
// TERM ignored) is stopped too when the hard limit ends the run. HARD
// is 4 s, so the 2 s tree record sees the orphan before the limit.
func TestWatchRunHardLimitStopsOrphan(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	watchKillLater(t, dir, "orphan.pid")
	cmd := watchStub(t, dir, "stub.sh", watchOrphanStub)
	if _, code := runWatch(t, dir, "4", "60", nil, cmd); code != 124 {
		t.Fatalf("got exit %d, want 124 for the hard limit", code)
	}
	if !watchFileExists(dir, "parent.gone") {
		t.Fatal("the orphan's parent never ended, so no orphan was made")
	}
	watchPidGone(t, dir, "orphan.pid")
}

// TC-229: TERM sent to the watchdog also stops an orphan the command
// left earlier, and the watchdog still exits 143.
func TestWatchRunSignalStopsOrphan(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	watchKillLater(t, dir, "orphan.pid")
	watchStub(t, dir, "stub.sh", watchOrphanStub)
	out, code := runWatchDriver(t, dir, "set -m\n"+
		"\"$BASH\" \"$1\" 60 60 run.log -- \"$BASH\" stub.sh 2> w.err &\n"+
		"pid=$!\n"+
		"for i in $(seq 1 100); do\n"+
		"  [ -e parent.gone ] && break\n  sleep 0.1\ndone\n"+
		"sleep 1\nkill -TERM \"$pid\"\n"+
		"code=0\nwait \"$pid\" || code=$?\necho \"$code\"\n")
	if code != 0 || !strings.HasSuffix(out, "143") {
		t.Fatalf("got %q exit %d, want the watchdog to exit 143", out, code)
	}
	if !watchFileExists(dir, "parent.gone") {
		t.Fatal("the orphan's parent never ended, so no orphan was made")
	}
	watchPidGone(t, dir, "orphan.pid")
}
