#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# coord-clone.sh AGENT: give one outside agent (OpenCode, Gemini, Codex,
# a DeepSeek harness) its own full clone of the repository (spec 00
# §3.14). Run it in the main checkout, a folder named
# leviathan-meanders. It clones origin's main into the sibling folder
# leviathan-meanders-AGENT, links that clone's .cache to the main
# checkout's .cache (a junction on Windows, a symlink on Linux), so the
# machine keeps one cache root and one 4 GB cap (hard law 8), and
# installs the Git hooks in the clone. It then builds the board
# program (main checkout .cache/bin/lm-coord, read-only so the 7-day
# prune keeps it) when it is missing or older than its sources, only
# from committed sources (a dirty internal/coord, internal/gate,
# cmd/lm-coord, go.mod, or go.sum is refused), and
# prints the MCP line for the agent tool; the board starts and stops
# by itself. No Git worktree is made.
# coord-clone.sh --build only (re)builds the board program, with no
# clone; run it after the board's sources change.
# AGENT is 1 to 32 characters: lower-case letters, digits, and "-",
# starting with a letter or digit. Any failed step prints one
# COORD-CLONE FAIL line with a fix and exits 1,
# bad arguments included.
# Example: "$BASH" scripts/coord-clone.sh opencode
set -euo pipefail
unset GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE GIT_COMMON_DIR
export GIT_NO_REPLACE_OBJECTS=1
# Go settings for the one board build (TC-118): no proxy, no user
# config.
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export GOPROXY=off

readonly MAIN_NAME="leviathan-meanders"

staged_bin=""
cleaned=0
cleanup() {
  trap '' INT TERM HUP
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  case "$staged_bin" in
    ?*) rm -f "$staged_bin" ;;
  esac
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

fail() {
  echo "COORD-CLONE FAIL: $1" >&2
  echo "  fix: ${*:2}" >&2
  exit 1
}

# check_args refuses a missing, extra, or badly formed agent name.
check_args() {
  [ "$#" -eq 1 ] ||
    fail "usage: coord-clone.sh AGENT" "give exactly one agent name"
  [[ "$1" =~ ^[a-z0-9][a-z0-9-]{0,31}$ ]] ||
    fail "bad agent name '$1'" \
      "use 1 to 32 lower-case letters, digits, or '-', starting" \
      "with a letter or digit (example: opencode)"
  [ "$1" != vault ] ||
    fail "agent name 'vault' is taken by the vault folder" \
      "pick another name (example: opencode)"
}

# check_host refuses WSL (ADR-0010).
check_host() {
  if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
    grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
    fail "WSL is banned (ADR-0010)" \
      "use Git Bash on Windows or native Linux"
  fi
}

# find_root sets ROOT to the main checkout and makes sure its real
# .cache folder exists.
find_root() {
  ROOT="$(git rev-parse --show-toplevel 2>/dev/null)" ||
    fail "this folder is not inside a Git checkout" \
      "cd into the main checkout ($MAIN_NAME), then retry"
  if [ "$(basename "$ROOT")" != "$MAIN_NAME" ]; then
    fail "$ROOT is not the main checkout" \
      "run this in the folder named $MAIN_NAME, not in a clone"
  fi
  if [ -L "$ROOT/.cache" ]; then
    fail "$ROOT/.cache is a link" \
      "make it a real folder: remove the link, then retry"
  fi
  mkdir -p "$ROOT/.cache" ||
    fail "cannot create $ROOT/.cache" "check the folder permissions"
}

# clone_repo clones origin's main branch into DEST.
clone_repo() {
  local url
  url="$(git -C "$ROOT" remote get-url --push origin 2>/dev/null)" ||
    fail "the main checkout has no origin push URL" \
      "set it with git remote add origin URL, then retry"
  git clone --quiet --branch main "$url" "$DEST" ||
    fail "git clone of $url failed" \
      "check the network and your GitHub sign-in, delete $DEST if" \
      "it was made, then retry"
}

# link_cache links DEST/.cache to ROOT/.cache.
link_cache() {
  local link="$DEST/.cache" target="$ROOT/.cache"
  if [ -e "$link" ] || [ -L "$link" ]; then
    fail "the clone already has $link" \
      "delete $DEST, then retry (the clone must not track .cache)"
  fi
  case "$(uname -s)" in
    MINGW*|MSYS*)
      # No MSYS argument conversion, or /c and /J turn into paths.
      MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL="*" cmd /c mklink /J \
        "$(cygpath -w "$link")" "$(cygpath -w "$target")" \
        >/dev/null ||
        fail "cannot make the .cache junction in $DEST" \
          "delete $DEST, then retry" ;;
    *)
      ln -s "$target" "$link" ||
        fail "cannot make the .cache link in $DEST" \
          "delete $DEST, then retry" ;;
  esac
}

# install_hooks installs the pinned Git hooks inside the clone.
install_hooks() {
  (cd "$DEST" && "$BASH" scripts/hooks/install.sh) ||
    fail "the hook install in $DEST failed" \
      "read the HOOKS FAIL line above, fix it, then run" \
      "\"\$BASH\" scripts/hooks/install.sh inside $DEST"
}

