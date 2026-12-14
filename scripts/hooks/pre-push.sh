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
TMP="${TMPDIR:-$ROOT/.cache/tmp}"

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
trap 'rm -f "$SCRIPT" "$T2"' EXIT
mkdir -p "$TMP" || exit 1
SCRIPT="$(mktemp "$TMP/lm-gate.XXXXXX")" || exit 1
T2="$(mktemp "$TMP/lm-tier2.XXXXXX")" || exit 1
git -C "$ROOT" cat-file blob "$EXPECTED" > "$SCRIPT" || exit 1

T2_EXPECTED="$(awk '$2 == "scripts/tier2.sh" { print $1 }' "$PINS")"
T2_ACTUAL="$(git -C "$ROOT" rev-parse :scripts/tier2.sh)"
if [ -z "$T2_EXPECTED" ] || [ "$T2_EXPECTED" != "$T2_ACTUAL" ]; then
  echo "GATE FAIL: the Tier 2 script is not pinned." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
git -C "$ROOT" cat-file blob "$T2_EXPECTED" > "$T2" || exit 1

# Tier 2 tests the checkout, so the checkout must be exactly the
# pushed commit: no edits and no untracked files.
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
  limit="$1" name="$2"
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
run_limited 1800 "Tier 2" "$BASH" "$T2" || exit 1
# Tier 2 ran on the live checkout. If a file changed or HEAD moved
# while it ran, it did not test the pushed commit.
if [ -n "$(git -C "$ROOT" status --porcelain --untracked-files=all)" ] ||
  [ "$(git -C "$ROOT" rev-parse HEAD)" != "$HEAD_SHA" ]; then
  echo "GATE FAIL: the checkout changed while Tier 2 ran." >&2
  echo "  fix: leave the folder alone during the push, then retry." >&2
  exit 1
fi
