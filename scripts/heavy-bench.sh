#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Run each scoped package's benchmarks once (spec 00 §3.9.3). It runs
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
export GOMAXPROCS="${GOMAXPROCS:-1}"
read -ra pk <<< "${PKGS:-}"
if [ "${#pk[@]}" -eq 0 ]; then
  echo "No Go package changed; benchmarks skipped."
  exit 0
fi
go test -run='^$' -bench=. -benchtime=1x "${pk[@]}"