# board_stale succeeds when BIN is missing or older than any file
# under internal/coord/, internal/gate/, or cmd/lm-coord/, or older
# than go.mod or go.sum (the board's sources).
board_stale() {
  [ -f "$BIN" ] || return 0
  local d f newer
  for d in internal/coord internal/gate cmd/lm-coord; do
    [ -d "$ROOT/$d" ] || continue
    # /usr/bin/find, never the Windows find.exe that PATH may hold.
    newer="$(/usr/bin/find "$ROOT/$d" -type f -newer "$BIN" \
      -print -quit)" ||
      fail "cannot scan $ROOT/$d for changed sources" \
        "check the folder permissions, then retry"
    [ -z "$newer" ] || return 0
  done
  for f in go.mod go.sum; do
    [ -f "$ROOT/$f" ] || continue
    newer="$(/usr/bin/find "$ROOT/$f" -maxdepth 0 -type f -newer "$BIN" \
      -print -quit)" ||
      fail "cannot scan $ROOT/$f for changed sources" \
        "check the folder permissions, then retry"
    [ -z "$newer" ] || return 0
  done
  return 1
}

# check_committed refuses a build while internal/coord, internal/gate,
# cmd/lm-coord, go.mod, or go.sum have staged, unstaged, or untracked
# changes, so the board program is built only from committed source.
check_committed() {
  local dirty
  dirty="$(git -C "$ROOT" status --porcelain -- internal/coord \
    internal/gate cmd/lm-coord go.mod go.sum)" ||
    fail "cannot read git status in $ROOT" \
      "run git status there by hand to see why, then retry"
  [ -z "$dirty" ] ||
    fail "the board sources have uncommitted changes" \
      "commit them (or move them aside), then run" \
      "coord-clone.sh --build"
}

# build_board builds the board program into the main checkout's
# .cache/bin (the clone's .cache is the same folder) when it is
# missing or older than its sources. Go's settings are cleared first
# (TC-118). It builds to a per-PID temporary name and then moves it
# over the old program, so concurrent or failed builds stay safe.
build_board() {
  local exe=""
  case "$(uname -s)" in
    MINGW*|MSYS*) exe=".exe" ;;
  esac
  BIN="$ROOT/.cache/bin/lm-coord$exe"
  board_stale || return 0
  check_committed
  staged_bin="$ROOT/.cache/bin/lm-coord-new.$$$exe"
  (
    cd "$ROOT" &&
      GOCACHE="$ROOT/.cache/go-build" GOMODCACHE="$ROOT/.cache/go-mod" \
        go build -o "$staged_bin" ./cmd/lm-coord
  ) || fail "cannot build the board program $BIN" \
    "read the go build error above, fix it, then run" \
    "\"\$BASH\" scripts/coord-clone.sh --build in $ROOT"
  replace_board "$staged_bin"
}

# replace_board moves the new program over BIN and makes it read-only
# and executable: the 7-day cache prune keeps a read-only file
# (ADR-0003), like the pinned Lefthook in scripts/hooks/install.sh.
replace_board() {
  staged_bin="$1"
  if [ -e "$BIN" ]; then
    chmod 0755 "$BIN" ||
      fail "cannot make $BIN writable for the rebuild" \
        "check the folder permissions, then retry"
  fi
  if ! mv -f "$staged_bin" "$BIN"; then
    # Best effort only: the run fails below either way.
    rm -f "$staged_bin" || :
    chmod 0555 "$BIN" 2>/dev/null || :
    fail "cannot replace the board program $BIN (is it running?)" \
      "close the agent tools that use lm-coord, then run" \
      "\"\$BASH\" scripts/coord-clone.sh --build"
  fi
  staged_bin=""
  chmod 0555 "$BIN" ||
    fail "cannot make $BIN read-only" \
      "check the folder permissions, then retry"
}

# native prints a path the agent tools understand: C:/... on Windows.
native() {
  case "$(uname -s)" in
    MINGW*|MSYS*) cygpath -m "$1" ;;
    *) printf '%s\n' "$1" ;;
  esac
}

# next_steps prints what the owner does next.
next_steps() {
  local agent="$1" bin dest
  bin="$(native "$BIN")"
  dest="$(native "$DEST")"
  cat <<EOT
COORD-CLONE OK: $DEST
Next steps:
  1. Open the $agent tool in $DEST and add this MCP server to its
     settings (command and arguments):
     $bin mcp --agent $agent --root $dest
  2. That is all: the board starts by itself on the first call and
     stops by itself after 2 hours with no call. The first agent in
     the order claude,opencode,codex,gemini,deepseek that was seen in
     the last 20 minutes leads.
  3. Before work in the clone: git pull --rebase
EOT
}

# build_only is the --build mode: (re)build the board program in the
# main checkout and make no clone.
build_only() {
  [ "$#" -eq 1 ] ||
    fail "usage: coord-clone.sh --build" "give no other argument"
  check_host
  find_root
  build_board
  echo "COORD-CLONE OK: board program $(native "$BIN") is current"
}

main() {
  if [ "${1:-}" = --build ]; then
    build_only "$@"
    return 0
  fi
  check_args "$@"
  check_host
  find_root
  DEST="$(dirname "$ROOT")/$MAIN_NAME-$1"
  if [ -e "$DEST" ] || [ -L "$DEST" ]; then
    fail "$DEST already exists" \
      "pick another agent name, or delete that folder first"
  fi
  clone_repo
  link_cache
  install_hooks
  build_board
  next_steps "$1"
}

main "$@"
