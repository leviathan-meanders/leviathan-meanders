#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Fuzz every target in every scoped package (spec 00 §3.9.3). It runs
# only on GitHub Actions, never on a developer PC.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
case "${MODE:-}" in
  full | scoped) ;;
  *)
    echo "HEAVY FAIL: the heavy scope mode is missing." >&2
    exit 2 ;;
esac
read -ra pk <<< "${PKGS:-}"
if [ "${#pk[@]}" -eq 0 ]; then
  echo "No Go package changed; fuzzing skipped."
  exit 0
fi
for p in "${pk[@]}"; do
  if ! list=$(go test "$p" -list '^Fuzz'); then
    echo "Cannot list fuzz targets in $p."
    exit 1
  fi
  for t in $(printf '%s\n' "$list" | grep '^Fuzz' || true); do
    go test "$p" -run=^$ -fuzz="^${t}$" -fuzztime=60s
  done
done
