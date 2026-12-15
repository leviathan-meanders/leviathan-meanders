#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# watch-run.sh HARD_SECONDS IDLE_SECONDS LOGFILE -- COMMAND [ARGS...]:
# run COMMAND under a watchdog, so a long step never stalls silently
# (spec 00 REQ-00-134, E-143, TC-229). Output goes to LOGFILE; a copier
# process copies it to standard output, so a stuck reader never stops
# the checks. Past HARD_SECONDS, or with no log write for IDLE_SECONDS,
# it freezes and stops the whole process tree (STOP, TERM, then KILL),
# prints one WATCH FAIL line with the last log line, and exits 124
# (hard) or 125 (idle). Else it exits with COMMAND's code, after it
# stops any process COMMAND left behind; a limit or a signal stops
# those too. Bad arguments exit 64 before anything runs. INT, TERM, or
# HUP stop the tree (exit 130, 143, 129).
# Example: watch-run.sh 1800 300 .cache/t2.log -- "$BASH" scripts/x.sh
# Callers: one LOGFILE per run (two runs sharing one keep each other
# alive), never the caller's own output. Tools that buffer into a file
# look quiet, so IDLE sits above the longest normal silence. COMMAND
# may exit 124 or 125 itself; trust the WATCH FAIL line. Background
# jobs ignore INT, so the watchdog catches it.
# Put LOGFILE under {CACHE_ROOT} (.cache/ in development): the temp
# folder sits next to it, and a SIGKILL of the watchdog leaves it.
# Limit: Git Bash cannot see a native grandchild (a test binary); it
# ends at its own inner limit (spec 00 §3.1). On Linux COMMAND runs
# under setsid, so its whole process group is signalled, and leftovers
# are found only through that group. Git Bash has no groups, so there
# a leftover is a recorded process whose parent is PID 1 or another
# recorded one; such an orphan stays recorded while it runs. The tree
# is recorded every 2 s and once more when the child is first seen to
# have ended; this is best effort, so a process started and orphaned
# between two records can still be missed on Git Bash.
set -euo pipefail

# Check interval, TERM-to-KILL grace, copier finish time (seconds), and
# checks between two tree records (4 x 0.5 s = every 2 s).
readonly POLL=0.5 GRACE=5 FLUSH=5 RECORD_EVERY=4

child="" copier="" log="" got_signal="" tmp="" root="" group=""
shown=0 own_group=0 ps_o=0 stopping=0
known=()

# say TEXT: print TEXT on standard error; a broken stderr is ignored.
say() {
  (echo "$1" >&2 2>/dev/null) || true
}

# usage REASON: print the usage line and the reason, then exit 64.
usage() {
  say "usage: watch-run.sh HARD_SECONDS IDLE_SECONDS LOGFILE --\
 COMMAND [ARGS...]"
  say "refused: $1"
  exit 64
}

# is_limit VALUE: true for a whole number from 1 to 999999 with no
# leading zero, so Bash never compares a number that is too long.
is_limit() {
  case "$1" in
    "" | *[!0-9]* | 0* | ???????*) return 1 ;;
  esac
  return 0
}

# check_args ARGS...: refuse bad arguments before anything runs. The
# log is created last, so a refused call leaves no file behind.
check_args() {
  local tool
  [ "$#" -ge 5 ] || usage "too few arguments"
  is_limit "$1" || usage "HARD_SECONDS must be a whole number from 1"
  is_limit "$2" || usage "IDLE_SECONDS must be a whole number from 1"
  [ -n "$3" ] || usage "LOGFILE is empty"
  [ "$4" = "--" ] || usage "the fourth argument must be --"
  [ -n "$5" ] || usage "COMMAND is empty"
  [ ! -d "$3" ] || usage "LOGFILE $3 is a folder"
  for tool in ps awk tail wc kill sleep tr cut uname mktemp rm; do
    command -v "$tool" >/dev/null 2>&1 || usage "$tool is missing"
  done
  if ! (exec 9<&0) 2>/dev/null; then
    usage "standard input is closed; give </dev/null instead"
  fi
  if [ /dev/stdout -ef "$3" ] || [ /dev/stderr -ef "$3" ]; then
    usage "LOGFILE $3 is also standard output or error"
  fi
  if ! { : >> "$3"; } 2>/dev/null; then
    usage "cannot write LOGFILE $3"
  fi
}

