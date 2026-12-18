// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TC-244, REQ-00-142: with WATCH_MAX, a run past its hard limit that
// still writes gets more time and keeps its own exit code; a run that
// stalls after the extension stops at the idle limit (125); a run past
// WATCH_MAX stops at the raised hard limit (124); a WATCH_MAX below the
// hard limit is refused (64).
func TestWatchRunExtendsWhileProgressing(t *testing.T) {
	t.Parallel()
	max := []string{"WATCH_MAX=30"}
	t.Run("finishes", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh",
			"for i in $(seq 1 25); do echo $i; sleep 0.2; done\n")
		_, code := runWatch(t, dir, "2", "3", max, cmd)
		log := watchLog(t, dir)
		if code != 0 || !strings.Contains(log, "WATCH EXTEND") ||
			strings.Contains(log, "WATCH FAIL") {
			t.Errorf("got exit %d, log %q; want 0 after one extension",
				code, log)
		}
	})
	t.Run("stalls", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh",
			"for i in $(seq 1 15); do echo $i; sleep 0.2; done\n"+
				"sleep 30\n")
		_, code := runWatch(t, dir, "2", "2", max, cmd)
		if code != 125 || !strings.Contains(watchLog(t, dir),
			"idle limit") {
			t.Errorf("got exit %d; want 125 at the idle limit", code)
		}
	})
	t.Run("cap", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh", watchTreeStub)
		_, code := runWatch(t, dir, "2", "30", []string{"WATCH_MAX=4"},
			cmd)
		if code != 124 || !strings.Contains(watchLog(t, dir),
			"hard limit of 4 seconds") {
			t.Errorf("got exit %d; want 124 at the 4 s cap", code)
		}
		watchPidGone(t, dir, "gpid")
	})
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh", "echo ran\n")
		out, code := runWatch(t, dir, "5", "5", []string{"WATCH_MAX=4"},
			cmd)
		if code != 64 || out != "" {
			t.Errorf("got exit %d, output %q; want 64", code, out)
		}
	})
}

// TC-244, E-158: a run silent before its hard limit gets no extension,
// even with WATCH_MAX set, and stops there (124).
func TestWatchRunNoExtendWhenSilent(t *testing.T) {
	t.Parallel()
	max := []string{"WATCH_MAX=30", "WATCH_RECENT=1"}
	dir := t.TempDir()
	cmd := watchStub(t, dir, "stub.sh", "echo start\nsleep 30\n")
	_, code := runWatch(t, dir, "5", "9", max, cmd)
	log := watchLog(t, dir)
	if code != 124 || strings.Contains(log, "WATCH EXTEND") ||
		!strings.Contains(log, "hard limit of 5 seconds") {
		t.Errorf("got exit %d, log %q; want 124 at 5 s, no extension",
			code, log)
	}
}

// TC-244, E-158: a run that writes only every 2.5 s, like a heartbeat,
// still gets the extension when its last write is inside WATCH_RECENT;
// a WATCH_RECENT that is not a whole number from 1 is refused (64).
func TestWatchRunExtendsSlowWriter(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cmd := watchStub(t, dir, "stub.sh",
		"for i in 1 2 3 4; do echo $i; sleep 2.5; done\n")
	_, code := runWatch(t, dir, "3", "10",
		[]string{"WATCH_MAX=30", "WATCH_RECENT=4"}, cmd)
	if log := watchLog(t, dir); code != 0 ||
		!strings.Contains(log, "WATCH EXTEND") {
		t.Errorf("got exit %d, log %q; want 0 after an extension",
			code, log)
	}
	for _, bad := range []string{"0", "01", "x"} {
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh", "echo ran\n")
		out, code := runWatch(t, dir, "5", "5",
			[]string{"WATCH_RECENT=" + bad}, cmd)
		if code != 64 || out != "" {
			t.Errorf("WATCH_RECENT=%s: exit %d, output %q; want 64",
				bad, code, out)
		}
	}
}

// TC-244, REQ-00-142: WATCH_MAX equal to HARD is accepted and stops at
// the hard limit (124) without extending; invalid WATCH_MAX values are
// refused (64) with no stdout.
func TestWatchRunWatchMaxBoundaries(t *testing.T) {
	t.Parallel()
	t.Run("equal_hard", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cmd := watchStub(t, dir, "stub.sh", "sleep 30\n")
		_, code := runWatch(t, dir, "2", "5", []string{"WATCH_MAX=2"},
			cmd)
		log := watchLog(t, dir)
		if code != 124 || strings.Contains(log, "WATCH EXTEND") ||
			!strings.Contains(log, "hard limit of 2 seconds") {
			t.Errorf("got exit %d, log %q; want 124, no extend",
				code, log)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		t.Parallel()
		for _, bad := range []string{"0", "08", "x", "1000000"} {
			dir := t.TempDir()
			cmd := watchStub(t, dir, "stub.sh", "echo ran\n")
			out, code := runWatch(t, dir, "5", "5",
				[]string{"WATCH_MAX=" + bad}, cmd)
			if code != 64 || out != "" {
				t.Errorf("WATCH_MAX=%s: got %d, %q; want 64",
					bad, code, out)
			}
		}
	})
}

