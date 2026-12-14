#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Push main and tags only when every pushed commit has a receipt.
# Lefthook runs it after every commit (lefthook.yml, ADR-0005).
set -u
unset LM_HOOK_ARGC LM_HOOK_ARG1 LM_HOOK_ARG2
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
unset LM_VAULT LM_DENYLIST GODEBUG
export GIT_NO_REPLACE_OBJECTS=1
export GIT_TERMINAL_PROMPT=0

ROOT="$(git rev-parse --show-toplevel)" || exit 1
VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PINS="$VAULT/policy/gate-pins.txt"
# Temp files live under {CACHE_ROOT}/tmp (./.cache/tmp in development),
# never in the system /tmp (ADR-0003).
TMP="${TMPDIR:-$ROOT/.cache/tmp}"

git_dir="$(git rev-parse --git-dir 2>/dev/null)" || exit 0
for marker in rebase-merge rebase-apply MERGE_HEAD CHERRY_PICK_HEAD \
  REVERT_HEAD sequencer; do
  if [ -e "$git_dir/$marker" ]; then
    echo "[auto-sync] Skipped: git is busy ($marker)."
    exit 0
  fi
done

branch="$(git symbolic-ref --quiet --short HEAD 2>/dev/null)" || exit 0
if [ -z "$branch" ]; then
  exit 0
fi
if [ "$branch" != "main" ]; then
  echo "[auto-sync] GATE FAIL: commits belong on main." >&2
  exit 1
fi
if ! git remote get-url origin >/dev/null 2>&1; then
  echo "[auto-sync] Skipped: no origin remote."
  exit 0
fi

[ -f "$PINS" ] || {
  echo "[auto-sync] GATE FAIL: the gate pins are missing." >&2
  exit 1
}
EXPECTED="$(awk '$2 == "scripts/gate.sh" { print $1 }' "$PINS")"
ACTUAL="$(git -C "$ROOT" rev-parse :scripts/gate.sh)"
if [ -z "$EXPECTED" ] || [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "[auto-sync] GATE FAIL: the launcher is not pinned." >&2
  echo "[auto-sync] fix: owner review, then re-pin." >&2
  exit 1
fi
SCRIPT=""
trap 'rm -f "$SCRIPT"' EXIT
mkdir -p "$TMP" || exit 1
SCRIPT="$(mktemp "$TMP/lm-gate.XXXXXX")" || exit 1
git -C "$ROOT" cat-file blob "$EXPECTED" > "$SCRIPT" || exit 1

if ! timeout --version 2>/dev/null | grep -q "GNU"; then
  echo "GATE FAIL: GNU timeout is missing." >&2
  echo "  fix: install coreutils, then retry." >&2
  exit 1
fi

HEAD_SHA="$(git -C "$ROOT" rev-parse HEAD)" || exit 1
REMOTE_SHA="$(git -C "$ROOT" rev-parse --verify \
  refs/remotes/origin/main 2>/dev/null || true)"
if [ -z "$REMOTE_SHA" ]; then
  case "$(git -C "$ROOT" rev-parse --show-object-format)" in
    sha256) REMOTE_SHA="$(printf '%064d' 0)" ;;
    *) REMOTE_SHA="$(printf '%040d' 0)" ;;
  esac
fi
if ! printf 'refs/heads/main %s refs/heads/main %s\n' \
  "$HEAD_SHA" "$REMOTE_SHA" |
  timeout --kill-after=10 300 "$BASH" "$SCRIPT" verify-push; then
  echo "[auto-sync] Push blocked: verify-push failed or timed out." >&2
  echo "[auto-sync] Read the message above for the reason." >&2
  echo "[auto-sync] The commit is local only. To undo it, run:" >&2
  echo "[auto-sync]   git reset --soft HEAD~1" >&2
  exit 1
fi

echo "[auto-sync] Pushing main and tags to origin..."
# 2300 s covers the pre-push hard stops (spec 00 section 3.1):
# verify-push 300 s, the freeze check 70 s, and Tier 2 1800 s, each
# plus a 10 s kill-after, with about 100 s margin for the network.
if timeout --kill-after=10 2300 git push --follow-tags -u origin main
then
  echo "[auto-sync] Done."
else
  echo "[auto-sync] Push failed. Your commit is safe." >&2
  echo "[auto-sync] Run: git pull --rebase" >&2
  echo "[auto-sync] Then run: git push -u origin main" >&2
  exit 1
fi
