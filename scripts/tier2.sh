#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Tier 2: vet, tests, and 95% coverage for the gate and coord packages.
# Race tests run in Tier 3 (heavy.yml).
set -u
die() {
  echo "TIER2 FAIL: $1" >&2
  [ -n "${2:-}" ] && echo "  fix: $2" >&2
  exit 1
}
# Mirror internal/gate/tree.go:safeEnv() case-insensitively (L-082).
_lc="${LC_ALL-}"; _lcp="${LC_ALL+1}"; LC_ALL=C
_erc=0; _ek="$(compgen -e)" || _erc=$?
[ "$_erc" -le 1 ] || die "cannot read env." "restart Git Bash, then retry."
while IFS= read -r _k; do
  [ -n "$_k" ] || continue
  case "${_k^^}" in
    GIT_INDEX_FILE|GIT_DIR|GIT_WORK_TREE|GIT_COMMON_DIR|GODEBUG|\
    GIT_GRAFT_FILE|GIT_SHALLOW_FILE|GIT_REPLACE_REF_BASE|GIT_CONFIG|\
    GIT_ATTR_SOURCE|GIT_OBJECT_DIRECTORY|GIT_NAMESPACE|GIT_EXEC_PATH|\
    GIT_ALTERNATE_OBJECT_DIRECTORIES|GIT_TEMPLATE_DIR|\
    GIT_EXTERNAL_DIFF|GIT_CONFIG_*) unset -v "$_k" ;;
  esac
done <<< "$_ek"
[ -n "$_lcp" ] && LC_ALL="$_lc" || unset LC_ALL
unset _k _lc _lcp _ek _erc
export GIT_NO_REPLACE_OBJECTS=1
git_ng() { git -c core.commitGraph=false "$@"; }

# WSL refusal (ADR-0010); sync with gate.sh and ci-check.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  echo "GATE FAIL: WSL is banned (ADR-0010)." >&2
  echo "  fix: use Git Bash on Windows or native Linux." >&2
  exit 1
fi

FULL=0
REF=""
usage() { echo "usage: tier2.sh [--full] [--ref REF]" >&2; exit 64; }
while [ "$#" -gt 0 ]; do
  case "$1" in
    --full) FULL=1; shift ;;
    --ref)
      [ "$#" -ge 2 ] && [ -n "$2" ] || usage
      REF="$2"
      shift 2
      ;;
    *) usage ;;
  esac
done

ROOT="$(git rev-parse --show-toplevel)" || exit 1
cd "$ROOT" || exit 1
mkdir -p "$ROOT/.cache" || exit 1
# Resolve a clone's .cache link once (TC-140); never fall back to /tmp.
if ! CACHE_REAL="$(realpath "$ROOT/.cache")" || [ -z "$CACHE_REAL" ]
then
  die "cannot resolve the real path of .cache." \
    "repair the .cache folder or link, then retry."
fi
mkdir -p "$CACHE_REAL/tmp" || exit 1
export TMPDIR="$CACHE_REAL/tmp"
WTMP="$TMPDIR"
if command -v cygpath >/dev/null 2>&1; then
  WTMP="$(cygpath -w "$TMPDIR")" || exit 1
fi
export TMP="$WTMP" TEMP="$WTMP" GOTMPDIR="$WTMP"
CEIL="$CACHE_REAL"
if command -v cygpath >/dev/null 2>&1; then
  CEIL="$(cygpath -w "$CEIL")" || exit 1
fi
export GIT_CEILING_DIRECTORIES="$CEIL"

export GOCACHE="$CACHE_REAL/go-build"
export GOMODCACHE="$CACHE_REAL/go-mod"
export GOTOOLCHAIN=auto
export GOPROXY=off
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export GOEXPERIMENT=
export CGO_ENABLED=0

