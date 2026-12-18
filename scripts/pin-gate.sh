#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Rewrite the vault pins for the staged tree. Run by the
# owner, or by any agent on the owner's standing instruction. A re-pin
# approves nothing alone: the commit still needs the 52-skill
# receipt. Every run is journalled (spec 00 section 3.4.1).
set -u
set -o pipefail
unset GIT_INDEX_FILE GIT_DIR GIT_WORK_TREE GIT_COMMON_DIR
export GIT_NO_REPLACE_OBJECTS=1
# One byte order for sort and one meaning for [A-Za-z] in patterns.
export LC_ALL=C

fail() {
  echo "PIN FAIL: $1" >&2
  exit 1
}

ACTOR="${PIN_ACTOR:-owner}"
[[ "$ACTOR" =~ ^[A-Za-z0-9._-]+$ ]] ||
  fail "PIN_ACTOR may only use letters, digits, '.', '_', and '-'."

ROOT="$(git rev-parse --show-toplevel)" || exit 1
VAULT="$(cd "$ROOT/.." && pwd)/leviathan-meanders-vault"
PINS="$VAULT/policy/gate-pins.txt"
SKILL_PINS="$VAULT/policy/skill-pins.txt"
PLUGIN_PINS="$VAULT/policy/plugin-pins.txt"
HOOK_PINS="$VAULT/policy/plugin-hook-pins.txt"
JOURNAL="$VAULT/policy/pin-journal.txt"
HISTORY="$VAULT/policy/skill-pin-history.txt"
GIT=(git -c core.quotePath=false -C "$ROOT")

"${GIT[@]}" diff --quiet || fail "stage or restore the worktree first."
mkdir -p "$VAULT/policy" || exit 1
# Write every file to a temp file beside it, then rename, so a hook
# never reads a half-written pin list.
PTMP=""
STMP=""
PLTMP=""
JTMP=""
DTMP=""
OLDP=""
OLDS=""
OLDPL=""
HTMP=""
cleaned=0
cleanup() {
  if [ "$cleaned" = 1 ]; then return 0; fi
  cleaned=1
  trap '' INT TERM HUP
  rm -f "$PTMP" "$STMP" "$PLTMP" "$JTMP" "$DTMP" \
    "$OLDP" "$OLDS" "$OLDPL" "$HTMP"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP
PTMP="$(mktemp "$VAULT/policy/.gate-pins.XXXXXX")" || exit 1
STMP="$(mktemp "$VAULT/policy/.skill-pins.XXXXXX")" || exit 1
PLTMP="$(mktemp "$VAULT/policy/.plugin-pins.XXXXXX")" || exit 1
JTMP="$(mktemp "$VAULT/policy/.pin-journal.XXXXXX")" || exit 1
DTMP="$(mktemp "$VAULT/policy/.pin-diff.XXXXXX")" || exit 1
OLDP="$(mktemp "$VAULT/policy/.old-gate.XXXXXX")" || exit 1
OLDS="$(mktemp "$VAULT/policy/.old-skill.XXXXXX")" || exit 1
OLDPL="$(mktemp "$VAULT/policy/.old-plugin.XXXXXX")" || exit 1
HTMP="$(mktemp "$VAULT/policy/.skill-history.XXXXXX")" || exit 1

# pin_records prints "hash  path" for each staged record that
# ls-files -s -z gives on standard input. With -z no path is quoted.
# A path with a blank cannot be pinned (the gate splits on blanks),
# so it fails loudly instead of being pinned wrong.
pin_records() {
  local rec meta path mode sha
  while IFS= read -r -d '' rec; do
    meta="${rec%%$'\t'*}"
    path="${rec#*$'\t'}"
    read -r mode sha _ <<< "$meta"
    case "$path" in
      *[[:space:]]*) fail "a pinned path holds a blank: rename it." ;;
    esac
    [ "${#sha}" -eq 64 ] || [ "${#sha}" -eq 40 ] ||
      fail "cannot read the staged tree."
    printf '%s  %s\n' "$sha" "$path"
  done
}

