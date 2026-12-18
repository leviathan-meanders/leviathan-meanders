#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Write the four Git hook files that start the pinned Lefthook
# (ADR-0005). scripts/hooks/install.sh runs it after it checked the
# binary against its pin:
#   "$BASH" scripts/hooks/stubs.sh <binary path from the root> <sha256>
# Each hook file runs only that binary, checks its SHA-256 every time,
# and fails closed. The hook file Lefthook writes itself would look in
# an override variable, on PATH, and in package-manager folders first,
# and would pass silently when it found nothing (spec 00 E-118). It
# also stops when a Lefthook switch that skips hooks is set in the
# environment, even one typed in a terminal (E-121).
# Example: after ./.cache is deleted, a commit stops with "HOOK FAIL"
# instead of running no check at all.
set -u
set -o pipefail
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
export GIT_NO_REPLACE_OBJECTS=1

HOOKS="pre-commit commit-msg post-commit pre-push"

fail() {
  echo "HOOKS FAIL: $1" >&2
  exit 1
}

[ "$#" -eq 2 ] || fail "usage: stubs.sh <binary path> <sha256>"
REL="$1"
WANT="$2"
# Only a plain path under .cache/tools/, so the path is safe to write
# into a hook file between double quotes.
[[ "$REL" =~ ^\.cache/tools/[A-Za-z0-9._/-]+$ ]] &&
  [[ "$REL" != *..* ]] ||
  fail "the binary must sit under .cache/tools/: $REL"
[[ "$WANT" =~ ^[0-9a-f]{64}$ ]] || fail "the SHA-256 pin is not valid"

DIR="$(git rev-parse --path-format=absolute --git-path hooks)" ||
  fail "this is not a Git repository"
mkdir -p "$DIR" || fail "cannot create $DIR"

# hook_file prints the hook file for hook $1. In it, "\$" is a dollar
# sign that the hook file reads when it runs; $REL and $WANT are
# written in now.
hook_file() {
  cat <<EOF
#!/usr/bin/env bash
# LEFTHOOK hook file written by scripts/hooks/stubs.sh (ADR-0005).
# It runs only the pinned Lefthook and fails closed. Do not edit it;
# run "\$BASH" scripts/hooks/install.sh again instead.
if env | grep -Eiq '^LEFTHOOK(_EXCLUDE|_CONFIG|_BIN)?='; then
  echo "HOOK FAIL: a Lefthook switch is set; hooks are never skipped." >&2
  echo "  fix: unset it, then retry (spec 00 E-121)." >&2
  exit 1
fi
root="\$(git rev-parse --show-toplevel)" || exit 1
bin="\$root/$REL"
sum="\$(sha256sum "\$bin" 2>/dev/null)"
if [ "\${sum%% *}" != "$WANT" ]; then
  echo "HOOK FAIL: $REL is missing or differs from its pin." >&2
  echo "  fix: download it again, then run the install." >&2
  exit 1
fi
export LM_HOOK_ARGC="\$#"
export LM_HOOK_ARG1="\${1:-}"
export LM_HOOK_ARG2="\${2:-}"
exec "\$bin" run "$1" "\$@"
EOF
}

hook_stage=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -f "$hook_stage"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

for hook in $HOOKS; do
  hook_stage="$(mktemp "$DIR/.$hook.XXXXXX")" ||
    fail "cannot write in $DIR"
  if ! { hook_file "$hook" > "$hook_stage" &&
    chmod 0755 "$hook_stage" &&
    mv -f "$hook_stage" "$DIR/$hook"; }; then
    fail "cannot write the $hook hook"
  fi
  hook_stage=""
done
echo "Wrote the fail-closed $HOOKS hook files."
