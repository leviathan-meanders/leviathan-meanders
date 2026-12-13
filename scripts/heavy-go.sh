#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Run one heavy Go test pass (race, integration, or flaky) over the
# heavy scope that MODE and PKGS name (spec 00 §3.9.3). It runs only on
# GitHub Actions, never on a developer PC (ADR-0019).
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
# Clear inherited Go settings before any go command, as tier2.sh does.
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
case "${1:-}" in
  race)
    flags=(-race) tags=() out=.cache/race.json count=1 ;;
  integration)
    flags=(-tags=integration) tags=(--tags integration)
    out=.cache/integration.json count=1 ;;
  flaky)
    flags=(-shuffle=on) tags=() out=.cache/flaky.json count=3 ;;
  *)
    echo "usage: heavy-go.sh race|integration|flaky" >&2
    exit 64 ;;
esac
case "${MODE:-}" in
  full) pk=(./...) only=() ;;
  scoped)
    read -ra pk <<< "${PKGS:-}"
    only=(--only "${PKGS:-}") ;;
  *)
    echo "HEAVY FAIL: the heavy scope mode is missing." >&2
    exit 2 ;;
esac
if [ "${#pk[@]}" -eq 0 ]; then
  echo "No Go package changed; $1 tests skipped (spec 00 §3.9.3)."
  exit 0
fi
mkdir -p .cache
status=0
go test -json "${flags[@]}" -count="${count:-1}" -timeout=30m "${pk[@]}" \
  > "$out" || status=$?
go run ./cmd/lm-gate gotest "${tags[@]}" "${only[@]}" "$out"
exit "$status"
