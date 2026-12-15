#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# mutate-shard.sh SHARD COUNT PKG: print the mutation tool's exclude
# flags that leave shard SHARD of COUNT only its share of PKG's Go files
# (spec 00 §3.9.3, REQ-00-021, E-140). Every non-test .go file directly
# in PKG goes to exactly one shard, so COUNT parallel heavy jobs
# mutate every file once. Files are dealt longest first to the shard
# with the fewest lines so far (ties go to the lower shard; equal
# lengths sort by name), so the shards take about the same time.
# Output: one "--exclude-files=REGEX" line per file of other shards.
# The mutation tool walks the package folder it is given and matches
# each pattern against the path inside that folder ("a.go", not
# "internal/gate/a.go"), so a pattern is the bare name after a start
# or a slash: (^|/)a\.go$ matches a.go and internal/gate/a.go, never
# xa.go.
# Or it prints the one word "skip" when this shard owns no file (more
# shards than files), so the job mutates nothing rather than
# everything.
# Example: mutate-shard.sh 2 4 ./internal/gate prints the flags that
# hide shards 1, 3, and 4 from the second of four mutation jobs.
set -euo pipefail
export LC_ALL=C
shard="${1:-}" count="${2:-}" pkg="${3:-}"
# Both numbers are plain whole numbers from 1 to 99.
for v in "$shard" "$count"; do
  case "$v" in
    "" | *[!0-9]* | 0* | ???*)
      echo "MUTATE FAIL: shard and count must be 1 to 99." >&2
      exit 64
      ;;
  esac
done
if [ "$shard" -gt "$count" ]; then
  echo "MUTATE FAIL: shard $shard is past count $count." >&2
  exit 64
fi
# The package is a plain relative folder such as ./internal/gate. The
# root package is refused (E-140), so a bad entry fails closed.
case "$pkg" in
  "" | . | ./ | /* | *..* | *[!./_a-zA-Z0-9-]*)
    echo "MUTATE FAIL: bad package folder." >&2
    exit 64
    ;;
esac
dir="${pkg#./}"
if [ ! -d "$dir" ]; then
  echo "MUTATE FAIL: no package folder $dir." >&2
  exit 64
fi
list=$(find "$dir" -maxdepth 1 -type f -name '*.go' \
  ! -name '*_test.go' -exec wc -l {} + | awk '$2 != "total"')
if [ -z "$list" ]; then
  echo "MUTATE FAIL: no Go file in $dir." >&2
  exit 64
fi
# Each name becomes a regular expression, so only plain names pass.
# The whole wc line is checked, so a space in a name is refused too.
# No pipe, so grep cannot stop early and hide its answer.
# grep -v exits 0 when it finds a name that is not plain, 1 when every
# name is plain, and 2 when it fails, so only 1 counts as clean.
rc=0
grep -v '^ *[0-9][0-9]* [A-Za-z0-9_./-][A-Za-z0-9_./-]*$' \
  <<< "$list" > /dev/null || rc=$?
if [ "$rc" -ne 1 ]; then
  echo "MUTATE FAIL: a Go file name in $dir is not plain." >&2
  exit 64
fi
printf '%s\n' "$list" | sort -k1,1nr -k2,2 |
  awk -v want="$shard" -v n="$count" '
    {
      best = 1
      for (s = 2; s <= n; s++) if (load[s] < load[best]) best = s
      load[best] += $1
      if (best == want) { got = 1; next }
      f = $2
      sub(/^.*\//, "", f)
      gsub(/\./, "\\.", f)
      out[++k] = "--exclude-files=(^|/)" f "$"
    }
    END {
      if (!got) { print "skip"; exit }
      for (j = 1; j <= k; j++) print out[j]
    }'