# log_changed: true when the log was written since the last call. A
# time stamp check against a mark file starts no extra process.
log_changed() {
  [ "$log" -nt "$tmp/mark" ] || return 1
  echo x > "$tmp/mark"
}

# ps_table: print "PID PPID PGID" per process. Linux ps takes -o. Git
# Bash ps has no -o; its table starts PID PPID PGID after an optional
# status flag (I, S, O), which is dropped. Other rows are skipped.
ps_table() {
  local out
  if [ "$ps_o" = 1 ] &&
    out=$(ps -e -o pid= -o ppid= -o pgid= 2>/dev/null); then
    printf '%s\n' "$out"
    return 0
  fi
  ps -e 2>/dev/null | awk '
    $1 !~ /^[0-9]+$/ { $1 = ""; $0 = $0 }
    $1 ~ /^[0-9]+$/ && $2 ~ /^[0-9]+$/ && $3 ~ /^[0-9]+$/ {
      print $1, $2, $3
    }' || true
}

# tree_of PIDS...: print the given PIDs and every descendant, each
# once, so a strange table cannot loop.
tree_of() {
  ps_table | awk -v roots="$*" '
    $1 != $2 { kids[$2] = kids[$2] " " $1 }
    END {
      n = split(roots, queue, " ")
      for (i = 1; i <= n; i++) seen[queue[i]] = 1
      for (i = 1; i <= n; i++) {
        print queue[i]
        m = split(kids[queue[i]], c, " ")
        for (j = 1; j <= m; j++) {
          if (!(c[j] in seen)) { seen[c[j]] = 1; n++; queue[n] = c[j] }
        }
      }
    }' || printf '%s\n' "$@"
}

# job_running PID: true while Bash's own job table lists PID, so a new
# process that reused the PID never matches. No extra process starts.
job_running() {
  local p
  [ -n "$1" ] || return 1
  jobs -rp > "$tmp/jobs" 2>/dev/null
  while IFS= read -r p; do
    [ "$p" != "$1" ] || return 0
  done < "$tmp/jobs"
  return 1
}

# child_running: true while the child runs.
child_running() { job_running "$child"; }

# signal_all SIG PIDS...: send SIG to each PID, never to PID 0 or 1,
# the watchdog, or the copier. On Linux the child's own group gets SIG
# too, so a hidden or re-parented member of the group is reached.
signal_all() {
  local sig="$1" p
  shift
  if [ "$own_group" = 1 ] && child_running; then
    kill "-$sig" -- "-$child" 2>/dev/null || true
  fi
  for p in "$@"; do
    case "$p" in "" | *[!0-9]*) continue ;; esac
    [ "$p" -gt 1 ] && [ "$p" != "$$" ] && [ "$p" != "$copier" ] ||
      continue
    kill "-$sig" "$p" 2>/dev/null || true
  done
}

# alive PIDS...: print the PIDs that still run.
alive() {
  local p
  for p in "$@"; do
    if kill -0 "$p" 2>/dev/null; then echo "$p"; fi
  done
}

# freeze_tree ROOTS...: STOP the tree and read it again, up to 5 rounds,
# until it stops growing, so nothing forks past the stop. Prints PIDs.
freeze_tree() {
  local round n pids=()
  mapfile -t pids < <(tree_of "$@")
  for ((round = 0; round < 5; round++)); do
    signal_all STOP "${pids[@]}"
    n="${#pids[@]}"
    mapfile -t pids < <(tree_of "${pids[@]}")
    [ "${#pids[@]}" -gt "$n" ] || break
  done
  printf '%s\n' "${pids[@]}"
}

