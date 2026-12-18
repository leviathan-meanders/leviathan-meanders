#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Verify every ref on stdin before a push leaves the machine.
# Lefthook runs it at pre-push with the refs on standard input
# (lefthook.yml, use_stdin, ADR-0005).
set -u
if [ "$#" -ge 1 ]; then
  REMOTE="$1"
  REMOTE_URL="${2:-}"
else
  REMOTE="${LM_HOOK_ARG1:-}"
  REMOTE_URL="${LM_HOOK_ARG2:-}"
fi
unset LM_HOOK_ARGC LM_HOOK_ARG1 LM_HOOK_ARG2
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
unset LM_VAULT LM_DENYLIST GODEBUG
export GIT_NO_REPLACE_OBJECTS=1
export GIT_TERMINAL_PROMPT=0

ROOT="$(git rev-parse --show-toplevel)" || exit 1
if [ "$REMOTE" != "origin" ] || [ -z "$REMOTE_URL" ]; then
  echo "GATE FAIL: only the origin remote may be pushed." >&2
  echo "  fix: push origin main." >&2
  exit 1
fi
VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PINS="$VAULT/policy/gate-pins.txt"
HOOK_TMP_DIR="${TMPDIR:-$ROOT/.cache/tmp}"

[ -f "$PINS" ] || {
  echo "GATE FAIL: the gate pins are missing." >&2
  exit 1
}
EXPECTED="$(awk '$2 == "scripts/gate.sh" { print $1 }' "$PINS")"
ACTUAL="$(git -C "$ROOT" rev-parse :scripts/gate.sh)"
if [ -z "$EXPECTED" ] || [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "GATE FAIL: the launcher is not pinned." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
SCRIPT=""
T2=""
WATCH=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -f "$SCRIPT" "$T2" "$WATCH"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
mkdir -p "$HOOK_TMP_DIR" || exit 1
SCRIPT="$(mktemp "$HOOK_TMP_DIR/lm-gate.XXXXXX")" || exit 1
T2="$(mktemp "$HOOK_TMP_DIR/lm-tier2.XXXXXX")" || exit 1
WATCH="$(mktemp "$HOOK_TMP_DIR/lm-watch.XXXXXX")" || exit 1
git -C "$ROOT" cat-file blob "$EXPECTED" > "$SCRIPT" || exit 1

T2_EXPECTED="$(awk '$2 == "scripts/tier2.sh" { print $1 }' "$PINS")"
T2_ACTUAL="$(git -C "$ROOT" rev-parse :scripts/tier2.sh)"
if [ -z "$T2_EXPECTED" ] || [ "$T2_EXPECTED" != "$T2_ACTUAL" ]; then
  echo "GATE FAIL: the Tier 2 script is not pinned." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
git -C "$ROOT" cat-file blob "$T2_EXPECTED" > "$T2" || exit 1
W_EXPECTED="$(awk '$2 == "scripts/watch-run.sh" { print $1 }' "$PINS")"
if [ -z "$W_EXPECTED" ] ||
  [ "$W_EXPECTED" != "$(git -C "$ROOT" rev-parse :scripts/watch-run.sh)" ]
then
  echo "GATE FAIL: the watchdog script is not pinned." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
git -C "$ROOT" cat-file blob "$W_EXPECTED" > "$WATCH" || exit 1

# Tier 2 tests the exported index tree, so the checkout must be
# exactly the pushed commit: no edits and no untracked files.
if [ -n "$(git -C "$ROOT" status --porcelain --untracked-files=all)" ]
then
  echo "GATE FAIL: commit or stash changes before pushing." >&2
  echo "  fix: the push must test the committed tree." >&2
  exit 1
fi
REFS="$(cat)"
HEAD_SHA="$(git -C "$ROOT" rev-parse HEAD)" || exit 1
MAIN_SHA="$(printf "%s\n" "$REFS" |
  awk '$1 == "refs/heads/main" { print $2 }')"
if [ -n "$MAIN_SHA" ] && [ "$MAIN_SHA" != "$HEAD_SHA" ]; then
  echo "GATE FAIL: the pushed main is not the checked-out commit." >&2
  echo "  fix: check out main, then push." >&2
  exit 1
fi

