#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Shell and hook mutation lane (spec 00 §3.9.3, REQ-00-021, gate
# import row 11).
# It runs only on GitHub Actions, never on a developer PC.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
export LC_ALL=C

SHARD="${1:-}"
COUNT="${2:-}"
MAP="scripts/hookmut.map"
bad=0
case "$SHARD" in "" | *[!0-9]* | 0* | ?????*) bad=1 ;; esac
case "$COUNT" in "" | *[!0-9]* | 0* | ?????*) bad=1 ;; esac
if [ "$bad" -eq 1 ] || [ "$COUNT" -lt 1 ] || [ "$SHARD" -gt "$COUNT" ]
then
  echo "usage: heavy-hookmut.sh SHARD COUNT (1 <= SHARD <= COUNT)" >&2
  exit 2
fi
SHARD=$((SHARD))
COUNT=$((COUNT))
MUTANTS=()
IS_WIN=0
case "$(uname -s)" in CYGWIN* | MINGW* | MSYS*) IS_WIN=1 ;; esac

AWK_SCAN='
  function scan(rest, kind,   pat, inner, base, blen, seg) {
    if (kind == "eq") {
      pat = "(^|[^A-Za-z0-9_])-(eq|ne)([^A-Za-z0-9_]|$)"
      inner = "-(eq|ne)"
    } else if (kind == "lt") {
      pat = "(^|[^A-Za-z0-9_])-(lt|ge)([^A-Za-z0-9_]|$)"
      inner = "-(lt|ge)"
    } else if (kind == "gt") {
      pat = "(^|[^A-Za-z0-9_])-(gt|le)([^A-Za-z0-9_]|$)"
      inner = "-(gt|le)"
    } else if (kind == "z") {
      pat = "(^|[^A-Za-z0-9_])-(z|n)([^A-Za-z0-9_]|$)"
      inner = "-(z|n)"
    } else if (kind == "and") {
      pat = "&&|[|][|]"
      inner = "&&|[|][|]"
    } else if (kind == "exit") {
      pat = "(^|[^A-Za-z0-9_])exit (0|1)([^A-Za-z0-9_]|$)"
      inner = "exit (0|1)"
    }
    if (pat == "" || !match(rest, pat)) return 0
    base = RSTART; blen = RLENGTH
    seg = substr(rest, base, blen)
    match(seg, inner)
    MSTART = base + RSTART - 1
    MLEN = RLENGTH
    return 1
  }
  # Skip equivalent and OS-unreachable mutants (Jia & Harman 2011).
  function skip_line(line, is_win) {
    if (line ~ /^[ \t]*$/ || line ~ /^[ \t]*#/) return 1
    if (!is_win &&
      line ~ /(^|[^A-Za-z0-9_])cygpath([^A-Za-z0-9_]|$)/) return 1
    return 0
  }
  function skip_tok(line, kind, abs, mlen, tok,   before, after) {
    if (kind == "and" && tok == "||") {
      after = substr(line, abs + mlen)
      if (after ~ /^[ \t]*(true|:)([^A-Za-z0-9_]|$)/) return 1
    }
    if (kind == "exit") {
      before = substr(line, 1, abs - 1)
      if (before ~ /[|][|][ \t]*$/) return 1
    }
    return 0
  }'

AWK_COUNT='
    function count_kind(line, kind,   rest, pos, c, tok) {
      if (kind == "bang") {
        return (line ~ /^[ \t]*(if|elif|while)[ \t]+!/) ? 1 : 0
      }
      c = 0; pos = 0
      while (pos < length(line)) {
        rest = substr(line, pos + 1)
        if (!scan(rest, kind)) break
        tok = substr(rest, MSTART, MLEN)
        if (!skip_tok(line, kind, pos + MSTART, MLEN, tok)) c++
        pos = pos + MSTART + MLEN - 1
      }
      return c
    }
    BEGIN { nk = split("eq lt gt z and exit bang", kinds, " ") }
    {
      line = $0
      if (skip_line(line, is_win)) next
      for (k = 1; k <= nk; k++) {
        c = count_kind(line, kinds[k])
        for (j = 1; j <= c; j++) {
          printf "%s\t%d\t%s\t%d\n", file, NR, kinds[k], j
        }
      }
    }'

AWK_MUTATE='
    function flip(tok, kind) {
      if (kind == "eq") return tok == "-eq" ? "-ne" : "-eq"
      if (kind == "lt") return tok == "-lt" ? "-ge" : "-lt"
      if (kind == "gt") return tok == "-gt" ? "-le" : "-gt"
      if (kind == "z") return tok == "-z" ? "-n" : "-z"
      if (kind == "and") return tok == "&&" ? "||" : "&&"
      if (kind == "exit") return tok == "exit 0" ? "exit 1" : "exit 0"
      return tok
    }
    function mutate(line, kind, occ,   i, out, rest, tok, idx, tok_skip) {
      if (kind == "bang") {
        if (match(line, /^[ \t]*(if|elif|while)[ \t]+!/)) {
          return substr(line, 1, RSTART + RLENGTH - 2) \
            substr(line, RSTART + RLENGTH)
        }
        return line
      }
      out = ""; i = 0; idx = 0
      while (i < length(line)) {
        rest = substr(line, i + 1)
        if (!scan(rest, kind)) break
        tok = substr(rest, MSTART, MLEN)
        tok_skip = skip_tok(line, kind, i + MSTART, MLEN, tok)
        out = out substr(line, i + 1, MSTART - 1)
        if (!tok_skip) {
          idx++
          if (idx == occ) out = out flip(tok, kind)
          else out = out tok
        } else {
          out = out tok
        }
        i = i + MSTART + MLEN - 1
      }
      if (i < length(line)) out = out substr(line, i + 1)
      return out
    }
    BEGIN {
      print mutate(ENVIRON["LINE"], ENVIRON["KIND"],
        ENVIRON["OCC"] + 0)
      exit
    }'

emit_mutants() {
  local file="$1"
  awk -v file="$file" -v is_win="$IS_WIN" "$AWK_SCAN$AWK_COUNT" "$file"
}

add_file_candidates() {
  local path="$1" regex="$2" f ln kind occ
  if [ ! -f "$path" ]; then
    echo "HEAVY FAIL: mutation map script is missing: $path" >&2
    exit 1
  fi
  if ! emit_mutants "$path" > "$MUTLIST"; then
    echo "HEAVY FAIL: could not scan $path for mutants." >&2
    exit 1
  fi
  while IFS=$'\t' read -r f ln kind occ || [ -n "$f" ]; do
    [ -n "$f" ] || continue
    MUTANTS+=("$f"$'\t'"$ln"$'\t'"$kind"$'\t'"$occ"$'\t'"$regex")
  done < "$MUTLIST"
}

collect_mutants() {
  local line path regex
  if [ ! -f "$MAP" ]; then
    echo "HEAVY FAIL: mutation map is missing: $MAP" >&2
    exit 1
  fi
  while IFS= read -r line || [ -n "$line" ]; do
    line="${line#"${line%%[![:space:]]*}"}"
    [ -n "$line" ] || continue
    case "$line" in \#*) continue ;; esac
    path="${line%%[[:space:]]*}"
    regex="${line#"$path"}"
    regex="${regex#"${regex%%[![:space:]]*}"}"
    regex="${regex%%[[:space:]]#*}"
    regex="${regex%"${regex##*[![:space:]]}"}"
    if [ -z "$regex" ]; then
      echo "HEAVY FAIL: map line has no test regex: $path" >&2
      exit 1
    fi
    add_file_candidates "$path" "$regex"
  done < "$MAP"
}

label_for() {
  case "$1" in
    eq) printf '%s' '-eq<->-ne' ;;
    lt) printf '%s' '-lt<->-ge' ;;
    gt) printf '%s' '-gt<->-le' ;;
    z) printf '%s' '-z<->-n' ;;
    and) printf '%s' '&&<->||' ;;
    exit) printf '%s' 'exit 0<->exit 1' ;;
    bang) printf '%s' 'drop !' ;;
    *) printf '%s' "$1" ;;
  esac
}

