#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Differential base-vs-candidate run (spec 00 §3.9.3, gate import row
# 49). It runs only on GitHub Actions, never on a developer PC.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on

# BASE_READ=ok says the GitHub run history was read. Without it an
# empty BASE could mean a failed read, so the run fails closed.
if [ "${BASE_READ:-}" != "ok" ]; then
  echo "HEAVY FAIL: the heavy run history was not read." >&2
  exit 1
fi
BASE="${BASE:-}"
if [ -z "$BASE" ]; then
  echo "No earlier passed heavy run; the differential run is skipped."
  exit 0
fi
# The repo uses SHA-256 object IDs: a base must be 64 lowercase hex.
case "$BASE" in
  *[!0-9a-f]*) base_ok=0 ;;
  *) base_ok=1 ;;
esac
if [ "$base_ok" -ne 1 ] || [ "${#BASE}" -ne 64 ]; then
  echo "HEAVY FAIL: the tested base is not a commit ID." >&2
  exit 1
fi
# A base this clone does not hold (a missing fetch) or a git error
# fails closed; only a real non-ancestor (exit 1) skips the run.
if ! git cat-file -e "$BASE^{commit}" 2>/dev/null; then
  echo "HEAVY FAIL: the tested base is not in this clone." >&2
  exit 1
fi
rc=0
git merge-base --is-ancestor "$BASE" HEAD 2>/dev/null || rc=$?
if [ "$rc" -eq 1 ]; then
  echo "The tested base is not an ancestor; the differential run" \
    "is skipped."
  exit 0
fi
if [ "$rc" -ne 0 ]; then
  echo "HEAVY FAIL: cannot check the tested base (git exit $rc)." >&2
  exit 1
fi

ROOT="$(pwd)"
TMP_ROOT="${RUNNER_TEMP:-$ROOT/.cache}"
BASE_DIR="$TMP_ROOT/base"
DIFF_DIR=""
cleaned=0
cleanup() {
  if [ "$cleaned" -eq 1 ]; then
    return 0
  fi
  cleaned=1
  trap '' INT TERM HUP
  rm -rf -- "$BASE_DIR"
  if [ -n "$DIFF_DIR" ]; then
    rm -rf -- "$DIFF_DIR"
  fi
}
mkdir -p "$TMP_ROOT" "$ROOT/.cache"
trap cleanup EXIT
trap 'cleanup; exit 130' INT
trap 'cleanup; exit 143' TERM
trap 'cleanup; exit 129' HUP
rm -rf -- "$BASE_DIR"
mkdir -p "$BASE_DIR"
DIFF_DIR="$(mktemp -d "$TMP_ROOT/heavy-diff.XXXXXX")"
PASS_BASE="$DIFF_DIR/diff-base.tsv"
PASS_HEAD="$DIFF_DIR/diff-head.tsv"
REGRESSED="$DIFF_DIR/diff-regressed.tsv"
git archive "$BASE" | tar -x -C "$BASE_DIR"
PLAN="scripts/cpu-plan.sh"
if [ ! -f "$PLAN" ]; then
  PLAN="$(dirname "$0")/cpu-plan.sh"
fi
if ! JOBS="$("$BASH" "$PLAN" 2)"; then
  echo "HEAVY FAIL: cannot plan CPU threads." >&2
  exit 1
fi

run_tests() {
  local dir="$1" out="$2" err="$3" rc=0
  ( cd "$dir" && GOMAXPROCS="$JOBS" go test -count=1 -timeout=20m \
    -json ./... ) > "$out" 2> "$err" || rc=$?
  return "$rc"
}

# Written reason (spec 00 §3.12): heavy-diff.sh is a standalone heavy
# Bash script tested under Git Bash on Windows (which ships no jq), and
# it parses go test -json from an archived base commit without compiling
# lm-gate in the base tree.
extract_pass() {
  local input="$1" out="$2"
  awk '
    function field(line, name,   key, pos, rest, i, n, ch) {
      key = "\"" name "\":"
      pos = index(line, key)
      if (pos == 0) return ""
      rest = substr(line, pos + length(key))
      sub(/^[ \t]+/, "", rest)
      if (substr(rest, 1, 1) != "\"") return ""
      rest = substr(rest, 2)
      n = length(rest)
      for (i = 1; i <= n; i++) {
        ch = substr(rest, i, 1)
        if (ch == "\\") { i++; continue }
        if (ch == "\"") return substr(rest, 1, i - 1)
      }
      return ""
    }
    field($0, "Action") == "pass" && field($0, "Test") != "" {
      printf "%s\t%s\n", field($0, "Package"), field($0, "Test")
    }
  ' "$input" | sort -u > "$out"
}

base_rc=0
run_tests "$BASE_DIR" "$DIFF_DIR/diff-base.json" \
  "$DIFF_DIR/diff-base.err" || base_rc=$?
head_rc=0
run_tests "$ROOT" "$DIFF_DIR/diff-head.json" \
  "$DIFF_DIR/diff-head.err" || head_rc=$?
extract_pass "$DIFF_DIR/diff-base.json" "$PASS_BASE"
extract_pass "$DIFF_DIR/diff-head.json" "$PASS_HEAD"
if [ ! -s "$PASS_BASE" ]; then
  echo "HEAVY FAIL: base run had no passing tests" \
    "(exit $base_rc; see diff-base.err)." >&2
  if [ -s "$DIFF_DIR/diff-base.err" ]; then
    tail -n 20 "$DIFF_DIR/diff-base.err" >&2
  fi
  exit 1
fi
if [ "$base_rc" -ne 0 ]; then
  echo "HEAVY FAIL: base run exited $base_rc (see diff-base.err)." >&2
  if [ -s "$DIFF_DIR/diff-base.err" ]; then
    tail -n 20 "$DIFF_DIR/diff-base.err" >&2
  fi
  exit 1
fi
if [ ! -s "$PASS_HEAD" ]; then
  echo "HEAVY FAIL: head run had no passing tests" \
    "(exit $head_rc; see diff-head.err)." >&2
  if [ -s "$DIFF_DIR/diff-head.err" ]; then
    tail -n 20 "$DIFF_DIR/diff-head.err" >&2
  fi
  exit 1
fi
awk -F '\t' 'FILENAME == ARGV[1] { head[$0] = 1; next }
  !($0 in head) { print }' "$PASS_HEAD" "$PASS_BASE" > "$REGRESSED"
awk -F '\t' '
  { if ($1 == "") print $2; else print $1 " " $2 }
' "$REGRESSED" > "$ROOT/.cache/diff-report.txt"
if [ -s "$ROOT/.cache/diff-report.txt" ]; then
  while IFS= read -r line; do
    [ -n "$line" ] || continue
    echo "HEAVY FAIL: regressed test $line" >&2
  done < "$ROOT/.cache/diff-report.txt"
  exit 1
fi
if [ "$head_rc" -ne 0 ]; then
  echo "HEAVY FAIL: head run exited $head_rc (see diff-head.err)." >&2
  if [ -s "$DIFF_DIR/diff-head.err" ]; then
    tail -n 20 "$DIFF_DIR/diff-head.err" >&2
  fi
  exit 1
fi
exit 0
