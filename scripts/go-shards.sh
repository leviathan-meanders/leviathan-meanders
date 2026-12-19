#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Run the Go tests as parallel shards and merge their -json events and
# coverage, so the one-at-a-time tests of the big gate package no
# longer run in one long chain (spec 00 section 3.1.1, REQ-00-131).
# Example: four checkout lanes instead of one long queue.
#
# Usage: go-shards.sh EVENTS COVER TIMEOUT [SHARDS]
#   EVENTS  file that gets every shard's go test -json events
#   COVER   coverage profile to write, or "" for no coverage
#   TIMEOUT go test -timeout value, <N>m or <N>s, for example 18m
#   SHARDS  how many shards split internal/gate. Default: cores/2 - 1
#           (at least 1, capped at 3 on Windows), so with the others
#           shard every process fits the cores. Example: 12 cores give
#           5 gate shards on Linux, or 3 on Windows, plus the others
#           shard. A given SHARDS still wins, capped to cores - 1 when
#           other packages exist (at least 1).
# internal/gate is split by test name; every other package runs whole
# in one more shard. lm-gate gotest then checks that every declared
# test ran, so a test left out of every shard fails the run.
# Shards are balanced by the test times of the last run, kept in
# .cache/go-shards/times.txt. The times only move tests between
# shards; they never decide which tests run.
set -u
EVENTS="${1:?events file}"
COVER="${2-}"
TIMEOUT="${3:?timeout}"
SPLIT="./internal/gate"
# Windows default gate shard cap (spec 00 REQ-00-131).
readonly WIN_DEFAULT_SHARD_CAP=3
# The Go settings every gate script pins before it runs go.
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on

cores="$(nproc 2>/dev/null || echo 1)"
case "$cores" in "" | *[!0-9]*) cores=1 ;; esac
[ "$cores" -ge 1 ] || cores=1
win=0
if ! os_name="$(uname -s)" || [ -z "$os_name" ]; then
  echo "SHARD FAIL: cannot detect OS (uname -s failed)." >&2
  echo "  fix: install coreutils on PATH, then retry." >&2
  exit 1
fi
case "$os_name" in
  MINGW*|MSYS*|CYGWIN*) win=1 ;;
esac
auto=$(( cores / 2 - 1 ))
[ "$auto" -ge 1 ] || auto=1
if [ "$win" -eq 1 ] && [ -z "${4:-}" ] && \
  [ "$auto" -gt "$WIN_DEFAULT_SHARD_CAP" ]; then
  auto="$WIN_DEFAULT_SHARD_CAP"
fi
shards="${4:-$auto}"
# SHARDS is 1 to 6 base-10 digits (1 to 999999), read as base 10 so a
# leading zero is not octal and 64-bit math never wraps.
# Example: 08 gives 8; 00 and 1000000 are refused.
case "$shards" in "" | *[!0-9]* | ???????*) shards=0 ;; esac
shards=$(( 10#$shards ))
if [ "$shards" -lt 1 ]; then
  echo "SHARD FAIL: bad shard count." >&2
  echo "  fix: pass a whole number from 1 to 999999 for SHARDS." >&2
  exit 64
fi
# TIMEOUT is <N>m or <N>s with N from 1 to 999999; any other form is
# refused before a test runs. half is half of it in seconds, at least
# 1, for the sequential path below. Example: 20m gives half=600.
case "$TIMEOUT" in
  *m) tnum="${TIMEOUT%m}"; tmul=60 ;;
  *s) tnum="${TIMEOUT%s}"; tmul=1 ;;
  *) tnum="" ;;
esac
case "$tnum" in "" | *[!0-9]* | ???????*) tnum="" ;; esac
if [ -z "$tnum" ] || [ "$(( 10#$tnum ))" -eq 0 ]; then
  echo "SHARD FAIL: bad timeout." >&2
  echo "  fix: pass <N>m or <N>s with N from 1 to 999999." >&2
  exit 64
