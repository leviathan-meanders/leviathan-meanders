#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Compare two go test -bench outputs and fail a regression above a percent.
set -u

base="${1:-}"
new="${2:-}"
limit="${3:-10}"
[ -f "$base" ] && [ -f "$new" ] || {
  echo "BENCH FAIL: missing input files." >&2
  exit 1
}

best() {
  local file="$1" field="$2"
  awk -v f="$field" '
    $1 ~ /^BenchmarkDenyMatcher/ {
      for (i = 1; i <= NF; i++) {
        if ($i == f) { print $(i - 1) }
      }
    }' "$file" | sort -n |
    awk '{ a[NR] = $1 }
      END {
        if (NR < 5) { exit 1 }
        print a[1]
      }'
}

for field in ns/op allocs/op; do
  b="$(best "$base" "$field")" || {
    echo "BENCH FAIL: no baseline $field." >&2
    exit 1
  }
  n="$(best "$new" "$field")" || {
    echo "BENCH FAIL: no new $field." >&2
    exit 1
  }
  if ! awk -v b="$b" -v n="$n" -v p="$limit" -v f="$field" '
    BEGIN {
      if (b == 0) {
        if (n > 0) {
          printf "%s: 0 -> %d (regression)\n", f, n
          exit 1
        }
        printf "%s: 0 -> 0\n", f
        exit 0
      }
      d = (n - b) / b * 100
      printf "%s: %.1f -> %.1f (%+.1f%%)\n", f, b, n, d
      if (d > p) { exit 1 }
    }'; then
    echo "BENCH FAIL: $field regression is over ${limit}%." >&2
    exit 1
  fi
done
echo "Benchmark within ${limit}%."
