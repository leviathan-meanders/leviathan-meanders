#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Run the commit gate from the index, after the vault pins match.
# Lefthook runs it at pre-commit (lefthook.yml, ADR-0005).
set -u
unset LM_HOOK_ARGC LM_HOOK_ARG1 LM_HOOK_ARG2
# Git always sets GIT_INDEX_FILE for this hook. A plain commit uses the
# main index; -a, -o, and pathspec commits use a lock or temp index
# that the gate would not see, so they are refused.
idx_abs() {
  ( cd "$(dirname "$1")" 2>/dev/null && printf "%s/%s" "$(pwd -P)" \
    "$(basename "$1")" )
}
if [ -n "${GIT_INDEX_FILE:-}" ]; then
  GOT="$(idx_abs "$GIT_INDEX_FILE")"
  MAIN="$(env -u GIT_INDEX_FILE git rev-parse --path-format=absolute \
    --git-path index)" || exit 1
  if [ -z "$GOT" ] || [ "$GOT" != "$(idx_abs "$MAIN")" ]; then
    echo "GATE FAIL: partial index commits are not allowed." >&2
    echo "  fix: stage all changes with git add -A, then commit." >&2
    exit 1
  fi
fi
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
unset LM_VAULT LM_DENYLIST GODEBUG
export GIT_NO_REPLACE_OBJECTS=1

ROOT="$(git rev-parse --show-toplevel)" || exit 1
VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PINS="$VAULT/policy/gate-pins.txt"
HOOK_TMP_DIR="${TMPDIR:-$ROOT/.cache/tmp}"

[ -f "$PINS" ] || {
  echo "GATE FAIL: the gate pins are missing." >&2
  exit 1
}
ACT=""
EXP=""
SCRIPT=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -f "$ACT" "$EXP" "$SCRIPT"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
mkdir -p "$HOOK_TMP_DIR" || exit 1
ACT="$(mktemp "$HOOK_TMP_DIR/lm-act.XXXXXX")" || exit 1
EXP="$(mktemp "$HOOK_TMP_DIR/lm-exp.XXXXXX")" || exit 1
SCRIPT="$(mktemp "$HOOK_TMP_DIR/lm-gate.XXXXXX")" || exit 1

git -C "$ROOT" ls-files -s -- go.mod cmd/lm-gate internal/gate |
  awk '{ print $2 "  " $4 }' | sort > "$ACT" || exit 1
PAT='$2 == "go.mod" || $2 ~ /^(cmd\/lm-gate|internal\/gate)\//'
awk "$PAT" "$PINS" | sort > "$EXP" || exit 1
if ! diff -q "$ACT" "$EXP" >/dev/null; then
  echo "GATE FAIL: gate source differs from the vault pins." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi
EXPECTED="$(awk '$2 == "scripts/gate.sh" { print $1 }' "$PINS")"
ACTUAL="$(git -C "$ROOT" rev-parse :scripts/gate.sh)"
if [ -z "$EXPECTED" ] || [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "GATE FAIL: the gate launcher differs from the pins." >&2
  echo "  fix: owner review, then re-pin." >&2
  exit 1
fi

git -C "$ROOT" cat-file blob "$EXPECTED" > "$SCRIPT" || exit 1

if ! timeout --version 2>/dev/null | grep -q "GNU"; then
  echo "GATE FAIL: GNU timeout is missing." >&2
  echo "  fix: install coreutils, then retry." >&2
  exit 1
fi
timeout --kill-after=5 120 "$BASH" "$SCRIPT" check
status=$?
if [ "$status" -eq 124 ] || [ "$status" -eq 137 ]; then
  echo "GATE FAIL: the gate took longer than 120 seconds." >&2
  echo "  fix: prune ./.cache and retry." >&2
  exit 1
fi
exit "$status"
