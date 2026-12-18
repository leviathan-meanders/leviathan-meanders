#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Build a read-only pack for one review round (docs/review-protocol.md).
# Usage: review-pack.sh TIER1_FILE TIER2_FILE
# It writes .cache/review-pack-<tree8>/ and prints the folder.
set -euo pipefail

[ "$#" -eq 2 ] || {
  echo "usage: review-pack.sh TIER1_FILE TIER2_FILE" >&2
  exit 64
}
unset GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE GIT_COMMON_DIR GODEBUG
export GIT_NO_REPLACE_OBJECTS=1
export GOTOOLCHAIN=auto
export GOPROXY=off
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
tier1=$(realpath "$1") || exit 1
tier2=$(realpath "$2") || exit 1
[ -f "$tier1" ] || {
  echo "tier 1 file is missing: $tier1" >&2
  exit 1
}
[ -f "$tier2" ] || {
  echo "tier 2 file is missing: $tier2" >&2
  exit 1
}
root=$(git rev-parse --show-toplevel) || exit 1
cd "$root"
export GOCACHE="$root/.cache/go-build"
export GOMODCACHE="$root/.cache/go-mod"
git diff --quiet --ignore-submodules=none || {
  echo "the worktree differs from the index; freeze it first" >&2
  exit 1
}
if [ -n "$(git ls-files --others --exclude-standard)" ]; then
  echo "an untracked file is outside the pack; remove or stage it" >&2
  exit 1
fi
tree=$(git write-tree) || exit 1
tree8=${tree:0:8}
out=".cache/review-pack-$tree8"
case "$out" in
  .cache/review-pack-*) ;;
  *) echo "refusing to write outside .cache" >&2; exit 1 ;;
esac
if [ -e "$out" ] || [ -L "$out" ]; then
  echo "the pack already exists; remove it or use another tree" >&2
  exit 1
fi
stage=""
cleaned=0
cleanup() {
  trap '' INT TERM HUP
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  case "$stage" in
    .cache/.review-pack-*) rm -rf "$stage" ;;
  esac
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
mkdir -p .cache
stage="$(mktemp -d ".cache/.review-pack-$tree8.XXXXXX")"
mkdir -p "$stage/files"
git archive "$tree" | tar -x -C "$stage/files"
# Every spec is in the pack, changed or not: spec-depth-review reads
# all of specs/ in full (owner, 2026-12-16). The gate reads specs/ in
# any letter case, so the manifest lists every such tracked path.
git -c core.quotePath=false ls-tree -r --name-only "$tree" |
  awk 'tolower(substr($0, 1, 6)) == "specs/"' \
    > "$stage/specs-files.txt" || exit 1
while IFS= read -r spec; do
  [ -z "$spec" ] || [ -f "$stage/files/$spec" ] || {
    echo "the review pack is missing $spec" >&2
    exit 1
  }
done < "$stage/specs-files.txt"
git diff --cached --binary --ignore-submodules=none > "$stage/diff.patch"
git ls-files -s > "$stage/index.txt"
printf '%s\n' "$tree" > "$stage/tree.txt"
if [ -d cmd/lm-gate ]; then
  go run ./cmd/lm-gate --root . tree > "$stage/review-tree.txt" ||
    exit 1
  go run ./cmd/lm-gate --root . needed > "$stage/needed-skills.txt" ||
    exit 1
  # Each reviewer's own changed paths (spec 00 REQ-00-133).
  go run ./cmd/lm-gate --root . needed --paths \
    > "$stage/needed-paths.txt" || exit 1
fi
cp "$tier1" "$stage/tier1.txt"
cp "$tier2" "$stage/tier2.txt"
findings=".cache/review-findings-$tree8.md"
if [ -f "$findings" ]; then
  cp "$findings" "$stage/findings.md"
fi
now=$(git write-tree) || exit 1
if [ "$now" != "$tree" ]; then
  echo "the index changed while the pack was built; retry" >&2
  exit 1
fi
if [ -e "$out" ] || [ -L "$out" ]; then
  echo "the pack already exists; remove it or use another tree" >&2
  exit 1
fi
mv -T "$stage" "$out"
stage=""
printf 'Read-only review pack for tree %s\n' "$tree"
printf 'Folder: %s\n' "$out"