# exec_records keeps only the records with executable mode 100755.
exec_records() {
  local rec
  while IFS= read -r -d '' rec; do
    case "$rec" in
      100755\ *) printf '%s\0' "$rec" ;;
    esac
  done
}

# Pin the scripts and .github folders, lefthook.yml, the docs checker
# configs (.rumdl.toml, .vale.ini, .vale/), every *.sh or
# *.bash file, every Rust tool config, every build.rs, and every
# executable file anywhere. The gate refuses such a file when it is
# not in this list (isOwnerPinned), so a new one needs owner review.
# Case is ignored, as the gate ignores it.
{
  "${GIT[@]}" ls-files -s -z -- LICENSE .gitattributes \
    ':(icase)lefthook.yml' ':(icase)scripts' ':(icase).github' \
    ':(icase).rumdl.toml' ':(icase).vale.ini' ':(icase).vale' \
    ':(icase)*.sh' ':(icase)*.bash' \
    ':(icase)rust-toolchain' ':(icase)*/rust-toolchain' \
    ':(icase)rust-toolchain.toml' ':(icase)*/rust-toolchain.toml' \
    ':(icase).cargo/config' ':(icase)*/.cargo/config' \
    ':(icase).cargo/config.toml' ':(icase)*/.cargo/config.toml' \
    ':(icase).cargo/audit.toml' ':(icase)*/.cargo/audit.toml' \
    ':(icase)audit.toml' ':(icase)*/audit.toml' \
    ':(icase)clippy.toml' ':(icase)*/clippy.toml' \
    ':(icase).clippy.toml' ':(icase)*/.clippy.toml' \
    ':(icase)rustfmt.toml' ':(icase)*/rustfmt.toml' \
    ':(icase).rustfmt.toml' ':(icase)*/.rustfmt.toml' \
    ':(icase)deny.toml' ':(icase)*/deny.toml' \
    ':(icase).deny.toml' ':(icase)*/.deny.toml' \
    ':(icase)deny.exceptions.toml' ':(icase)*/deny.exceptions.toml' \
    ':(icase).deny.exceptions.toml' \
    ':(icase)*/.deny.exceptions.toml' \
    ':(icase)build.rs' ':(icase)*/build.rs' \
    specs/00-gates.md go.mod \
    cmd/lm-gate AGENTS.md CLAUDE.md GEMINI.md internal/gate |
    pin_records || exit 1
  "${GIT[@]}" ls-files -s -z | exec_records | pin_records || exit 1
} | sort -u > "$PTMP" || fail "cannot list the pinned files."

# hash_staged prints sorted "<sha256>  <path>" lines for staged paths
# matching the given git pathspecs.
hash_staged() {
  local p h
  "${GIT[@]}" ls-files -z -- "$@" |
  while IFS= read -r -d '' p; do
    case "$p" in
      *[[:space:]]*)
        fail "a pinned path holds a blank: rename it." ;;
    esac
    h="$("${GIT[@]}" cat-file blob ":$p" |
      sha256sum | awk '{ print $1 }')" || exit 1
    [[ "$h" =~ ^[0-9a-f]{64}$ ]] || exit 1
    printf '%s  %s\n' "$h" "$p"
  done | sort
}

