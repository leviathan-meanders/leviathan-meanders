#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Build the gate from the checkout and run the public checks.
set -u
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GODEBUG
export GIT_NO_REPLACE_OBJECTS=1

# WSL refusal (ADR-0010). Keep in sync with scripts/gate.sh and
# scripts/tier2.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  echo "GATE FAIL: WSL is banned (ADR-0010)." >&2
  echo "  fix: use Git Bash on Windows or native Linux." >&2
  exit 1
fi

ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1
mkdir -p "$ROOT/.cache/tmp" || exit 1
export TMPDIR="$ROOT/.cache/tmp"
WTMP="$TMPDIR"
if command -v cygpath >/dev/null 2>&1; then
  WTMP="$(cygpath -w "$TMPDIR")" || exit 1
fi
export TMP="$WTMP" TEMP="$WTMP" GOTMPDIR="$WTMP"
# Remove build folders that SIGKILLed runs left more than an hour
# ago. Keep in sync with gate.sh and tier2.sh.
now="$(date +%s)"
for old in "$ROOT"/.cache/gate-ci.*; do
  [ -d "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  [ "$age" -gt 3600 ] && rm -rf "$old"
done
# A private build folder per run, so two runs never share a binary.
CACHE=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -rf "$CACHE"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
CACHE="$(mktemp -d "$ROOT/.cache/gate-ci.XXXXXX")" || exit 1
BIN="$CACHE/lm-gate"
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*) BIN="$BIN.exe" ;;
esac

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

if ! go build -buildvcs=false -mod=readonly -o "$BIN" \
  ./cmd/lm-gate; then
  echo "CI FAIL: cannot build the gate." >&2
  exit 1
fi
"$BIN" --root "$ROOT" check --ci
status=$?
exit "$status"
