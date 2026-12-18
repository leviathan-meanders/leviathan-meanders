#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Check the vault pins, then build the gate from the index.
set -u
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
unset LM_VAULT LM_DENYLIST GODEBUG
unset GIT_LITERAL_PATHSPECS GIT_GLOB_PATHSPECS GIT_NOGLOB_PATHSPECS
export GIT_NO_REPLACE_OBJECTS=1

# WSL refusal (ADR-0010). Keep in sync with scripts/tier2.sh and
# scripts/ci-check.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  echo "GATE FAIL: WSL is banned (ADR-0010)." >&2
  echo "  fix: use Git Bash on Windows or native Linux." >&2
  exit 1
fi

fail() {
  echo "GATE FAIL: $1" >&2
  echo "  fix: $2" >&2
  exit 1
}

ROOT="$(git rev-parse --show-toplevel)" || exit 1
# A tracked cache folder could plant a Go toolchain, a build cache,
# or a module cache that the build below would trust. Refuse it
# before anything is written there or built. icase catches .CACHE.
TRACKED="$(git -C "$ROOT" ls-files -- ':(icase).cache')" || exit 1
[ -z "$TRACKED" ] || fail "the cache folder .cache is tracked in Git" \
  "remove it from the index with git rm -r --cached .cache"

CACHE="$ROOT/.cache"
mkdir -p "$CACHE/tmp" || exit 1
export TMPDIR="$CACHE/tmp"
WTMP="$TMPDIR"
if command -v cygpath >/dev/null 2>&1; then
  WTMP="$(cygpath -w "$TMPDIR")" || exit 1
fi
export TMP="$WTMP" TEMP="$WTMP" GOTMPDIR="$WTMP"

VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PINS="$VAULT/policy/gate-pins.txt"
EXE=""
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) EXE=".exe" ;;
esac

[ -f "$PINS" ] || fail "the gate pins are missing" \
  "restore the vault pins"

ACT=""
EXP=""
SNAP=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -rf "$SNAP" "$ACT" "$EXP"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
ACT="$(mktemp "$CACHE/tmp/lm-act.XXXXXX")" || exit 1
EXP="$(mktemp "$CACHE/tmp/lm-exp.XXXXXX")" || exit 1

git -C "$ROOT" ls-files -s -- go.mod cmd/lm-gate internal/gate |
  awk '{ print $2 "  " $4 }' | sort > "$ACT" || exit 1
PAT='$2 == "go.mod" || $2 ~ /^(cmd\/lm-gate|internal\/gate)\//'
awk "$PAT" "$PINS" | sort > "$EXP" || exit 1
if ! diff -q "$ACT" "$EXP" >/dev/null; then
  fail "gate source differs from the vault pins" \
    "owner review, then re-pin"
fi
EXPECTED="$(awk '$2 == "scripts/gate.sh" { print $1 }' "$PINS")"
ACTUAL="$(git -C "$ROOT" rev-parse :scripts/gate.sh)"
[ -n "$EXPECTED" ] && [ "$EXPECTED" = "$ACTUAL" ] || fail \
  "the gate launcher differs from the vault pins" \
  "owner review, then re-pin"

# A run killed by SIGKILL (for example after timeout's kill-after)
# skips its EXIT trap. Remove snapshot folders such runs left behind
# more than an hour ago. Keep in sync with ci-check.sh and tier2.sh.
now="$(date +%s)"
for old in "$CACHE"/gate-src.*; do
  [ -d "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  [ "$age" -gt 3600 ] && rm -rf "$old"
done
SNAP="$(mktemp -d "$CACHE/gate-src.XXXXXX")" || exit 1
# Export exactly the pinned blobs that passed the check above, so a
# second index write cannot swap the gate source in between. A
# private temp index does it in two processes, not one per file.
SIDX="$SNAP/.index"
if ! awk '{ printf "100644 %s\t%s\n", $1, $2 }' "$EXP" |
  GIT_INDEX_FILE="$SIDX" git -C "$ROOT" update-index --index-info ||
  ! GIT_INDEX_FILE="$SIDX" git -C "$ROOT" checkout-index -a \
    --prefix="$SNAP/"; then
  fail "cannot export the gate source" "stage the gate files and retry"
fi
rm -f "$SIDX"
# Build inside the private snapshot, so two runs never share a binary.
BIN="$SNAP/lm-gate$EXE"

export GOCACHE="$CACHE/go-build"
export GOMODCACHE="$CACHE/go-mod"
export GOTOOLCHAIN=auto
export GOPROXY=off
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export GOEXPERIMENT=
export CGO_ENABLED=0

if ! ( cd "$SNAP" && go build -buildvcs=false -mod=readonly \
  -o "$BIN" ./cmd/lm-gate ); then
  fail "cannot build the gate" \
    "run go build ./cmd/lm-gate and read the error"
fi
if [ "$#" -eq 0 ]; then
  set -- check
fi
"$BIN" --root "$ROOT" "$@"
status=$?
exit "$status"