# check_plugin_hooks requires every staged file under
# plugins/claude-leviathan/hooks/ to match an entry in HOOK_PINS.
check_plugin_hooks() {
  local h p lp
  while read -r h p; do
    lp="$(printf '%s' "$p" | tr '[:upper:]' '[:lower:]')"
    case "$lp" in
      plugins/claude-leviathan/hooks/*)
        [ -f "$HOOK_PINS" ] && [ -r "$HOOK_PINS" ] ||
          fail "approve hook $p in plugin-hook-pins.txt."
        awk -v h="$h" -v p="$p" \
          'NF == 2 && $1 == h && $2 == p { ok = 1 } END { exit !ok }' \
          "$HOOK_PINS" ||
          fail "approve hook $p in plugin-hook-pins.txt."
        ;;
    esac
  done < "$1"
}

hash_staged '.opencode/skills/*/SKILL.md' > "$STMP" ||
  fail "cannot hash the skills."
[ -s "$PTMP" ] && [ -s "$STMP" ] || fail "a pin list is empty."

hash_staged ':(icase)plugins/claude-leviathan/' > "$PLTMP" ||
  fail "cannot hash the plugin files."
if [ -s "$PLTMP" ]; then
  check_plugin_hooks "$PLTMP"
fi

# old_pins prints an old pin list sorted. A missing list is the first
# pin and reads as empty; a list that exists but cannot be read fails.
old_pins() {
  if [ ! -e "$1" ]; then
    return 0
  fi
  [ -f "$1" ] && [ -r "$1" ] || fail "cannot read $1."
  sort "$1" || fail "cannot read $1."
}

# Compare sorted old pins with sorted new pins, so an unchanged file
# never shows up. diff exits 1 when the lists differ; 2 is an error.
old_pins "$PINS" > "$OLDP"
old_pins "$SKILL_PINS" > "$OLDS"
if [ -s "$PLTMP" ]; then
  old_pins "$PLUGIN_PINS" > "$OLDPL"
fi
{
  diff "$OLDP" "$PTMP"
  [ $? -le 1 ] || fail "cannot compare the gate pins."
  diff "$OLDS" "$STMP"
  [ $? -le 1 ] || fail "cannot compare the skill pins."
  if [ -s "$PLTMP" ]; then
    diff "$OLDPL" "$PLTMP"
    [ $? -le 1 ] || fail "cannot compare the plugin pins."
  fi
} > "$DTMP" || exit 1
CHANGED="$(awk '/^[<>]/ { print $3 }' "$DTMP" | sort -u |
  tr '\n' ' ')" || fail "cannot list the changed pins."
CHANGED="${CHANGED% }"
TREE="$("${GIT[@]}" write-tree)" || exit 1

# Write and check the journal line before the renames. It is appended
# only after both renames worked.
printf '%s tree=%s actor=%s changed=%s\n' \
  "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$TREE" "$ACTOR" \
  "${CHANGED:-none}" > "$JTMP" || fail "cannot write the journal line."
[ "$(wc -l < "$JTMP")" -eq 1 ] || fail "the journal line is not one line."

# A skill pin that this run replaces moves to the history list with
# the commit HEAD holds now, so that commit and the ones before it
# still match the skill file they were reviewed with (spec 00 §3.3).
# With no HEAD yet there is nothing to keep. It is written before the
# renames: an extra line for a pin that stays current changes nothing.
UPTO="$("${GIT[@]}" rev-parse --verify -q 'HEAD^{commit}')" || UPTO=""
: > "$HTMP"
if [ -n "$UPTO" ]; then
  comm -23 "$OLDS" "$STMP" |
    awk -v upto="$UPTO" -v when="$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
      'NF == 2 { print $1 "  " $2 "  upto=" upto "  retired=" when }' \
      > "$HTMP" || fail "cannot list the retired skill pins."
fi
if [ -s "$HTMP" ]; then
  cat "$HTMP" >> "$HISTORY" || fail "cannot write $HISTORY."
fi

# The two renames are not one atomic step. A hook that runs between
# them may fail once; retrying it is enough.
mv -f "$PTMP" "$PINS" || fail "cannot write $PINS."
mv -f "$STMP" "$SKILL_PINS" || fail "cannot write $SKILL_PINS."
WROTE_PLUGIN=0
if [ -s "$PLTMP" ]; then
  mv -f "$PLTMP" "$PLUGIN_PINS" || fail "cannot write $PLUGIN_PINS."
  WROTE_PLUGIN=1
fi
cat "$JTMP" >> "$JOURNAL" ||
  fail "the pins changed but the journal line was not written."

if [ "$WROTE_PLUGIN" -eq 1 ]; then
  echo "Wrote $PINS, $SKILL_PINS, and $PLUGIN_PINS."
else
  echo "Wrote $PINS and $SKILL_PINS."
fi
