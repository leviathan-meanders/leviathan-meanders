#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Sync review findings from stdin straight to GitHub Issues.
# Line format, pipe separated:
#   ID|SEVERITY|STATUS|TITLE|BODY|COMMIT|TEST
# BODY may use \n for a new line. STATUS is open, fixed, or verified.
# verified requires a full commit on main, a receipt, and a passing test.
set -u
unset GODEBUG
export GIT_NO_REPLACE_OBJECTS=1
export GIT_TERMINAL_PROMPT=0
export GOTOOLCHAIN=auto
export GOPROXY=off
# Clear inherited Go settings before any go command, as tier2.sh does,
# so a go env -w or a go.work file cannot change the test run.
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on

REPO="${1:-}"
ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1
export GOCACHE="$ROOT/.cache/go-build"
export GOMODCACHE="$ROOT/.cache/go-mod"

fail() {
  echo "REVIEW FAIL: $*" >&2
  exit 1
}

command -v gh >/dev/null 2>&1 || fail "gh is missing"
command -v timeout >/dev/null 2>&1 || fail "GNU timeout is missing"

# net runs one network call with a time limit, and never lets it read
# the findings stream on standard input.
net() {
  timeout --kill-after=5 120 "$@" </dev/null && return 0
  echo "REVIEW FAIL: a network call failed or took over 120 s;" \
    "check the connection and run again (re-runs are safe)" >&2
  return 1
}
net gh auth status >/dev/null 2>&1 || fail "gh is not signed in"
ORIGIN_REPO="$(net gh repo view --json nameWithOwner -q .nameWithOwner)" \
  || exit 1
if [ -z "$REPO" ]; then
  REPO="$ORIGIN_REPO"
fi
if [ "$REPO" != "$ORIGIN_REPO" ]; then
  fail "only the origin repository may be updated"
fi

TMP="$(mktemp -d)" || exit 1
trap 'rm -rf "$TMP"' EXIT

# Run the gate only through the pinned launcher, as the hooks do: the
# staged scripts/gate.sh must match the vault pin, and the pinned blob
# (not the working-tree file) is what runs. gate.sh then builds the
# pinned gate source offline.
VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PIN="$(awk '$2 == "scripts/gate.sh" { print $1 }' \
  "$VAULT/policy/gate-pins.txt" 2>/dev/null)"
[ -n "$PIN" ] && [ "$PIN" = "$(git rev-parse :scripts/gate.sh)" ] ||
  fail "the gate launcher is not pinned"
GATE="$TMP/gate.sh"
git cat-file blob "$PIN" > "$GATE" || fail "cannot export the gate"

for label in review gate severity:critical severity:high \
  severity:medium severity:low; do
  net gh label create "$label" --repo "$REPO" --force \
    >/dev/null 2>&1 || true
done

verify_finding() {
  local id="$1" commit="$2" testn="$3"
  case "$commit" in
    *[!0-9a-f]*) fail "$id names a bad commit" ;;
  esac
  if [ "${#commit}" -ne 64 ]; then
    fail "$id names a bad commit"
  fi
  net git fetch --quiet origin main || fail "$id cannot fetch origin"
  base="$(git rev-parse FETCH_HEAD)" || fail "$id has no origin main"
  git cat-file -e "${commit}^{commit}" 2>/dev/null ||
    fail "$id names an unknown commit"
  git merge-base --is-ancestor "$commit" "$base" ||
    fail "$id names a commit that is not on origin/main"
  case "$testn" in
    ""|*[!A-Za-z0-9_]*) fail "$id names a bad test" ;;
  esac
  "$BASH" "$GATE" verify-commit "$commit" ||
    fail "$id has no valid receipt"
  rm -rf "$TMP/src" || fail "cannot clear the test folder"
  mkdir -p "$TMP/src" || fail "cannot create the test folder"
  git archive "$commit" | tar -x -C "$TMP/src" ||
    fail "$id cannot export the commit"
  # The test run is bounded like Tier 2: go test stops itself at 20
  # min, and timeout stops the whole run 60 s later.
  rc=0
  ( cd "$TMP/src" &&
    timeout --kill-after=10 1260 \
      go test ./... -run "^${testn}$" -v -count=1 -timeout=20m ) \
    > "$TMP/test.log" 2>&1 || rc=$?
  case "$rc" in
    0) ;;
    124|137) fail "$id test took over 21 minutes; check for a hang" ;;
    *) fail "$id has a failing test" ;;
  esac
  if grep -q -- "--- SKIP: ${testn} " "$TMP/test.log"; then
    fail "$id test was skipped"
  fi
  if ! grep -q -- "--- PASS: ${testn} " "$TMP/test.log"; then
    fail "$id test did not run"
  fi
}

count=0
# The findings come in on fd 3, so no child command can swallow them.
while IFS='|' read -r -u 3 id sev status title body commit testn; do
  [ -n "$id" ] || continue
  case "$id" in \#*) continue ;; esac
  case "$id" in *[!A-Za-z0-9_-]*) fail "$id has a bad id" ;; esac
  case "$sev" in
    critical|high|medium|low) ;;
    *) fail "$id has a bad severity" ;;
  esac
  case "$status" in
    open|fixed|verified) ;;
    *) fail "$id has a bad status" ;;
  esac
  commit="${commit:-}"
  testn="${testn:-}"
  if [ "$status" = "verified" ]; then
    if [ -z "$commit" ] || [ -z "$testn" ]; then
      fail "$id is verified without commit and test"
    fi
    verify_finding "$id" "$commit" "$testn"
  fi
  labels="review,gate,severity:$sev"
  body="$(printf '%b' "$body")"
  # The scan runs through the pinned launcher, never the worktree.
  if ! printf '%s' "$body" | "$BASH" "$GATE" scan >/dev/null; then
    fail "$id body has a secret or private name"
  fi
  if ! printf '%s' "[$id] $title" |
    "$BASH" "$GATE" scan >/dev/null; then
    fail "$id title has a secret or private name"
  fi
  # Exact title prefix only: a search hit for a similar ID must never
  # be edited, closed, or reopened.
  found="$(net gh issue list --repo "$REPO" --state all --limit 1000 \
    --label review --json number,state,title \
    --jq ".[] | select(.title | startswith(\"[$id] \")) |
      \"\\(.number) \\(.state)\"")" || fail "$id cannot list issues"
  case "$found" in
    *$'\n'*) fail "$id matches more than one issue" ;;
  esac
  if [ -n "$found" ]; then
    num="${found%% *}"
    state="${found##* }"
    net gh issue edit "$num" --repo "$REPO" \
      --title "[$id] $title" --body "$body" \
      --add-label "$labels" >/dev/null || exit 1
    if [ "$status" = "verified" ]; then
      if [ "$state" = "OPEN" ]; then
        net gh issue close "$num" --repo "$REPO" >/dev/null || exit 1
      fi
    else
      if [ "$state" = "CLOSED" ]; then
        net gh issue reopen "$num" --repo "$REPO" >/dev/null || exit 1
      fi
    fi
  else
    url="$(net gh issue create --repo "$REPO" \
      --title "[$id] $title" --body "$body" \
      --label "$labels")" || exit 1
    num="${url##*/}"
    if [ "$status" = "verified" ]; then
      net gh issue close "$num" --repo "$REPO" >/dev/null || exit 1
    fi
  fi
  printf '%s issue=%s\n' "$id" "$num"
  count=$((count + 1))
done 3<&0 </dev/null
printf 'Synced %d findings to GitHub.\n' "$count" >&2
