#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Install the Git hooks with the pinned Lefthook (ADR-0005). The binary
# lives under {CACHE_ROOT}/tools/ (./.cache/tools/ in development). Its
# SHA-256 must match the pin below, which must match the ADR-0005 pin
# table, or nothing is installed. Run once per clone:
#   "$BASH" scripts/hooks/install.sh
set -u
set -o pipefail
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
export GIT_NO_REPLACE_OBJECTS=1

# The pin (ADR-0005). A test compares these values with the ADR.
VERSION="2.3.2"
SHA_LINUX="1e3fa8e82f7088a3a80811d32c2aeab3867b010c0fc184ef29cea8973a2caab4"
SHA_WINDOWS="8d32b83d93abf30d89de7d45151ab4311cf97c187d7e7db8ddec9549d4517558"
HOOKS="pre-commit commit-msg post-commit pre-push"

fail() {
  echo "HOOKS FAIL: $1" >&2
  echo "  fix: $2" >&2
  exit 1
}

# WSL refusal (ADR-0010). Keep in sync with scripts/gate.sh.
if [ -n "${WSL_DISTRO_NAME:-}" ] || [ -n "${WSL_INTEROP:-}" ] ||
  grep -qi microsoft /proc/sys/kernel/osrelease 2>/dev/null; then
  fail "WSL is banned (ADR-0010)" "use Git Bash on Windows or native Linux"
fi
if ( set +o pipefail; env |
  grep -Eiq '^LEFTHOOK(_EXCLUDE|_CONFIG|_BIN)?=' ); then
  fail "a Lefthook switch is set" "unset it, then retry (spec 00 E-121)"
fi

ROOT="$(git rev-parse --show-toplevel)" || exit 1
[ "$(uname -m)" = "x86_64" ] ||
  fail "only x86-64 is supported" "use a Windows 11 or Linux x64 machine"
case "$(uname -s)" in
  MINGW*|MSYS*|CYGWIN*)
    ASSET="lefthook_${VERSION}_Windows_x86_64.exe"; WANT="$SHA_WINDOWS" ;;
  Linux) ASSET="lefthook_${VERSION}_Linux_x86_64"; WANT="$SHA_LINUX" ;;
  *) fail "this system is not supported" "use Windows 11 or Linux" ;;
esac
REL=".cache/tools/lefthook-$VERSION/$ASSET"
BIN="$ROOT/$REL"

# sha_of prints the SHA-256 of a file, or nothing.
sha_of() {
  sha256sum "$1" 2>/dev/null | awk '{ print $1 }'
}

[ -f "$BIN" ] || fail "the pinned Lefthook is missing: $REL" \
  "download $ASSET from the official v$VERSION release into that folder"
[ "$(sha_of "$BIN")" = "$WANT" ] ||
  fail "$REL does not match its SHA-256 pin" \
    "delete it and download it again from the official release"
# Read-only and executable: the 7-day cache prune keeps a read-only
# file (ADR-0003), so the pinned binary is never pruned away.
chmod 0555 "$BIN" ||
  fail "cannot make $REL read-only" "check the folder permissions"

# The hook files below never look on PATH, but a different lefthook
# there is one "lefthook install" away from replacing them.
for name in lefthook lefthook.exe lefthook.bat lefthook.cmd; do
  other="$(command -v "$name" 2>/dev/null)" || continue
  [ "$(sha_of "$other")" = "$WANT" ] ||
    fail "an unpinned $name is on PATH: $other" \
      "remove it from PATH, then retry"
done

# Refuse global or system core.hooksPath before writing any default hook.
for scope in --global --system; do
  if git -C "$ROOT" config "$scope" --get core.hooksPath >/dev/null 2>&1
  then
    fail "core.hooksPath is still set ($scope)" \
      "run git config $scope --unset core.hooksPath, then retry"
  fi
done
# --reset-hooks-path drops an old core.hooksPath (the retired
# .githooks setting), so Git runs the hooks Lefthook writes.
( cd "$ROOT" && "$BIN" install --reset-hooks-path ) ||
  fail "lefthook install failed" "read the message above"
if git -C "$ROOT" config --get core.hooksPath >/dev/null 2>&1; then
  fail "core.hooksPath is still set" \
    "run git config --global --unset core.hooksPath, then retry"
fi
# Replace the hook files Lefthook wrote with fail-closed ones that run
# only the pinned binary (scripts/hooks/stubs.sh, spec 00 E-118).
( cd "$ROOT" && "$BASH" scripts/hooks/stubs.sh "$REL" "$WANT" ) ||
  fail "the hook files were not written" "read the message above"
DIR="$(git -C "$ROOT" rev-parse --path-format=absolute --git-path hooks)"
for hook in $HOOKS; do
  grep -qF "exec \"\$bin\" run \"$hook\"" "$DIR/$hook" 2>/dev/null &&
    grep -qF "\"$WANT\"" "$DIR/$hook" ||
    fail "the $hook hook was not installed" "read the message above"
done
echo "Installed the $HOOKS hooks with Lefthook $VERSION."
