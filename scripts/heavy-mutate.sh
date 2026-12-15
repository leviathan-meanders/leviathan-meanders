#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# heavy-mutate.sh SHARD COUNT: run Gremlins on shard SHARD of COUNT of
# every package in $MUT, the heavy scope's mutation list (spec 00
# §3.9.3, REQ-00-021, E-68, E-140). scripts/mutate-shard.sh gives each
# shard its share of the files, so COUNT parallel heavy jobs mutate
# every file once and each fits its job time. Each report is
# .cache/gremlins-SHARD-PLACE-FOLDER.json. A test pins this file byte
# for byte (TC-124), so a hard-coded worker count needs a reviewed
# change to the test. It runs only on GitHub Actions, never on a
# developer PC (ADR-0019).
# Example: MUT=./internal/gate heavy-mutate.sh 2 4 mutates the second
# quarter of internal/gate.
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
shard="${1:-}" count="${2:-}"
read -ra pk <<< "${MUT:-}"
if [ "${#pk[@]}" -eq 0 ]; then
  echo "No Go package to mutate in this scope."
  exit 0
fi
# A fresh runner has no .cache/ folder, and the tool writes its
# report there.
mkdir -p .cache
GOBIN="$RUNNER_TEMP/bin" go install \
  github.com/go-gremlins/gremlins/cmd/gremlins@v0.8.0
# Never more test threads than cores (spec 00 E-68): jobs x threads
# per job fits the runner, and GOMAXPROCS caps every Go process the
# run starts.
per=2
jobs=$("$BASH" scripts/cpu-plan.sh "$per")
export GOMAXPROCS="$per"
# A mutant can turn a loop into one that grows memory without end;
# the runner then starves and loses its logs (issue #20, E-141). Each
# process gets at most 6 GiB of address space as a backstop, so such
# a mutant crashes its own test (the tool counts it killed), not the
# job; the loops themselves are bounded too (L-036), because a slow
# runaway may still reach the mutant timeout first.
ulimit -v 6291456
i=0
for p in "${pk[@]}"; do
  i=$((i + 1))
  n="${p#./}"
  n="${n//\//_}"
  if [ "$n" = . ]; then n=root; fi
  # A failed plan stops the run here (set -e): it never mutates all.
  plan=$("$BASH" scripts/mutate-shard.sh "$shard" "$count" "$p")
  if [ "$plan" = skip ]; then
    echo "Shard $shard owns no file of $p."
    continue
  fi
  ex=()
  if [ -n "$plan" ]; then mapfile -t ex <<< "$plan"; fi
  "$RUNNER_TEMP/bin/gremlins" unleash "$p" "${ex[@]}" \
    --threshold-efficacy 95 --threshold-mcover 95 \
    --workers "$jobs" --test-cpu "$per" \
    --map-workers "$jobs" --test-selection \
    --timeout-min 30s --timeout-max 2m \
    --output ".cache/gremlins-$shard-$i-$n.json" \
    --fail-on=timed-out,errored
done