if ! timeout --version 2>/dev/null | grep -q "GNU"; then
  echo "GATE FAIL: GNU timeout is missing." >&2
  echo "  fix: install coreutils, then retry." >&2
  exit 1
fi
# Hard stops from the spec 00 tier table (section 3.1): verify-push
# 300 s, freeze 70 s, then Tier 2 30 minutes (its target is 15).
# The commit-msg hook uses the same 70 s freeze stop.
run_limited() {
  local limit="$1" name="$2" status
  shift 2
  timeout --kill-after=10 "$limit" "$@"
  status=$?
  if [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; then
    echo "GATE FAIL: $name took longer than $limit seconds." >&2
    echo "  fix: find the slow step in the log, then retry." >&2
  fi
  return "$status"
}
printf "%s\n" "$REFS" |
  run_limited 300 "verify-push" "$BASH" "$SCRIPT" verify-push || exit 1
if printf "%s\n" "$REFS" |
  awk '$1 == "refs/heads/main" { found = 1 } END { exit !found }'
then
  run_limited 70 "freeze" "$BASH" "$SCRIPT" freeze --push \
    --url "$REMOTE_URL" || exit 1
fi
# TIER2_OUTER_SECONDS may only tighten the 1800 s outer stop for tests
# (whole number 1..1800, no leading zero); anything else fails closed.
OUTER="${TIER2_OUTER_SECONDS:-1800}"
case "$OUTER" in
  "" | *[!0-9]* | 0* | ?????*)
    echo "GATE FAIL: bad TIER2_OUTER_SECONDS." >&2
    exit 1
    ;;
esac
if [ "$OUTER" -gt 1800 ]; then
  echo "GATE FAIL: bad TIER2_OUTER_SECONDS." >&2
  exit 1
fi
# run_tier2 SHARDS: Tier 2 under the pinned watchdog (spec 00 §3.1,
# REQ-00-142). A run whose log wrote in the last 60 s at 1500 s (the
# Tier 2 heartbeat writes every 30 s) gets more time up to 1740 s,
# under the 1800 s outer stop. SHARDS empty means automatic. The
# watchdog prints its own WATCH FAIL line, so a watchdog stop (124 or
# 125) prints no GATE FAIL here; only the outer stop, which the
# watchdog should always beat, does; it returns 2 and is never retried.
run_tier2() {
  local start status
  mkdir -p "$ROOT/.cache/logs" || return 1
  start=$SECONDS
  LM_T2_SHARDS="$1" WATCH_MAX=1740 timeout --kill-after=10 "$OUTER" \
    "$BASH" "$WATCH" 1500 1500 "$ROOT/.cache/logs/tier2-push-$$.log" \
    -- "$BASH" "$T2"
  status=$?
  if { [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; } &&
    [ $((SECONDS - start)) -ge "$OUTER" ]; then
    echo "GATE FAIL: Tier 2 hit the $OUTER s outer stop." >&2
    echo "  fix: read the WATCH lines in the log, then retry." >&2
    return 2
  fi
  return "$status"
}
# A watchdog stop (124 or 125) is never a pass: Tier 2 runs once more
# from the start in smaller batches (2 shards); a second stop fails.
run_tier2 "" || {
  status=$?
  if [ "$status" -ne 124 ] && [ "$status" -ne 125 ]; then exit 1; fi
  echo "TIER2 NOTE: stopped by a time limit; retrying in 2 shards." >&2
  run_tier2 2 || {
    code=$?
    # An outer stop (2) has already printed its own GATE FAIL and fix.
    if [ "$code" -ne 2 ]; then
      echo "GATE FAIL: Tier 2 failed again after the 2-shard retry." >&2
      echo "  fix: read the Tier 2 log, fix the cause, then push." >&2
    fi
    exit 1
  }
}
# Tier 2 tested the exported index tree. If a file changed or HEAD
# moved while it ran, it may not have tested the pushed commit.
if [ -n "$(git -C "$ROOT" status --porcelain --untracked-files=all)" ] ||
  [ "$(git -C "$ROOT" rev-parse HEAD)" != "$HEAD_SHA" ]; then
  echo "GATE FAIL: the checkout changed while Tier 2 ran." >&2
  echo "  fix: leave the folder alone during the push, then retry." >&2
  exit 1
fi