fi
half=$(( 10#$tnum * tmul / 2 ))
[ "$half" -ge 1 ] || half=1

if ! work="$(mktemp -d "${TMPDIR:-/tmp}/go-shards.XXXXXX")"; then
  echo "SHARD FAIL: cannot create temp folder." >&2
  echo "  fix: check TMPDIR permissions and disk space, then retry." >&2
  exit 1
fi
times_stage=""
pids=()
cleaned=0
# cleanup stops every started shard (TERM, up to 2 s, then KILL),
# waits on every PID, and removes $work and $times_stage (L-083).
cleanup() {
  [ "$cleaned" -eq 1 ] && return 0
  cleaned=1
  local p alive
  trap '' INT TERM HUP
  for p in "${pids[@]}"; do kill -TERM "$p" 2>/dev/null || true; done
  if [ "${#pids[@]}" -gt 0 ]; then
    for _ in $(seq 1 20); do
      alive=0
      for p in "${pids[@]}"; do
        kill -0 "$p" 2>/dev/null && alive=1
      done
      [ "$alive" -eq 0 ] && break
      sleep 0.1
    done
  fi
  for p in "${pids[@]}"; do kill -KILL "$p" 2>/dev/null || true; done
  for p in "${pids[@]}"; do wait "$p" 2>/dev/null || true; done
  rm -rf "$work"
  if [ -n "$times_stage" ]; then rm -f "$times_stage"; fi
}
trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM
trap 'cleanup; exit 129' HUP

# List the split package's top-level tests (compiles once, runs none).
if ! go test -list '^(Test|Fuzz|Example)' "$SPLIT" > "$work/list" \
  2> "$work/list.err"; then
  cat "$work/list.err" "$work/list" >&2
  echo "SHARD FAIL: cannot list the tests of $SPLIT." >&2
  echo "  fix: fix the compile error above, then retry." >&2
  exit 1
fi
grep -E '^(Test|Fuzz|Example)[A-Za-z0-9_]*$' "$work/list" \
  > "$work/names"
if [ ! -s "$work/names" ]; then
  echo "SHARD FAIL: $SPLIT lists no tests." >&2
  echo "  fix: add or restore tests in $SPLIT, then retry." >&2
  exit 1
fi
if ! go list ./... > "$work/pkgs"; then
  echo "SHARD FAIL: cannot list Go packages." >&2
  echo "  fix: fix the Go error above, then retry." >&2
  exit 1
fi
mapfile -t others < <(grep -v '/internal/gate$' "$work/pkgs")

# No CPU overcommit: every process at once x GOMAXPROCS <= cores. The
# other packages take one more slot, so the gate shards are capped to
# leave room for it. When even one gate shard and that slot do not
# fit (one core), the other packages run after the gate shards.
# Example: 2 cores and 3 asked-for shards give 1 gate shard and the
# others shard, 1 thread each.
extra=0
[ "${#others[@]}" -gt 0 ] && extra=1
cap=$(( cores - extra ))
[ "$cap" -ge 1 ] || cap=1
capped=0
if [ "$shards" -gt "$cap" ]; then
  shards="$cap"
  capped=1
fi
slots=$(( shards + extra ))
later=0
TO="$TIMEOUT"
# On the sequential path each of the two phases gets half the
# timeout, so the whole run still ends within TIMEOUT.
if [ "$slots" -gt "$cores" ]; then
  later=1
  slots="$shards"
  TO="${half}s"
fi
threads=$(( cores / slots ))
[ "$threads" -ge 1 ] || threads=1
# Most gate tests wait on child git and bash processes, not the CPU,
# so non-Windows runs 2 parallel tests per thread; Windows caps to
# threads so child git and bash processes do not pile up.
if [ "$win" -eq 1 ]; then
  par="$threads"
else
  par=$(( threads * 2 ))
fi

# plan_shards TIMES DIR N THREADS writes DIR/s0..s(N-1): longest test
# first, each to the shard with the least time so far. A parallel test
# (P) shares its shard's THREADS, so it weighs its time / THREADS; a
# test with no time weighs 1 second. Example: deal the big boxes first, to the
# emptiest van.
plan_shards() {
  local known="$2/known"
  : > "$known"
  if [ -f "$1" ]; then
    awk 'NF == 3 && $2 ~ /^[0-9.]+$/ && $3 ~ /^[PS]$/' "$1" > "$known"
  fi
  # FILENAME, not FNR == NR, marks the times file, so an empty one
  # (a fresh clone or CI) still plans every test. A 0.01 s floor keeps
  # zero-second tests from piling onto one shard.
  awk -v n="$3" -v d="$2" -v th="$4" -v known="$known" '
    FILENAME == known {
      v = ($3 == "P") ? $2 / th : $2
      t[$1] = (v > 0.01) ? v : 0.01
      next
    }
    { name[++m] = $1; w[m] = ($1 in t) ? t[$1] + 0 : 1 }
    END {
      for (i = 2; i <= m; i++) {
        k = name[i]; v = w[i]
        for (j = i - 1; j >= 1 && (w[j] < v || (w[j] == v &&
          name[j] > k)); j--) { name[j + 1] = name[j]; w[j + 1] = w[j] }
        name[j + 1] = k; w[j + 1] = v
      }
      for (i = 1; i <= m; i++) {
        b = 0
        for (s = 1; s < n; s++) if (load[s] < load[b]) b = s
        load[b] += w[i]
        print name[i] > (d "/s" b)
      }
    }' "$known" "$2/names"
}

# save_times EVENTS keeps each top-level internal/gate test time, and
# P when it ran in parallel, for the next run's plan. It writes a
# temp file with a unique name, then moves it over times.txt, so two
# runs at once never clobber each other's temp file. A failed write
# removes its temp file.
save_times() {
  mkdir -p .cache/go-shards || return 0
  times_stage="$(mktemp .cache/go-shards/times.new.XXXXXX)" || return 0
  if awk '/"Package":"[^"]*\/internal\/gate"/ &&
    match($0, /"Test":"[A-Za-z0-9_]*"/) {
      name = substr($0, RSTART + 8, RLENGTH - 9)
      if ($0 ~ /"Action":"pause"/) p[name] = 1
      if ($0 ~ /"Action":"pass"/ && match($0, /"Elapsed":[0-9.]+/))
        e[name] = substr($0, RSTART + 10, RLENGTH - 10)
    }
    END { for (k in e) print k, e[k], (k in p) ? "P" : "S" }' "$1" \
    > "$times_stage" && mv "$times_stage" "$times"; then
    times_stage=""
    return 0
  fi
  rm -f "$times_stage"
  times_stage=""
  return 1
}

# run_shard ID PATTERN PKG... starts one shard in the background. The
# others shard (ID x) builds and runs one package at a time (-p 1), so
# it stays inside its GOMAXPROCS slot.
run_shard() {
  local id="$1" pat="$2"
  shift 2
  local cov=() one=()
  if [ -n "$COVER" ]; then
    cov=(-coverprofile="$work/cov$id" -coverpkg="$SPLIT,./internal/coord")
  fi
  [ "$id" = x ] && one=(-p 1)
  GOMAXPROCS="$threads" go test -json -count=1 -parallel="$par" \
    "${one[@]}" -timeout="$TO" -run "$pat" "${cov[@]}" "$@" \
    > "$work/ev$id" 2> "$work/err$id" &
}

times=".cache/go-shards/times.txt"
# One gate shard needs no name list or times balance: a short regex
# matches every top-level test without hitting Windows's 32767 cap.
if [ "$shards" -eq 1 ]; then
  printf '%s' '^(Test|Fuzz|Example)' > "$work/pat0"
else
  plan_shards "$times" "$work" "$shards" "$threads"
  # Build every pattern before any test runs. Windows caps a command
  # line at 32767 characters, so a pattern past 30000 is refused. When
  # the cores capped the shard count, more shards cannot be asked for.
  for f in "$work"/s*; do
    pat="^($(paste -sd'|' "$f"))\$"
    if [ "${#pat}" -gt 30000 ] && [ "$capped" -eq 1 ]; then
      echo "SHARD FAIL: the test-name pattern is too long;" \
        "the shard count is capped at $shards by the cores." >&2
      echo "  fix: use a host with more cores or shorten test names." >&2
      exit 1
    elif [ "${#pat}" -gt 30000 ]; then
      echo "SHARD FAIL: the test-name pattern is too long;" \
        "raise the shard count." >&2
      echo "  fix: pass a higher SHARDS value (up to your core cap)." >&2
      exit 1
    fi
    printf '%s' "$pat" > "$work/pat${f##*/s}"
  done
fi
for f in "$work"/pat*; do
  run_shard "${f##*/pat}" "$(cat "$f")" "$SPLIT"
  pids+=("$!")
done
if [ "$extra" -eq 1 ] && [ "$later" -eq 0 ]; then
  run_shard x '.*' "${others[@]}"
  pids+=("$!")
fi
status=0
for p in "${pids[@]}"; do
  wait "$p" || status=1
done
pids=()
if [ "$extra" -eq 1 ] && [ "$later" -eq 1 ]; then
  run_shard x '.*' "${others[@]}"
  pids+=("$!")
  wait "$!" || status=1
  pids=()
fi
cat "$work"/err* >&2
if ! cat "$work"/ev* > "$EVENTS"; then
  echo "SHARD FAIL: cannot write merged events file." >&2
  echo "  fix: check EVENTS permissions and disk space, then retry." >&2
  exit 1
fi
[ "$status" -eq 0 ] && save_times "$EVENTS"
if [ -n "$COVER" ]; then
  # One mode line, then every block; go tool cover adds up the same
  # block seen by different shards.
  if [ ! -f "$work/cov0" ]; then
    echo "SHARD FAIL: missing shard 0 coverage file." >&2
    echo "  fix: inspect the failing shard output in EVENTS, then retry." \
      >&2
    exit 1
  fi
  if ! head -1 "$work/cov0" > "$COVER"; then
    echo "SHARD FAIL: cannot write merged coverage file." >&2
    echo "  fix: check COVER permissions and disk space, then retry." >&2
    exit 1
  fi
  for c in "$work"/cov*; do
    if ! tail -n +2 "$c" >> "$COVER"; then
      echo "SHARD FAIL: cannot write merged coverage file." >&2
      echo "  fix: check COVER permissions and disk space, then retry." >&2
      exit 1
    fi
  done
fi
exit "$status"