# Private run dir (export + .git copy); signals clean up via EXIT.
WORK="" HB="" SHARDS="" TSTAGE=""
cleanup() {
  trap '' INT TERM HUP
  if [ -n "$HB" ]; then
    kill "$HB" 2>/dev/null || true
    wait "$HB" 2>/dev/null || true
    HB=""
  fi
  if [ -n "$SHARDS" ]; then
    kill "$SHARDS" 2>/dev/null || true
    wait "$SHARDS" 2>/dev/null || true
    SHARDS=""
  fi
  exec 9>&- 2>/dev/null || true
  if [ -n "$TSTAGE" ]; then
    rm -f "$TSTAGE" 2>/dev/null || true
  fi
  if [ -n "$WORK" ]; then
    cd "$ROOT" 2>/dev/null || true
    chmod -R u+w "$WORK" 2>/dev/null || true
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

# Standalone copy (pre-push runs one blob); index-mode hidden check.
check_hidden() {
  local flags hidden rc=0
  local fix="repair the Git index or repository, then retry."
  flags="$(git ls-files -v)" || die "cannot inspect index flags." "$fix"
  [ -n "$flags" ] || return 0
  hidden="$(printf '%s\n' "$flags" | grep -v '^H ')" || rc=$?
  [ "$rc" -le 1 ] || die "cannot inspect index flags." "$fix"
  if [ -n "$hidden" ]; then
    die "hidden index flags exist: $hidden" \
      "clear assume-unchanged or skip-worktree flags, then retry."
  fi
}

# Stricter subset of freeze_rules.go:isDocPath (same 4 extensions, narrow
# allowlist, excludes Go-test-read docs); standalone blob (see above).
is_docs_only() {
  local changed="$1" meta p om nm st low any=0
  if [ -z "$changed" ]; then
    echo "Tier 2 scoped: full run (empty diff)."
    return 1
  fi
  while IFS=$'\t' read -r meta p; do
    [ -n "$meta" ] || continue
    any=1
    read -r om nm _ _ st <<< "${meta#:}"
    case "${meta:0:1}$st:$om:$nm" in
      :A:000000:100644 | :M:100644:100644 | :D:100644:000000) ;;
      *) echo "Tier 2 scoped: full run (non-regular mode)." ; return 1 ;;
    esac
    case "$p" in "" | '"'* | *\\*)
      echo "Tier 2 scoped: full run (quoted path)."
      return 1 ;;
    esac
    low="$(printf '%s' "$p" | LC_ALL=C tr 'A-Z' 'a-z')"
    case "$low" in
      specs/* | agents.md | claude.md | gemini.md | \
        readme.md | roadmap.md | \
        docs/adr/0005-lefthook-replaces-githooks.md | \
        docs/adr/0018-move-fast-release-hard.md | \
        docs/agent-watchdog.md | docs/lessons.md | \
        docs/review-protocol.md | docs/skills-merge.md | \
        docs/spec-rewrite-plan.md | docs/user-manual.md | \
        docs/waivers/2026-12-12-final-canary-round.md)
        echo "Tier 2 scoped: full run (protected doc)."
        return 1 ;;
      changelog.md | docs/*.md | docs/*.txt | docs/*.rst | \
        docs/*.adoc) ;;
      *)
        echo "Tier 2 scoped: full run (non-doc path)."
        return 1 ;;
    esac
  done <<< "$changed"
  if [ "$any" -eq 0 ]; then
    echo "Tier 2 scoped: full run (empty diff)."
    return 1
  fi
}

# Resolve PARENT_TREE and --raw CHANGED inside frozen $WORK/src, never $ROOT.
changed_paths() {
  local parents commit p1 extra gpath spath
  PARENT_TREE=""
  CHANGED=""
  if [ -n "$REF" ]; then
    gpath="$(git_ng rev-parse --git-path info/grafts)" || exit 1
    spath="$(git_ng rev-parse --git-path shallow)" || exit 1
    if [ -e "$gpath" ] || [ -e "$spath" ]; then
      echo "Tier 2 scoped: full run (grafts or shallow history)."
      return 1
    fi
    parents="$(git_ng rev-list --parents -n 1 "$REF_COMMIT")" || exit 1
    read -r commit p1 extra <<< "$parents"
    if [ -z "${commit:-}" ] || [ -z "${p1:-}" ] || [ -n "${extra:-}" ]
    then
      echo "Tier 2 scoped: full run (no single parent)."
      return 1
    fi
    PARENT_TREE="$(git_ng rev-parse --verify "${p1}^{tree}")" || exit 1
    CHANGED="$(git_ng -c core.quotePath=false diff-tree --no-renames \
      --ignore-submodules=none --no-commit-id --raw -r \
      "$p1" "$REF_COMMIT")" || exit 1
    return 0
  fi
  local herr="$WORK/head-err" ref sr=0
  if ! p1="$(LC_ALL=C git_ng rev-parse --verify HEAD 2> "$herr")"; then
    ref="$(git_ng symbolic-ref -q HEAD 2>/dev/null)" || ref=""
    if [ -n "$ref" ] &&
      grep -qx 'fatal: Needed a single revision' "$herr"; then
      git_ng show-ref --verify -q "$ref" 2>/dev/null || sr=$?
      if [ "$sr" -eq 1 ]; then
        rm -f "$herr"
        echo "Tier 2 scoped: full run (unborn HEAD)."
        return 1
      fi
    fi
    cat "$herr" >&2; rm -f "$herr"; exit 1
  fi
  rm -f "$herr"
  PARENT_TREE="$(git_ng rev-parse --verify "${p1}^{tree}")" || exit 1
  CHANGED="$(git_ng -c core.quotePath=false diff --cached --no-renames \
    --ignore-submodules=none --raw --diff-filter=ACMRTUXBD HEAD)" || exit 1
}

stamp_ok() {
  local target="$1" chkerr="$WORK/stamp-err" rc=0 got
  local miss='Tier 2 runs in full: no Tier 2 stamp for this tree.'
  STAMP_COV="" FORCE_FULL=0
  STAMP_COV="$(go run ./cmd/lm-gate --root "$ROOT" tier2-stamp check \
    "$target" "$CTX" 2> "$chkerr")" || rc=$?
  got="$(grep -vx 'exit status 1' "$chkerr" || true)"
  [ -z "$got" ] || printf '%s\n' "$got" >&2
  rm -f "$chkerr"
  if [ "$rc" -ne 0 ]; then
    [ "$rc" -eq 1 ] && [ "$got" = "$miss" ] || FORCE_FULL=1
    return 1
  fi
  printf '%s\n' "$STAMP_COV" | grep -Eqx '[0-9]{1,3}\.[0-9]' ||
    { FORCE_FULL=1; return 1; }
  awk -v c="$STAMP_COV" 'BEGIN { exit !(c + 0 >= 95) }' ||
    { FORCE_FULL=1; return 1; }
}

recheck_tree() {
  local now_tree
  if [ -n "$REF" ]; then
    now_tree="$(git_ng -C "$ROOT" rev-parse --verify --end-of-options \
      "${REF}^{tree}")" || exit 1
  else
    cd "$ROOT" || exit 1
    check_hidden
    now_tree="$(git write-tree)" || exit 1
    cd "$WORK/src" || exit 1
  fi
  if [ "$now_tree" != "$TREE" ]; then
    die "tree changed during Tier 2 ($TREE -> $now_tree)" \
      "leave the index and target ref unchanged during Tier 2, then retry."
  fi
}

REF_COMMIT=""
if [ -n "$REF" ]; then
  REF_COMMIT="$(git_ng -C "$ROOT" rev-parse --verify --end-of-options \
    "${REF}^{commit}")" || exit 1
  TREE="$(git_ng -C "$ROOT" rev-parse --verify --end-of-options \
    "${REF_COMMIT}^{tree}")" || exit 1
else
  check_hidden
  TREE="$(git write-tree)" || exit 1
fi
echo "Tier 2 tree: $TREE"

# Reuse signed stamp (same tree/OS/Go/git/Bash; [0-9A-Za-z._+-], <=200).
ctx_part() { printf "%s" "$1" | tr -c "0-9A-Za-z._+-" "_"; }
GOCTX="$(go env GOOS)-$(go env GOARCH)-$(go env GOVERSION)" || exit 1
GITV="$(git --version)" || exit 1
CTX="$(ctx_part "$GOCTX-$GITV-$BASH_VERSION")" || exit 1
CTX="${CTX:0:200}"
# Sweep tier2.* run folders left over >1h ago (e.g. after SIGKILL).
now="$(date +%s)" || exit 1
for old in "$CACHE_REAL"/tier2.*; do
  [ -d "$old" ] || continue
  age=$(( now - $(stat -c %Y "$old" 2>/dev/null || echo "$now") ))
  if [ "$age" -gt 3600 ]; then
    chmod -R u+w "$old" 2>/dev/null || true
    rm -rf "$old"
  fi
done
WORK="$(mktemp -d "$CACHE_REAL/tier2.XXXXXX")" || exit 1
mkdir -p "$WORK/src" || exit 1
git archive "$TREE" > "$WORK/tree.tar" || exit 1
(cd "$WORK" && tar -xf tree.tar -C src) || exit 1
rm -f "$WORK/tree.tar"
if [ -L "$ROOT/.git" ] || [ ! -d "$ROOT/.git" ]; then
  die ".git must be a real directory, not a link or pointer file." \
    "run Tier 2 from a normal checkout with a .git directory."
fi
cp -a "$ROOT/.git" "$WORK/src/.git" || exit 1
# Git objects are read-only; make the copy writable for cache prune.
chmod -R u+w "$WORK/src/.git" || exit 1
rm -f "$WORK/src/.git/index.lock" "$WORK/src/.git/HEAD.lock"
if [ -n "$REF" ]; then
  git -C "$WORK/src" read-tree "$TREE" || exit 1
fi
COPY_TREE="$(git -C "$WORK/src" write-tree)" || COPY_TREE=""
if [ "$COPY_TREE" != "$TREE" ]; then
  echo "TIER2 FAIL: the private .git copy is not at tree $TREE" \
    "(got ${COPY_TREE:-nothing})." >&2
  echo "  fix: stop other Git writes in this checkout, then retry." >&2
  exit 1
fi
cd "$WORK/src" || exit 1
mkdir -p "$WORK/src/.cache/go-shards" || exit 1
if [ -f "$CACHE_REAL/go-shards/times.txt" ]; then
  cp "$CACHE_REAL/go-shards/times.txt" \
    "$WORK/src/.cache/go-shards/times.txt" || exit 1
fi
if [ "$FULL" -eq 0 ]; then
  if stamp_ok "$TREE"; then
    echo "Tier 2 passed with $STAMP_COV% coverage for tree $TREE" \
      "(signed stamp of an earlier full run)."
    exit 0
  fi
  if [ "$FORCE_FULL" -eq 1 ]; then
    echo "Tier 2 scoped: full run (invalid or low tree stamp)."
  elif changed_paths && is_docs_only "$CHANGED"; then
    if stamp_ok "$PARENT_TREE"; then
      recheck_tree
      echo "Tier 2 scoped: docs-only diff; skipping Go tests."
      exit 0
    fi
    echo "Tier 2 scoped: full run (no valid parent stamp)."
  fi
fi

# TIER2_HEARTBEAT_SECONDS overrides the 30 s gap (1..3600).
HB_SECS="${TIER2_HEARTBEAT_SECONDS:-30}"
HB_FIX="set TIER2_HEARTBEAT_SECONDS to 1..3600 (no leading zero)."
case "$HB_SECS" in
  "" | *[!0-9]* | 0* | ?????*) die "bad heartbeat seconds." "$HB_FIX" ;;
esac
[ "$HB_SECS" -le 3600 ] || die "bad heartbeat seconds." "$HB_FIX"
# One test run gives pass/fail and gate+coord coverage (private file).
COV="$WORK/cover.out"
EVENTS="$WORK/cover.json"
go vet ./... || exit 1
# -timeout < WATCH_MAX (1740 s) / 1800 s outer stop; parallel shards
# via go-shards.sh, checked by lm-gate gotest (REQ-00-131, REQ-00-134).
mkfifo "$WORK/hb.fifo" || exit 1
exec 9<>"$WORK/hb.fifo" || exit 1
heartbeat() {
  while :; do
    read -r -t "$HB_SECS" -u 9 _
    rc=$?
    [ "$rc" -gt 128 ] || break
    echo "Tier 2: test shards still running..."
  done
}
heartbeat &
HB=$!
status=0
# LM_T2_SHARDS is set only by pre-push retry (smaller batches).
"$BASH" "$WORK/src/scripts/go-shards.sh" "$EVENTS" "$COV" 26m \
  ${LM_T2_SHARDS:+"$LM_T2_SHARDS"} 9>&- &
SHARDS=$!
wait "$SHARDS" || status=$?
SHARDS=""
kill "$HB" 2>/dev/null || true
wait "$HB" 2>/dev/null || true
HB=""
exec 9>&-
if ! go run ./cmd/lm-gate --root "$WORK/src" gotest "$EVENTS"; then
  die "the official Go run failed or skipped a test." \
    "make every test run and pass; never skip one."
fi
if [ "$status" -ne 0 ]; then
  die "go test exited with status $status." \
    "read the output above and fix the build or test."
fi
if [ -f "$WORK/src/.cache/go-shards/times.txt" ]; then
  mkdir -p "$CACHE_REAL/go-shards" || exit 1
  TSTAGE="$CACHE_REAL/go-shards/.times.$$.part"
  if ! cp "$WORK/src/.cache/go-shards/times.txt" "$TSTAGE" ||
    ! mv -f "$TSTAGE" "$CACHE_REAL/go-shards/times.txt"; then
    rm -f "$TSTAGE"
    TSTAGE=""
    exit 1
  fi
  TSTAGE=""
fi

cov="$(go tool cover -func="$COV" | tail -1 |
  awk '{ print $3 }' | tr -d '%')"
[ -n "$cov" ] || die "cannot read coverage." \
  "check go tool cover output above, then retry."
if ! awk -v c="$cov" 'BEGIN { exit !(c + 0 >= 95) }'; then
  die "coverage $cov% is below 95%." "add tests, do not lower the gate."
fi

recheck_tree
if ! go run ./cmd/lm-gate --root "$ROOT" tier2-stamp write "$TREE" \
  "$cov" "$CTX"; then
  echo "TIER2 NOTE: Tier 2 passed, but no stamp was written;" \
    "the push runs it again." >&2
fi
echo "Tier 2 passed with $cov% coverage for tree $TREE."