mutate_line() {
  local line="$1" kind="$2" occ="$3"
  LINE="$line" KIND="$kind" OCC="$occ" \
    awk "$AWK_SCAN$AWK_MUTATE"
}

TMPLINE=".cache/hookmut-line-$SHARD-$$"
MUTLIST=".cache/hookmut-list-$SHARD-$$"

apply_mutant() {
  local file="$1" ln="$2" kind="$3" occ="$4" old new
  old="$(awk -v n="$ln" 'NR == n { print; exit }' "$file")" || return 1
  new="$(mutate_line "$old" "$kind" "$occ")" || return 1
  if [ "$new" = "$old" ]; then
    return 1
  fi
  NEWLINE="$new" awk -v n="$ln" '
    NR == n { print ENVIRON["NEWLINE"]; next }
    { print }
  ' "$file" > "$TMPLINE" || return 1
  cat "$TMPLINE" > "$file" || return 1
  return 0
}

BACKUP=""
CURRENT=""
cleaned=0
cleanup() {
  [ "$cleaned" -eq 1 ] && return 0
  cleaned=1
  trap '' INT TERM HUP
  if [ -n "$CURRENT" ] && [ -f "$BACKUP" ]; then
    cp -p -- "$BACKUP" "$CURRENT" 2>/dev/null || true
  fi
  local p
  for p in "$BACKUP" "$TMPLINE" "$MUTLIST"; do
    if [ -n "$p" ]; then rm -f -- "$p"; fi
  done
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
trap 'exit 129' HUP

write_report() {
  local killed="$1" survived="$2" unapplied="${3:-0}" out s first=1
  out='{"shard":'"$SHARD"',"killed":'"$killed"','
  out+='"survived":'"$survived"',"survivors":['
  for s in "${SURVIVORS[@]}"; do
    s="${s//\\/\\\\}"
    s="${s//\"/\\\"}"
    if [ "$first" -eq 1 ]; then out+="\"$s\""; first=0
    else out+=",\"$s\""; fi
  done
  out+='],"unapplied":'"$unapplied"'}'
  printf '%s\n' "$out" > ".cache/hookmut-$SHARD.json"
}

mkdir -p .cache
collect_mutants
if [ "${#MUTANTS[@]}" -eq 0 ]; then
  echo "HEAVY FAIL: the mutation map yields no mutants." >&2
  exit 1
fi
KILLED=0
SURVIVED=0
SURVIVORS=()
UNAPPLIED=()
idx=0
for row in "${MUTANTS[@]}"; do
  IFS=$'\t' read -r file ln kind occ regex <<< "$row"
  if [ $((idx % COUNT)) -ne $((SHARD - 1)) ]; then
    idx=$((idx + 1))
    continue
  fi
  idx=$((idx + 1))
  BACKUP=".cache/hookmut-backup-$SHARD-$$"
  cp -p -- "$file" "$BACKUP"
  CURRENT="$file"
  if ! apply_mutant "$file" "$ln" "$kind" "$occ"; then
    UNAPPLIED+=("$file:$ln $(label_for "$kind")")
    cp -p -- "$BACKUP" "$file"
    rm -f -- "$BACKUP"
    CURRENT=""
    continue
  fi
  rc=0
  GOMAXPROCS=2 timeout 300 go test -count=1 -failfast -run "$regex" \
    ./internal/gate || rc=$?
  cp -p -- "$BACKUP" "$file"
  rm -f -- "$BACKUP"
  CURRENT=""
  if [ "$rc" -eq 0 ]; then
    SURVIVED=$((SURVIVED + 1))
    SURVIVORS+=("$file:$ln $(label_for "$kind")")
  else
    KILLED=$((KILLED + 1))
  fi
done
write_report "$KILLED" "$SURVIVED" "${#UNAPPLIED[@]}"
for s in "${SURVIVORS[@]}"; do
  printf '%s\n' "$s"
done
# A mutant that did not change its line was never tested. Skipping it
# would let a shard pass with nothing tested, so it fails the lane.
if [ "${#UNAPPLIED[@]}" -gt 0 ]; then
  for s in "${UNAPPLIED[@]}"; do
    echo "HEAVY FAIL: UNAPPLIED mutant did not apply: $s" >&2
  done
  exit 1
fi
TOTAL=$((KILLED + SURVIVED))
# A shard may get none of a non-zero total; the checks above fail a
# map that yields no mutant and a mutant that does not apply.
if [ "$TOTAL" -eq 0 ]; then
  exit 0
fi
if [ $((KILLED * 100)) -lt $((TOTAL * 95)) ]; then
  echo "HEAVY FAIL: hook mutation score ${KILLED}/${TOTAL} is below 95%." >&2
  exit 1
fi