// TC-229, TC-254, REQ-00-134, REQ-00-153: without setsid (as on Git
// Bash), the watchdog still stops an orphan left earlier by the hung
// command and exits 124 at the hard limit.
func TestWatchRunNoSetsidFallback(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "uname"),
		"#!/bin/bash\necho MINGW64_NT-10.0\n")
	path := "PATH=" + filepath.ToSlash(bin) +
		string(os.PathListSeparator) + os.Getenv("PATH")
	watchKillLater(t, dir, "orphan.pid")
	cmd := watchStub(t, dir, "stub.sh",
		"( sleep 30 ) &\n"+watchOrphanStub)
	_, code := runWatch(t, dir, "6", "60", []string{path}, cmd)
	if code != 124 {
		t.Fatalf("got exit %d, want 124 for the hard limit", code)
	}
	if !watchFileExists(dir, "parent.gone") {
		t.Fatal("the orphan's parent never ended, no orphan made")
	}
	watchPidGone(t, dir, "orphan.pid")
}

// TC-229, TC-254, REQ-00-134, REQ-00-153: a TERM arriving while
// give_up is stopping a TERM-trapping child is recorded and noted in
// the log, and the watchdog still kills the child and exits 124.
func TestWatchRunSignalDuringGiveUp(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	watchStub(t, dir, "stub.sh",
		"trap 'echo 1 > term.seen' TERM\n"+
			"echo $$ > cpid\n"+
			"while :; do echo x; sleep 0.2; done\n")
	out, code := runWatchDriver(t, dir,
		"\"$BASH\" \"$1\" 2 30 run.log -- \"$BASH\" stub.sh "+
			">/dev/null 2> w.err &\n"+
			"pid=$!\n"+
			"for i in $(seq 1 100); do\n"+
			"  [ -s term.seen ] && break\n  sleep 0.1\ndone\n"+
			"kill -TERM \"$pid\"\n"+
			"code=0\nwait \"$pid\" || code=$?\necho \"$code\"\n")
	if code != 0 || out != "124" {
		t.Fatalf("got %q exit %d, want 124", out, code)
	}
	const note = "(The watchdog also got TERM meanwhile.)"
	if log := watchLog(t, dir); !strings.Contains(log, note) {
		t.Errorf("log %q lacks %q", log, note)
	}
	watchPidGone(t, dir, "cpid")
}

// TC-229, TC-254, REQ-00-134, REQ-00-153: freeze_tree loops while new
// descendants appear and signal_all never signals the watchdog itself.
func TestWatchRunFreezeTreeGrowthAndSelfGuard(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "uname"),
		"#!/bin/bash\necho MINGW64_NT-10.0\n")
	writeExec(t, filepath.Join(bin, "ps"), freezeSelfGuardPS())
	watchKillLater(t, dir, "g3.pid")
	watchKillLater(t, dir, "g2.pid")
	watchKillLater(t, dir, "selfkid.pid")
	watchStub(t, dir, "stub.sh", "echo $$ > cpid\n"+
		"( echo $BASHPID > g2.pid; exec sleep 300 ) &\n"+
		"( trap '' TERM; echo $BASHPID > g3.t; mv g3.t g3.pid\n"+
		"  exec sleep 9999 ) &\n"+
		"while [ ! -s g2.pid ] || [ ! -s g3.pid ]; do sleep 0.1; done\n"+
		": > ready\nwhile :; do sleep 1; done\n")
	path := "PATH=" + filepath.ToSlash(bin) +
		string(os.PathListSeparator) + os.Getenv("PATH")
	out, code := runWatchDriver(t, dir, "set -m\n"+
		"sleep 300 </dev/null >/dev/null 2>&1 &\n"+
		"skid=$!; echo \"$skid\" > selfkid.pid\n"+
		"trap 'kill -KILL \"$skid\" 2>/dev/null || true' EXIT\n"+
		"\"$BASH\" \"$1\" 60 60 run.log -- \"$BASH\" stub.sh "+
		">/dev/null 2> w.err &\npid=$!; echo \"$pid\" > wpid\n"+
		"for i in $(seq 1 100); do\n"+
		"  [ -e ready ] && break; sleep 0.1\ndone\n"+
		": > sig.sent; kill -TERM \"$pid\"\n"+
		"code=0; wait \"$pid\" || code=$?\n"+
		"if ! kill -0 \"$skid\" 2>/dev/null; then\n"+
		"  echo \"SENTINEL_KILLED\"\nfi\n"+
		"kill -KILL \"$skid\" 2>/dev/null || true\n"+
		"wait \"$skid\" 2>/dev/null || true\necho \"$code\"\n", path)
	if code != 0 || out != "143" {
		t.Fatalf("got %q exit %d, want 143", out, code)
	}
	watchPidGone(t, dir, "g3.pid")
}

