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
mkdir -p "$ROOT/.cache/tmp" || exit 1
# An agent clone links .cache to the main checkout with a Windows
# junction, and Go cannot resolve test temp paths through one. Test temp
# and the Git ceiling use the real folder; the other paths only need
# plain file reads and writes, which work through the junction.
CACHE_REAL="$(cd "$ROOT/.cache" && pwd -P)" || exit 1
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

export GOCACHE="$ROOT/.cache/go-build"
export GOMODCACHE="$ROOT/.cache/go-mod"
export GOTOOLCHAIN=auto
export GOPROXY=off
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export GOEXPERIMENT=
export CGO_ENABLED=0

# Temp files made below. One EXIT trap, set before the first mktemp,
# removes them all, so an early exit leaves no stray file behind.
# rm -f on an empty name does nothing.
CHKERR=""
COV=""
EVENTS=""
trap 'rm -f "$CHKERR" "$COV" "$EVENTS"' EXIT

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
CHKERR="$(mktemp "$ROOT/.cache/stamp-err.XXXXXX")" || exit 1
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

# Remove coverage profiles that SIGKILLed runs left more than an hour
# ago. Keep in sync with gate.sh and ci-check.sh.
now="$(date +%s)"
for old in "$ROOT"/.cache/cover.*; do
  [ -f "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  [ "$age" -gt 3600 ] && rm -f "$old"
done
# One test run gives both the pass/fail result and the coverage of the
# gate and coord packages. The profile is private to this run.
COV="$(mktemp "$ROOT/.cache/cover.XXXXXX")" || exit 1
EVENTS="$(mktemp "$ROOT/.cache/cover.json.XXXXXX")" || exit 1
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
status=0
"$BASH" "$ROOT/scripts/go-shards.sh" "$EVENTS" "$COV" 20m || status=$?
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

check_clean
NOW_TREE="$(git write-tree)" || exit 1
if [ "$NOW_TREE" != "$TREE" ]; then
  echo "TIER2 FAIL: tree changed during Tier 2 ($TREE -> $NOW_TREE)" >&2
  exit 1
fi
if ! go run ./cmd/lm-gate --root "$ROOT" tier2-stamp write "$TREE" \
  "$cov" "$CTX"; then
  echo "TIER2 NOTE: Tier 2 passed, but no stamp was written;" \
    "the push runs it again." >&2
fi
echo "Tier 2 passed with $cov% coverage for tree $TREE."
