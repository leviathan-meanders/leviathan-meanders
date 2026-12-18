#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Verify reproducible builds of cmd/lm-gate on GitHub Actions.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
if [ "${MODE:-}" != "full" ]; then
  echo "HEAVY FAIL: reproducible build check requires full mode." >&2
  exit 2
fi
# Clear inherited Go settings before any go command, as tier2.sh does.
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export CGO_ENABLED=0

cache_root="$(pwd)/.cache"
mkdir -p "$cache_root/tmp"
export TMPDIR="$cache_root/tmp"
wtmp="$TMPDIR"
if command -v cygpath >/dev/null 2>&1; then
  wtmp="$(cygpath -w "$TMPDIR")"
fi
export TMP="$wtmp" TEMP="$wtmp" GOTMPDIR="$wtmp"

b1=""
b2=""
c1=""
c2=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -rf "$b1" "$b2" "$c1" "$c2"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
b1="$(mktemp "$cache_root/repro-1.XXXXXX")"
b2="$(mktemp "$cache_root/repro-2.XXXXXX")"
c1="$(mktemp -d "$cache_root/repro-c1.XXXXXX")"
c2="$(mktemp -d "$cache_root/repro-c2.XXXXXX")"

GOCACHE="$c1" go build -a -trimpath -buildvcs=false -o "$b1" ./cmd/lm-gate
GOCACHE="$c2" go build -a -trimpath -buildvcs=false -o "$b2" ./cmd/lm-gate

h1="$(sha256sum "$b1" | awk '{print $1}')"
h2="$(sha256sum "$b2" | awk '{print $1}')"
echo "repro build 1: $h1"
echo "repro build 2: $h2"
if [ -z "$h1" ] || [ "$h1" != "$h2" ]; then
  echo "HEAVY FAIL: reproducible build mismatch." >&2
  exit 1
fi