func freezeSelfGuardPS() string {
	return "#!/bin/bash\n" +
		"case \" $* \" in *\" -o pid= \"*) exit 1 ;; esac\n" +
		"for r in /usr/bin/ps /bin/ps; do\n" +
		"  [ -x \"$r\" ] && break\ndone\n" +
		"hide=\"\"\nfor f in g2.pid g3.pid selfkid.pid; do\n" +
		"  [ -s \"$f\" ] && hide=\"$hide $(cat \"$f\")\"\ndone\n" +
		"e1=\"\"; e2=\"\"\nif [ -e sig.sent ]; then\n" +
		"  n=0; [ -f ps.n ] && read -r n < ps.n\n" +
		"  n=$((n + 1)); printf '%d\\n' \"$n\" > ps.n\n" +
		"  if [ \"$n\" -eq 1 ] && [ -s wpid ] && [ -s cpid ] &&\n" +
		"     [ -s selfkid.pid ]; then\n" +
		"    e1=\"$(cat wpid) $(cat cpid) $(cat cpid)\"\n" +
		"    e2=\"$(cat selfkid.pid) $(cat wpid) $(cat wpid)\"\n" +
		"  fi\n" +
		"  [ \"$n\" -ge 2 ] && [ -s g2.pid ] &&\n" +
		"    hide=\" $(cat g3.pid 2>/dev/null) \"\n" +
		"  [ \"$n\" -ge 3 ] && hide=\"\"\nfi\n" +
		"( \"$r\" -e -o pid= >/dev/null 2>&1 &&\n" +
		"  \"$r\" -e -o pid= -o ppid= -o pgid= || \"$r\" -e ) |\n" +
		"  awk -v hide=\" $hide \" -v e1=\"$e1\" -v e2=\"$e2\" '\n" +
		"  BEGIN { m = split(hide, h, \" \")\n" +
		"    for (i = 1; i <= m; i++)\n" +
		"      if (h[i] != \"\") drop[h[i]] = 1 }\n" +
		"  { p = $1; if (p !~ /^[0-9]+$/) p = $2\n" +
		"    if (p in drop) next; print }\n" +
		"  END { if (e1 != \"\") print \"I \" e1\n" +
		"        if (e2 != \"\") print \"I \" e2 }'\n"
}

// TC-229, TC-254, REQ-00-134, REQ-00-153: poll 1 records an early
// orphan whose parent exits before poll 2, so the watchdog still stops it.
func TestWatchRunPoll1RecordsEarlyOrphan(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	writeExec(t, filepath.Join(bin, "uname"),
		"#!/bin/bash\necho MINGW64_NT-10.0\n")
	writeExec(t, filepath.Join(bin, "sleep"), "#!/bin/bash\n"+
		"for r in /usr/bin/sleep /bin/sleep; do\n"+
		"  [ -x \"$r\" ] && break\ndone\n"+
		"if [ \"$1\" = 0.5 ] && [ ! -e poll2.done ]; then\n"+
		"  if [ ! -e poll1.seen ]; then\n"+
		"    : > poll1.seen; i=0\n"+
		"    while [ ! -s orphan.pid ] && [ \"$i\" -lt 200 ]; do\n"+
		"      \"$r\" 0.05; i=$((i + 1))\n    done\n    exit 0\n  fi\n"+
		"  : > poll2.done; : > poll1.gate; i=0\n"+
		"  while [ ! -e parent.gone ] && [ \"$i\" -lt 200 ]; do\n"+
		"    \"$r\" 0.05; i=$((i + 1))\n  done\n  exit 0\nfi\n"+
		"exec \"$r\" \"$@\"\n")
	path := "PATH=" + filepath.ToSlash(bin) +
		string(os.PathListSeparator) + os.Getenv("PATH")
	watchKillLater(t, dir, "orphan.pid")
	cmd := watchStub(t, dir, "stub.sh",
		"( ( trap '' TERM; echo $BASHPID > o.tmp\n"+
			"  mv o.tmp orphan.pid; exec sleep 9999 ) &\n"+
			"  i=0; while [ ! -e poll1.gate ] && [ \"$i\" -lt 200 ]; do\n"+
			"    sleep 0.05; i=$((i + 1))\n  done ) &\n"+
			"p=$!\n"+
			"while [ ! -s orphan.pid ]; do sleep 0.05; done\n"+
			"wait \"$p\"; : > parent.gone\n"+
			"while :; do echo tick; sleep 0.2; done\n")
	_, code := runWatch(t, dir, "4", "60", []string{path}, cmd)
	if code != 124 || !watchFileExists(dir, "parent.gone") {
		t.Fatalf("got exit %d, parent.gone=%v; want 124, true",
			code, watchFileExists(dir, "parent.gone"))
	}
	watchPidGone(t, dir, "orphan.pid")
}
