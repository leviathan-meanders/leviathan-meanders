// SPDX-License-Identifier: Apache-2.0
package gate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// watchStub writes a Bash stand-in called name in dir and returns the
// command that starts it with Git Bash, ready to follow "--".
func watchStub(t *testing.T, dir, name, body string) []string {
	t.Helper()
	writeExec(t, filepath.Join(dir, name), "#!/bin/bash\n"+body)
	return []string{filepath.ToSlash(gitBash(t)), name}
}

// runWatch runs scripts/watch-run.sh in dir with the two limits, the
// log run.log, and the command. It returns the trimmed standard output
// (the command's copied output) and the exit code.
func runWatch(t *testing.T, dir, hard, idle string, env []string,
	cmd []string) (string, int) {
	t.Helper()
	args := append([]string{hard, idle, "run.log", "--"}, cmd...)
	out, code := runShardScript(t, dir, repoScript(t, "watch-run.sh"),
		env, args...)
	watchNoTemp(t, dir)
	return out, code
}

// watchNoTemp fails when a watchdog temp folder (*.watch.*) is left in
// dir after the watchdog has ended.
func watchNoTemp(t *testing.T, dir string) {
	t.Helper()
	left, err := filepath.Glob(filepath.Join(dir, "*.log.watch.*"))
	if err != nil || len(left) != 0 {
		t.Errorf("watchdog temp folders left: %v %v", left, err)
	}
}

// runWatchDriver writes driver.sh in dir and runs it with the path of
// scripts/watch-run.sh as $1, for cases that need a pipe, a signal, or
// a redirection around the watchdog. env is added to the environment.
func runWatchDriver(t *testing.T, dir, body string,
	env ...string) (string, int) {
	t.Helper()
	driver := filepath.Join(dir, "driver.sh")
	writeExec(t, driver, "#!/bin/bash\n"+body)
	out, code := runShardScript(t, dir, driver, env,
		filepath.ToSlash(repoScript(t, "watch-run.sh")))
	watchNoTemp(t, dir)
	return out, code
}

// watchLog reads run.log in dir; a missing log reads as empty.
func watchLog(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "run.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(b)
}

// watchFileExists reports whether name is in dir.
func watchFileExists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

// watchPidGone reads the PID a stand-in wrote to name in dir and checks
// with Git Bash's 'kill -0' that the process has ended, allowing up to
// 3 seconds for the system to remove it. The PID file proves that the
// process started, so the check cannot pass by timing luck.
func watchPidGone(t *testing.T, dir, name string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	pid := strings.TrimSpace(string(b))
	if err != nil || pid == "" {
		t.Fatalf("the process never wrote %s: %v", name, err)
	}
	for end := time.Now().Add(3 * time.Second); ; {
		err := exec.Command(gitBash(t), "-c",
			`kill -0 "$1" 2>/dev/null`, "_", pid).Run()
		if err != nil {
			return
		}
		if time.Now().After(end) {
			t.Fatalf("process %s from %s still runs", pid, name)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// watchTreeStub is a chatty stand-in whose subshell grandchild writes
// its own PID to gpid and would live for 30 seconds. The stand-in
// starts its output only once gpid exists.
const watchTreeStub = "( echo $BASHPID > gpid.tmp; mv gpid.tmp gpid\n" +
	"  sleep 30; : > late ) &\n" +
	"while [ ! -s gpid ]; do sleep 0.1; done\n" +
	"while :; do echo tick; sleep 0.2; done\n"

// watchOrphanStub is a chatty stand-in whose subshell starts a
// grandchild that ignores TERM and writes its PID to orphan.pid. The
// subshell ends after 3 s (and writes parent.gone), so the grandchild
// becomes an orphan only after the watchdog's 2 s record has seen it.
const watchOrphanStub = "( ( trap '' TERM; echo $BASHPID > o.tmp\n" +
	"    mv o.tmp orphan.pid; exec sleep 9999 ) &\n" +
	"  sleep 3; : > parent.gone ) &\n" +
	"while [ ! -s orphan.pid ]; do sleep 0.1; done\n" +
	"while :; do echo tick; sleep 0.2; done\n"

// watchKillLater kills the PID in name in dir when the test ends, so
// a failed case leaves no orphan running.
func watchKillLater(t *testing.T, dir, name string) {
	t.Cleanup(func() {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if pid := strings.TrimSpace(string(b)); err == nil && pid != "" {
			_ = exec.Command(gitBash(t), "-c",
				`kill -KILL "$1" 2>/dev/null`, "_", pid).Run()
		}
	})
}
