#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Refuse a commit while main is red unless it is the fix (spec 00
# §3.9.1). The state read is bounded and fails closed.
# Lefthook runs it at commit-msg (lefthook.yml, ADR-0005).
set -u
if [ "$#" -ge 1 ]; then
  MSG_FILE="$1"
else
  MSG_FILE="${LM_HOOK_ARG1:-}"
fi
unset LM_HOOK_ARGC LM_HOOK_ARG1 LM_HOOK_ARG2
# The pre-commit hook already refuses a partial index (a different
# GIT_INDEX_FILE), so the index read by the freeze check is the one the
# commit will hold.
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
unset LM_VAULT LM_DENYLIST GODEBUG
export GIT_NO_REPLACE_OBJECTS=1
export GIT_TERMINAL_PROMPT=0

ROOT="$(git rev-parse --show-toplevel)" || exit 1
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
  echo "GATE FAIL: the gate launcher is not pinned." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
if [ -z "$MSG_FILE" ]; then
  echo "GATE FAIL: commit-msg needs the message file." >&2
  exit 1
fi
SCRIPT=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -f "$SCRIPT"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
mkdir -p "$HOOK_TMP_DIR" || exit 1
SCRIPT="$(mktemp "$HOOK_TMP_DIR/lm-gate.XXXXXX")" || exit 1
git -C "$ROOT" cat-file blob "$EXPECTED" > "$SCRIPT" || exit 1
if ! timeout --version 2>/dev/null | grep -q "GNU"; then
  echo "GATE FAIL: GNU timeout is missing." >&2
  exit 1
fi
# The message format first: it needs no network (REQ-00-147).
timeout --kill-after=5 60 "$BASH" "$SCRIPT" commit-msg "$MSG_FILE"
status=$?
if [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; then
  echo "GATE FAIL: the message check took longer than 60 seconds." >&2
  echo "  fix: retry; the check reads only the message file." >&2
  exit 1
fi
[ "$status" -eq 0 ] || exit "$status"
timeout --kill-after=5 70 "$BASH" "$SCRIPT" freeze --message "$MSG_FILE"
status=$?
if [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; then
  echo "GATE FAIL: the freeze check took longer than 70 seconds." >&2
  echo "  fix: check the network, then retry." >&2
  exit 1
fi
exit "$status"
