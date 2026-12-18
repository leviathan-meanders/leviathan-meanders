#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Tier 2: vet, tests, and 95% coverage for the gate and coord packages.
# Race tests run in Tier 3 (heavy.yml).
set -u
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GODEBUG
export GIT_NO_REPLACE_OBJECTS=1

# WSL refusal (ADR-0010). Keep in sync with scripts/gate.sh and
# scripts/ci-check.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  echo "GATE FAIL: WSL is banned (ADR-0010)." >&2
  echo "  fix: use Git Bash on Windows or native Linux." >&2
  exit 1
fi

ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1
mkdir -p "$ROOT/.cache" || exit 1
# Resolve a clone's .cache link once, so Go temp and Git see the real folder.
# A failed resolve stops here, before any Go test, and never falls
# back to the system temp folder (TC-140).
if ! CACHE_REAL="$(realpath "$ROOT/.cache")" || [ -z "$CACHE_REAL" ]
then
  echo "TIER2 FAIL: cannot resolve the real path of .cache." >&2
  echo "  fix: repair the .cache folder or link, then retry." >&2
  exit 1
fi
mkdir -p "$CACHE_REAL/tmp" || exit 1
export TMPDIR="$CACHE_REAL/tmp"
WTMP="$TMPDIR"
if command -v cygpath >/dev/null 2>&1; then
  WTMP="$(cygpath -w "$TMPDIR")" || exit 1
fi
export TMP="$WTMP" TEMP="$WTMP" GOTMPDIR="$WTMP"
CEIL="$CACHE_REAL"
if command -v cygpath >/dev/null 2>&1; then
  CEIL="$(cygpath -w "$CEIL")" || exit 1
fi
export GIT_CEILING_DIRECTORIES="$CEIL"

export GOCACHE="$CACHE_REAL/go-build"
export GOMODCACHE="$CACHE_REAL/go-mod"
export GOTOOLCHAIN=auto
export GOPROXY=off
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export GOEXPERIMENT=
export CGO_ENABLED=0