# stop_tree ROOTS...: freeze the tree, send TERM and CONT, wait up to
# GRACE seconds, then KILL every one left and any child it started.
stop_tree() {
  local i pids=() left=()
  mapfile -t pids < <(freeze_tree "$@")
  signal_all TERM "${pids[@]}"
  signal_all CONT "${pids[@]}"
  for ((i = 0; i < GRACE * 2; i++)); do
    mapfile -t left < <(alive "${pids[@]}")
    [ "${#left[@]}" -gt 0 ] || return 0
    sleep 0.5
  done
  mapfile -t pids < <(tree_of "${left[@]}")
  signal_all KILL "${pids[@]}"
}

# wait_for SECONDS PID: wait up to SECONDS while job PID runs, in
# quarter-second steps; return 1 if it still runs at the end.
wait_for() {
  local i
  for ((i = 0; i < $1 * 4; i++)); do
    job_running "$2" || return 0
    sleep 0.25
  done
  ! job_running "$2"
}

# wait_gone: give a killed child GRACE seconds to end, so the watchdog
# never hangs on a child even KILL cannot end (Linux disk wait, or a
# Windows refusal). Collects the child, or returns 1.
wait_gone() {
  wait_for "$GRACE" "$child" || return 1
  wait "$child" 2>/dev/null || true
}

# finish_copier: the copier ends soon after the child (tail --pid). It
# gets FLUSH seconds, then KILL, so a stuck reader delays exit little.
finish_copier() {
  [ -n "$copier" ] || return 0
  wait_for "$FLUSH" "$copier" || kill -KILL "$copier" 2>/dev/null || true
  wait "$copier" 2>/dev/null || true
  copier=""
}

# leftovers: print each process the command left, never root. Linux:
# the saved group only (a reused PID there may have parent PID 1). Git
# Bash: each recorded orphan; the parent check spares a reused PID.
leftovers() {
  local ids="${known[*]}"
  if [ -n "$group" ]; then ids=""; fi
  ps_table | awk -v ids="$ids" -v root="$root" -v grp="${group:-0}" '
    BEGIN { n = split(ids, k, " "); for (i = 1; i <= n; i++) mine[k[i]] = 1 }
    $1 == root { next }
    grp && $3 == grp { print $1; next }
    !grp && $1 in mine && ($2 == 1 || $2 in mine) { print $1 }'
}

# record_tree: remember the child's tree, to find leftovers after the
# child ends. A read with the child alone keeps the last record. On Git
# Bash a recorded orphan stays recorded, so a later record keeps it.
record_tree() {
  local now=() kept=()
  mapfile -t now < <(tree_of "$child")
  [ "${#now[@]}" -gt 1 ] || return 0
  if [ -z "$group" ]; then mapfile -t kept < <(leftovers); fi
  known=("${now[@]}" "${kept[@]}")
}

# reap_leftovers: stop each leftover (STOP, TERM, then KILL). It runs
# after a normal exit, a limit, or a signal, once the child's own tree
# is stopped, using the PID and group saved when the child started.
reap_leftovers() {
  local left=()
  mapfile -t left < <(leftovers)
  [ "${#left[@]}" -gt 0 ] || return 0
  stop_tree "${left[@]}"
  say "WATCH NOTE: the command left ${#left[@]} process(es) running;\
 the watchdog stopped them."
}

# cleanup: on any exit, stop the child tree and the copier if they
# still run, and remove the temp folder, so nothing is left behind.
cleanup() {
  if child_running; then stop_tree "$child"; fi
  if job_running "$copier"; then
    kill -KILL "$copier" 2>/dev/null || true
  fi
  if [ -n "$tmp" ]; then rm -rf "$tmp" 2>/dev/null || true; fi
}

# on_signal NAME CODE: the watchdog was asked to stop; stop the tree
# and any leftover. During give_up the signal is only noted, so the
# limit report wins.
on_signal() {
  if [ "$stopping" = 1 ]; then
    got_signal="$1"
    return 0
  fi
  stopping=1
  trap '' INT TERM HUP
  if child_running; then stop_tree "$child"; fi
  child=""
  reap_leftovers
  cleanup
  copier=""
  say "WATCH STOP: the watchdog got $1, so it stopped the command."
  exit "$2"
}

