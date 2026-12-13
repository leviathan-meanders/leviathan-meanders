#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Tier 2: vet, tests, and 95% coverage for the gate package.
# Race tests run in Tier 3 (ci.yml and heavy.yml).
set -u
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR GODEBUG
export GIT_NO_REPLACE_OBJECTS=1

# WSL refusal (ADR-0010). Keep in sync with scripts/gate.sh and
# scripts/ci-check.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  echo "GATE FAIL: WSL is banned (ADR-0010)." >&2
  echo "  fix: use Git Bash on Windows or native Linux." >&2
  exit 1
fi

ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1
mkdir -p .cache || exit 1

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

# Remove coverage profiles that SIGKILLed runs left more than an hour
# ago. Keep in sync with gate.sh and ci-check.sh.
now="$(date +%s)"
for old in "$ROOT"/.cache/cover.*; do
  [ -f "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  [ "$age" -gt 3600 ] && rm -f "$old"
done
# One test run gives both the pass/fail result and the coverage of the
# gate package. The profile is private to this run.
COV="$(mktemp "$ROOT/.cache/cover.XXXXXX")" || exit 1
EVENTS="$(mktemp "$ROOT/.cache/cover.json.XXXXXX")" || exit 1
trap 'rm -f "$COV" "$EVENTS"' EXIT
go vet ./... || exit 1
# -timeout stays below the 1800 s hard stop in .githooks/pre-push, so a
# hung test binary ends on its own (spec 00 section 3.1).
# This official run is the authority on skipped Go tests: the -json
# events are read by lm-gate gotest, which prints every failure,
# refuses every skipped test by name, and refuses every declared test
# that never ran.
status=0
go test -json -count=1 -timeout=20m -coverprofile="$COV" \
  -coverpkg=./internal/gate ./... > "$EVENTS" || status=$?
if ! go run ./cmd/lm-gate --root "$ROOT" gotest "$EVENTS"; then
  echo "TIER2 FAIL: the official Go run failed or skipped a test." >&2
  echo "  fix: make every test run and pass; never skip one." >&2
  exit 1
fi
if [ "$status" -ne 0 ]; then
  echo "TIER2 FAIL: go test exited with status $status." >&2
  echo "  fix: read the output above and fix the build or test." >&2
  exit 1
fi

cov="$(go tool cover -func="$COV" | tail -1 |
  awk '{ print $3 }' | tr -d '%')"
if [ -z "$cov" ]; then
  echo "TIER2 FAIL: cannot read coverage." >&2
  exit 1
fi
if ! awk -v c="$cov" 'BEGIN { exit !(c + 0 >= 95) }'; then
  echo "TIER2 FAIL: coverage $cov% is below 95%." >&2
  echo "  fix: add tests, do not lower the gate." >&2
  exit 1
fi
echo "Tier 2 passed with $cov% coverage."