# One private run directory holds the exported tree, a private copy
# of .git, and temp files. Signals exit via EXIT so cleanup stops the
# heartbeat and shards, closes fd 9, and removes the run directory.
WORK=""
HB=""
SHARDS=""
TSTAGE=""
cleanup() {
  trap '' INT TERM HUP
  if [ -n "$HB" ]; then
    kill "$HB" 2>/dev/null || true
    wait "$HB" 2>/dev/null || true
    HB=""
  fi
  if [ -n "$SHARDS" ]; then
    kill "$SHARDS" 2>/dev/null || true
    wait "$SHARDS" 2>/dev/null || true
    SHARDS=""
  fi
  exec 9>&- 2>/dev/null || true
  if [ -n "$TSTAGE" ]; then
    rm -f "$TSTAGE" 2>/dev/null || true
  fi
  if [ -n "$WORK" ]; then
    cd "$ROOT" 2>/dev/null || true
    chmod -R u+w "$WORK" 2>/dev/null || true
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

# Refuse unstaged edits, untracked files, and hidden index flags so
# Tier 2 always tests the exact index tree (TC-140, REQ-00-114).
check_clean() {
  local dirty untracked hidden
  dirty="$(git diff --name-only --ignore-submodules=none)" || exit 1
  if [ -n "$dirty" ]; then
    echo "TIER2 FAIL: unstaged edits exist: $dirty" >&2
    exit 1
  fi
  untracked="$(git ls-files --others --exclude-standard)" || exit 1
  if [ -n "$untracked" ]; then
    echo "TIER2 FAIL: untracked files exist: $untracked" >&2
    exit 1
  fi
  hidden="$(git ls-files -v | grep -v '^H ' || true)"
  if [ -n "$hidden" ]; then
    echo "TIER2 FAIL: hidden index flags exist: $hidden" >&2
    exit 1
  fi
}

check_clean
TREE="$(git write-tree)" || exit 1
echo "Tier 2 tree: $TREE"

# A signed stamp from an earlier pass on this exact tree, Go, and
# platform means nothing changed, so the push does not run the same
# suite twice (spec 00 section 3.1.1, REQ-00-132). Any other state
# runs Tier 2 in full. Example: a ticket stamped once lets you back in.
# The check's stderr goes to a temp file, so go run's own
# "exit status 1" line for a missing stamp does not look like a failure.
# The context also names the git and Bash versions, since the tests
# run both. Each character outside [0-9A-Za-z._+-] becomes _, and the
# whole context is cut to 200 characters. Example: 5.2.37(1)-release
# becomes 5.2.37_1_-release.
ctx_part() { printf "%s" "$1" | tr -c "0-9A-Za-z._+-" "_"; }
GOCTX="$(go env GOOS)-$(go env GOARCH)-$(go env GOVERSION)" || exit 1
GITV="$(git --version)" || exit 1
CTX="$(ctx_part "$GOCTX-$GITV-$BASH_VERSION")" || exit 1
CTX="${CTX:0:200}"
# A run killed by SIGKILL skips its EXIT trap. Remove run folders such
# runs left more than an hour ago; make them writable first, since the
# .git copy holds read-only objects. Keep in sync with gate.sh and
# ci-check.sh.
now="$(date +%s)" || exit 1
for old in "$CACHE_REAL"/tier2.*; do
  [ -d "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  if [ "$age" -gt 3600 ]; then
    chmod -R u+w "$old" 2>/dev/null || true
    rm -rf "$old"
  fi
done
WORK="$(mktemp -d "$CACHE_REAL/tier2.XXXXXX")" || exit 1
mkdir -p "$WORK/src" || exit 1
git archive "$TREE" > "$WORK/tree.tar" || exit 1
(cd "$WORK" && tar -xf tree.tar -C src) || exit 1
rm -f "$WORK/tree.tar"
# Tests that read the Git index need a repo here, never a parent one.
cp -a "$ROOT/.git" "$WORK/src/.git" || exit 1
# Git objects are read-only, and the cache prune keeps a unit that
# holds a read-only file, so make the copy writable at once.
chmod -R u+w "$WORK/src/.git" || exit 1
COPY_TREE="$(git -C "$WORK/src" write-tree)" || COPY_TREE=""
if [ "$COPY_TREE" != "$TREE" ]; then
  echo "TIER2 FAIL: the private .git copy is not at tree $TREE" \
    "(got ${COPY_TREE:-nothing})." >&2
  echo "  fix: stop other Git writes in this checkout, then retry." >&2
  exit 1
fi
cd "$WORK/src" || exit 1
mkdir -p "$WORK/src/.cache/go-shards" || exit 1
if [ -f "$CACHE_REAL/go-shards/times.txt" ]; then
  cp "$CACHE_REAL/go-shards/times.txt" \
    "$WORK/src/.cache/go-shards/times.txt" || exit 1
fi
CHKERR="$WORK/stamp-err"
cov=""
chk_status=0
cov="$(go run ./cmd/lm-gate --root "$ROOT" tier2-stamp check \
  "$TREE" "$CTX" 2> "$CHKERR")" || chk_status=$?
grep -vx 'exit status 1' "$CHKERR" >&2
rm -f "$CHKERR"
if [ "$chk_status" -eq 0 ] && printf "%s\n" "$cov" |
  grep -Eqx '[0-9]{1,3}\.[0-9]'; then
  if awk -v c="$cov" 'BEGIN { exit !(c + 0 >= 95) }'; then
    echo "Tier 2 passed with $cov% coverage for tree $TREE" \
      "(signed stamp of an earlier full run)."
    exit 0
  fi
  echo "Tier 2 runs in full: the stamped coverage is below the floor."
fi

# One test run gives both the pass/fail result and the coverage of the
# gate and coord packages. The profile is private to this run.
COV="$WORK/cover.out"
EVENTS="$WORK/cover.json"
go vet ./... || exit 1
# -timeout stays below the 1800 s hard stop in
# scripts/hooks/pre-push.sh, so a hung test binary ends on its own
# (spec 00 section 3.1). The bound also holds on the sequential path
# of a small machine: go-shards.sh then gives the gate shards and the
# other packages half the timeout each, so 10m + 10m.
# This official run is the authority on skipped Go tests: the -json
# events are read by lm-gate gotest, which prints every failure,
# refuses every skipped test by name, and refuses every declared test
# that never ran.
# The tests run as parallel shards (scripts/go-shards.sh); gotest
# below still checks every declared test ran (REQ-00-131).
# The shards collect output in EVENTS, so the log is quiet for minutes.
# Print a heartbeat to keep a watchdog log growing (E-143, REQ-00-134).
# TIER2_HEARTBEAT_SECONDS overrides the 30 s gap for tests; it must be
# a whole number from 1 to 3600.
HB_SECS="${TIER2_HEARTBEAT_SECONDS:-30}"
case "$HB_SECS" in
  "" | *[!0-9]* | 0* | ?????*)
    echo "TIER2 FAIL: bad heartbeat seconds." >&2
    exit 1
    ;;
esac
if [ "$HB_SECS" -gt 3600 ]; then
  echo "TIER2 FAIL: bad heartbeat seconds." >&2
  exit 1
fi
mkfifo "$WORK/hb.fifo" || exit 1
exec 9<>"$WORK/hb.fifo" || exit 1
heartbeat() {
  while :; do
    read -r -t "$HB_SECS" -u 9 _
    rc=$?
    [ "$rc" -gt 128 ] || break
    echo "Tier 2: test shards still running..."
  done
}
heartbeat &
HB=$!
status=0
# LM_T2_SHARDS (digits, or empty for automatic) is set only by the
# pre-push retry, which runs a stopped Tier 2 in smaller batches.
"$BASH" "$WORK/src/scripts/go-shards.sh" "$EVENTS" "$COV" 20m \
  ${LM_T2_SHARDS:+"$LM_T2_SHARDS"} 9>&- &
SHARDS=$!
wait "$SHARDS" || status=$?
SHARDS=""
kill "$HB" 2>/dev/null || true
wait "$HB" 2>/dev/null || true
HB=""
exec 9>&-
if ! go run ./cmd/lm-gate --root "$ROOT" gotest "$EVENTS"; then
  echo "TIER2 FAIL: the official Go run failed or skipped a test." >&2
  echo "  fix: make every test run and pass; never skip one." >&2
  exit 1
fi
if [ "$status" -ne 0 ]; then
  echo "TIER2 FAIL: go test exited with status $status." >&2
  echo "  fix: read the output above and fix the build or test." >&2
  exit 1
fi
if [ -f "$WORK/src/.cache/go-shards/times.txt" ]; then
  mkdir -p "$CACHE_REAL/go-shards" || exit 1
  TSTAGE="$CACHE_REAL/go-shards/.times.$$.part"
  if ! cp "$WORK/src/.cache/go-shards/times.txt" "$TSTAGE" ||
    ! mv -f "$TSTAGE" "$CACHE_REAL/go-shards/times.txt"; then
    rm -f "$TSTAGE"
    TSTAGE=""
    exit 1
  fi
  TSTAGE=""
fi

cov="$(go tool cover -func="$COV" | tail -1 |
  awk '{ print $3 }' | tr -d '%')"
if [ -z "$cov" ]; then
  echo "TIER2 FAIL: cannot read coverage." >&2
  exit 1
fi
if ! awk -v c="$cov" 'BEGIN { exit !(c + 0 >= 95) }'; then
  echo "TIER2 FAIL: coverage $cov% is below 95%." >&2
  echo "  fix: add tests, do not lower the gate." >&2
  exit 1
fi

cd "$ROOT" || exit 1
check_clean
NOW_TREE="$(git write-tree)" || exit 1
if [ "$NOW_TREE" != "$TREE" ]; then
  echo "TIER2 FAIL: tree changed during Tier 2 ($TREE -> $NOW_TREE)" >&2
  exit 1
fi
cd "$WORK/src" || exit 1
if ! go run ./cmd/lm-gate --root "$ROOT" tier2-stamp write "$TREE" \
  "$cov" "$CTX"; then
  echo "TIER2 NOTE: Tier 2 passed, but no stamp was written;" \
    "the push runs it again." >&2
fi
echo "Tier 2 passed with $cov% coverage for tree $TREE."