# give_up KIND LIMIT: stop the tree and any leftover, then report the
# limit (KIND is hard or idle) and the last log line, in the log and
# on stderr.
give_up() {
  local last msg code=124 stuck=""
  stopping=1
  {
    stop_tree "$child"
    wait_gone || stuck=" Process $child did not stop, even after KILL."
  } 2>/dev/null
  child=""
  reap_leftovers
  finish_copier
  last=$(tail -n 1 "$log" 2>/dev/null | tr -d '\r\n' | cut -c 1-200) ||
    last=""
  if [ "$1" = hard ]; then
    msg="it ran longer than its hard limit of $2 seconds"
  else
    code=125
    msg="its log did not grow for $2 seconds (idle limit)"
  fi
  msg="WATCH FAIL: the command was stopped because $msg.$stuck"
  msg="$msg Last log line: ${last:-(none)}"
  if [ -n "$got_signal" ]; then
    msg="$msg (The watchdog also got $got_signal meanwhile.)"
  fi
  { echo "$msg" >> "$log"; } 2>/dev/null || true
  say "$msg"
  exit "$code"
}

# watch_child HARD IDLE: check the limits until the child ends, then
# exit with its code. SECONDS counts whole seconds, so a limit is hit
# only after its full time, never early; a child that ended during
# the sleep keeps its own exit code. The tree is recorded once more
# when the child is first seen to have ended, before it is collected,
# so a command that ends fast still has its leftovers found.
watch_child() {
  local polls=0 begin=$SECONDS last_change=$SECONDS code=0
  while child_running; do
    sleep "$POLL"
    child_running || break
    polls=$((polls + 1))
    if [ "$((polls % RECORD_EVERY))" -eq 1 ]; then record_tree; fi
    if log_changed; then last_change=$SECONDS; fi
    if ((SECONDS - begin > $1)); then give_up hard "$1"; fi
    if ((SECONDS - last_change > $2)); then give_up idle "$2"; fi
  done
  record_tree
  wait "$child" || code=$?
  child=""
  finish_copier
  reap_leftovers
  exit "$code"
}

# start_child COMMAND...: start the command in the background, output
# in the log. A background job would read /dev/null, so the caller's
# stdin is passed on by hand. On Linux it gets its own session, whose
# group id is its PID. Both are saved for the leftover search.
start_child() {
  local in
  exec {in}<&0
  if [ "$own_group" = 1 ]; then
    setsid -w "$@" <&"$in" {in}<&- >> "$log" 2>&1 &
  else
    "$@" <&"$in" {in}<&- >> "$log" 2>&1 &
  fi
  child=$!
  root="$child"
  if [ "$own_group" = 1 ]; then group="$child"; fi
  exec {in}<&-
}

# start_copier: copy new log bytes (after the bytes the log held before
# this run) to stdout from a separate process that ends with the child.
start_copier() {
  tail -c "+$((shown + 1))" --pid="$child" -s "$POLL" -f "$log" \
    </dev/null 2>/dev/null &
  copier=$!
}

main() {
  local hard idle
  check_args "$@"
  hard="$1" idle="$2" log="$3"
  shift 4
  shown=$(wc -c < "$log") || shown=0
  shown=$((shown + 0))
  tmp=$(mktemp -d "$log.watch.XXXXXX")
  echo x > "$tmp/mark"
  if ps -e -o pid= >/dev/null 2>&1; then ps_o=1; fi
  case "$(uname -s)" in
    CYGWIN* | MINGW* | MSYS*) ;;
    *) if command -v setsid >/dev/null 2>&1; then own_group=1; fi ;;
  esac
  trap cleanup EXIT
  trap 'on_signal INT 130' INT
  trap 'on_signal TERM 143' TERM
  trap 'on_signal HUP 129' HUP
  start_child "$@"
  start_copier
  watch_child "$hard" "$idle"
}

main "$@"
