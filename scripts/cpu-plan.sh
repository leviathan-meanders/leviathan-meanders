#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# cpu-plan.sh THREADS_PER_JOB: print how many jobs fit the cores exactly.
# jobs x threads per job never exceeds the core count, so no heavy run
# can queue work on a busy core and time out from waiting.
set -eu
per="${1:-}"
# nproc obeys OMP_NUM_THREADS and OMP_THREAD_LIMIT, so both are cleared:
# the plan counts the cores this process may really use.
cores=$(env -u OMP_NUM_THREADS -u OMP_THREAD_LIMIT nproc) || {
  echo "refused: cannot read the core count" >&2
  exit 3
}
# Both numbers are plain and at most four digits long, so Bash never
# compares or divides a number that is too long for it.
case "$cores" in
  "" | *[!0-9]* | 0* | ?????*)
    echo "refused: cannot read the core count" >&2
    exit 3
    ;;
esac
case "$per" in
  "" | *[!0-9]* | 0* | ?????*)
    echo "refused: threads per job must be a whole number from 1" >&2
    exit 3
    ;;
esac
if [ "$per" -gt "$cores" ]; then
  echo "refused: $per threads per job is more than $cores cores" >&2
  exit 3
fi
echo "$((cores / per))"
