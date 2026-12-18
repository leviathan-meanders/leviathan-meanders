#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# docs-tools.sh: fetch the pinned docs checkers into {CACHE_ROOT}/tools
# (spec 00 REQ-00-154; owner 2026-12-15). Vale v3.30.0 checks plain
# English style and rumdl v0.4.2 lints Markdown; the commit gate runs
# both on staged .md files and fails closed when one is missing. Each
# download must match its SHA-256 pin, or nothing is kept. The binary
# is made read-only (0555) so the 7-day cache prune keeps it.
# Example: "$BASH" scripts/docs-tools.sh fetches both once per clone.
set -euo pipefail
ROOT="$(git rev-parse --show-toplevel)"
TOOLS="$ROOT/.cache/tools"
GH=https://github.com
VALE_V=3.30.0
RUMDL_V=0.4.2
case "$(uname -s)" in
  MINGW* | MSYS* | CYGWIN*)
    VALE_A="vale_${VALE_V}_Windows_64-bit.zip"
    VALE_S=83d386e01822990132e40cdaa7290f72dd06622b3198b49ebfcfc6ef915dcf6d
    RUMDL_A="rumdl-v${RUMDL_V}-x86_64-pc-windows-msvc.zip"
    RUMDL_S=c11b9f638c954cdc8701276519f95d8eee8a753cfb243c824e108e14d3a4915c
    EXE=.exe ;;
  Linux)
    VALE_A="vale_${VALE_V}_Linux_64-bit.tar.gz"
    VALE_S=7405d6da97dc2484650a96fefad003f844ff968def2d7a816e6953f001ab4819
    RUMDL_A="rumdl-v${RUMDL_V}-x86_64-unknown-linux-gnu.tar.gz"
    RUMDL_S=7aca5b15811abc34ce1a235d73b0936900a37dd09b639604f874f7d350610a92
    EXE= ;;
  *)
    echo "DOCS FAIL: only Windows and Linux x64 are supported." >&2
    exit 1 ;;
esac

# remove_staged PATH: delete a staged binary even if read-only.
remove_staged() {
  if [ -e "$1" ]; then
    chmod u+w "$1" 2>/dev/null || true
  fi
  rm -f "$1"
}

# download_dir and staged_file track in-flight work. cleanup removes
# them once on normal exit, set -e errors, and INT/TERM/HUP signals.
download_dir=
staged_file=
cleaned=0
cleanup() {
  [ "$cleaned" -eq 1 ] && return 0
  cleaned=1
  trap '' INT TERM HUP
  if [ -n "$download_dir" ]; then rm -rf "$download_dir"; fi
  if [ -n "$staged_file" ]; then remove_staged "$staged_file"; fi
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

# fetch NAME VERSION URL SHA256: download, check, unpack NAME$EXE.
fetch() {
  local name="$1" dir="$TOOLS/$1-$2" url="$3" want="$4" got src staged
  if [ -x "$dir/$name$EXE" ]; then
    echo "$name $2 is already in place."
    return 0
  fi
  download_dir="$(mktemp -d "$ROOT/.cache/tmp/docs-tools.XXXXXX")"
  curl -fsSL --retry 3 --max-time 300 -o "$download_dir/pkg" "$url"
  got="$(sha256sum "$download_dir/pkg" | awk '{ print $1 }')"
  if [ "$got" != "$want" ]; then
    echo "DOCS FAIL: $name does not match its SHA-256 pin." >&2
    exit 1
  fi
  case "$url" in
    *.zip) unzip -q -o "$download_dir/pkg" -d "$download_dir/x" ;;
    *) mkdir -p "$download_dir/x" &&
       tar -xzf "$download_dir/pkg" -C "$download_dir/x" ;;
  esac
  src="$(find "$download_dir/x" -type f -name "$name$EXE" -print -quit)"
  if [ -z "$src" ]; then
    echo "DOCS FAIL: the $name package has no $name$EXE." >&2
    exit 1
  fi
  mkdir -p "$dir"
  staged="$dir/.$name$EXE.$$.part"
  staged_file="$staged"
  remove_staged "$staged"
  cp "$src" "$staged" || exit 1
  chmod 0555 "$staged" || exit 1
  mv -f "$staged" "$dir/$name$EXE" || exit 1
  staged_file=
  rm -rf "$download_dir"
  download_dir=
  echo "$name $2 is ready."
}

mkdir -p "$TOOLS" "$ROOT/.cache/tmp"
fetch vale "$VALE_V" "$GH/vale-cli/vale/releases/download/v$VALE_V/$VALE_A" \
  "$VALE_S"
fetch rumdl "$RUMDL_V" \
  "$GH/rvben/rumdl/releases/download/v$RUMDL_V/$RUMDL_A" "$RUMDL_S"
