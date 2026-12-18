#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# heavy-scan.sh KIND: one pinned scan of the heavy run (spec 00
# §3.9.3, REQ-00-149 to REQ-00-152). KIND is one of:
#   secrets  gitleaks over the whole Git history (gate import row 18)
#   vulns    osv-scanner over every lockfile (row 21)
#   sbom     a CycloneDX bill of materials, and a licence check of
#            every component in it (row 22)
#   links    lychee over every Markdown link (row 50)
#   licences test-only helper that checks one SBOM file's licences
# Each tool is pinned: the Go tools by module version, checked by the
# Go checksum database; lychee by its release file's SHA-256 (owner
# 2026-12-15). Each reads only its owner-pinned config next to this
# script (scan-*.toml), and a scan refuses a tree that holds a file
# the tool would read by itself to hide a finding. It runs only on
# GitHub Actions, never on a developer PC (ADR-0019). Example:
# heavy-scan.sh secrets fails when any commit holds something that
# looks like a key, and never prints the key.
set -euo pipefail
if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
export GOFLAGS=
export GOENV=off
export GOWORK=off
export GO111MODULE=on
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
GITLEAKS=github.com/zricethezav/gitleaks/v8@v8.30.1
OSV=github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.1
SBOM=github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@v1.12.0
LYCHEE_URL=https://github.com/lycheeverse/lychee/releases/download/
LYCHEE_URL="${LYCHEE_URL}lychee-v0.24.2/lychee-x86_64-unknown-linux-gnu.tar.gz"
LYCHEE_SHA=1f4e0ef7f6554a6ed33dd7ac144fb2e1bbed98598e7af973042fc5cd43951c9a
# Licences a shipped component may carry (spec 00 §3.12).
ALLOWED='Apache-2.0 MIT BSD-2-Clause BSD-3-Clause ISC Zlib Unicode-3.0'
# File names a scanner reads by itself to hide findings. The pinned
# scan-*.toml configs replace them, so the tree may not hold one.
HIDERS='.gitleaks.toml .gitleaksignore osv-scanner.toml'
HIDERS="$HIDERS lychee.toml .lycheeignore"
BIN="${RUNNER_TEMP:-.cache}/scan-bin"
mkdir -p "$BIN" .cache

# Written reason (spec 00 §3.12): heavy-scan.sh is a standalone heavy
# Bash script tested under Git Bash on Windows (which ships no jq)
# without compiling Go tools in the scan lane.
# SBOM_LEAVES turns JSON into one "path<TAB>value" line per scalar,
# for example .components[0].name<TAB>x, and one "path<TAB><TAB>{"
# line where each object opens, so an object with no scalar is still
# seen. Escaped tabs and line breaks flatten to spaces in the TSV output
# so the tab marker stays unique. Bad JSON exits 2.
SBOM_LEAVES='
BEGIN { st = "val" }
function bad() { err = 1; exit 2 }
function flat(x) { gsub(/[\t\r\n]/, " ", x); return x }
function after_val() {
  if (d == 0) st = "end"
  else st = (ty[d] == "o") ? "oa" : "aa"
}
function push(t) {
  if (st != "val" && st != "av0") bad()
  if (t == "o") print where() "\t\t{"
  d++; ty[d] = t; ix[d] = 0; ky[d] = ""
  st = (t == "o") ? "ok0" : "av0"
}
function pop(t) {
  if (d < 1 || ty[d] != t) bad()
  if (t == "o" && st != "ok0" && st != "oa") bad()
  if (t == "a" && st != "av0" && st != "aa") bad()
  d--; after_val()
}
function where(   l, p) {
  p = ""
  for (l = 1; l <= d; l++)
    p = p (ty[l] == "o" ? "." ky[l] : "[" ix[l] "]")
  return p
}
function read_str(s, start, n,   j, ch, e, out) {
  j = start + 1; out = ""
  while (j <= n) {
    ch = substr(s, j, 1)
    if (ch == "\"") { end_pos = j + 1; return out }
    if (ch == "\\") {
      j++
      if (j > n) bad()
      e = substr(s, j, 1)
      if (e == "\"") out = out "\""
      else if (e == "\\") out = out "\\"
      else if (e == "/") out = out "/"
      else if (e == "b") out = out "\b"
      else if (e == "f") out = out "\f"
      else if (e == "n") out = out "\n"
      else if (e == "r") out = out "\r"
      else if (e == "t") out = out "\t"
      else if (e == "u") {
        if (j + 4 > n || substr(s, j + 1, 4) !~ /^[0-9A-Fa-f]{4}$/) bad()
        out = out "\\u" substr(s, j + 1, 4); j += 4
      } else bad()
    } else {
      if (ch < " ") bad()
      out = out ch
    }
    j++
  }
  bad()
}
function valid_bare(tok) {
  if (tok == "true" || tok == "false" || tok == "null") return 1
  return tok ~ /^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$/
}
{
  s = $0; n = length(s); i = 1
  while (i <= n) {
    c = substr(s, i, 1)
    if (c == " " || c == "\t" || c == "\r") { i++; continue }
    if (c == "{") { push("o"); i++; continue }
    if (c == "[") { push("a"); i++; continue }
    if (c == "}") { pop("o"); i++; continue }
    if (c == "]") { pop("a"); i++; continue }
    if (c == ":") {
      if (st != "col") bad()
      st = "val"; i++; continue
    }
    if (c == ",") {
      if (st == "oa") st = "ok"
      else if (st == "aa") { ix[d]++; st = "val" }
      else bad()
      i++; continue
    }
    if (c == "\"") {
      v = read_str(s, i, n); i = end_pos
      if (st == "ok0" || st == "ok") { ky[d] = flat(v); st = "col" }
      else if (st == "val" || st == "av0") {
        print where() "\t" flat(v); after_val()
      } else bad()
      continue
    }
    if (st != "val" && st != "av0") bad()
    j = i
    while (j <= n && substr(s, j, 1) ~ /[-+.0-9A-Za-z]/) j++
    if (j == i) bad()
    v = substr(s, i, j - i); i = j
    if (!valid_bare(v)) bad()
    print where() "\t" v; after_val()
  }
}
END { if (!err && (d != 0 || st != "end")) exit 2 }'

# SBOM_CHECK reads the leaves and checks every component on its own:
# the root (.metadata.component) and every .components[N] below it or
# below the top, at any depth. Tool entries (.metadata.tools) are not
# shipped, so they are not components. Each component needs a
# licence, each licence item needs a term, and each licence id, name,
# and SPDX expression term must be in ALLOWED; a blank term or an
# operator-only expression is "(empty)". Example: MIT passes; a
# missing licence, "GPL-3.0-or-later", "MIT WITH x", an id "", or an
# expression "AND" fails.
SBOM_CHECK='
BEGIN { FS = "\t"; m = split(allowed, a, " ")
  for (k = 1; k <= m; k++) ok[a[k]] = 1 }
function fail(msg) { print "HEAVY FAIL: " msg > "/dev/stderr"; bad = 1 }
function add(c, id) {
  if (id !~ /[^ ]/) id = "(empty)"
  lic[c, ++cnt[c]] = id
}
$1 != "" && $1 ~ /^(\.metadata\.component)?(\.components\[[0-9]+\])*$/ {
  if (!($1 in seen)) { seen[$1] = 1; n++; order[n] = $1 }
}
$1 ~ /\.licenses\[[0-9]+\]$/ && !($1 in item) {
  item[$1] = 1; ni++; items[ni] = $1
}
NF == 2 && match($1, /\.[^.]+$/) {
  p = substr($1, 1, RSTART - 1); key = substr($1, RSTART + 1)
  if (key == "bom-ref") ref[p] = $2
  if (key == "name" && !(p in nm)) nm[p] = $2
}
match($1, /\.licenses\[[0-9]+\]\.(license\.(id|name)|expression)$/) {
  if (NF != 2) next
  c = substr($1, 1, RSTART - 1); v = $2
  it = $1; sub(/\.(license\.(id|name)|expression)$/, "", it); got[it] = 1
  if ($1 ~ /expression$/) {
    gsub(/[()]/, " ", v); t = split(v, w, " "); u = 0
    for (k = 1; k <= t; k++)
      if (w[k] != "AND" && w[k] != "OR") { add(c, w[k]); u++ }
    if (u == 0) add(c, "(empty)")
  } else add(c, v)
}
END {
  if (n == 0) fail("the SBOM names no component.")
  for (k = 1; k <= ni; k++) {
    it = items[k]; c = it; sub(/\.licenses\[[0-9]+\]$/, "", c)
    if ((c in seen) && !(it in got)) add(c, "(empty)")
  }
  for (k = 1; k <= n; k++) {
    c = order[k]; label = (c in ref) ? ref[c] : ((c in nm) ? nm[c] : c)
    if (cnt[c] == 0) { fail(label " has no licence."); continue }
    for (j = 1; j <= cnt[c]; j++) {
      tok = lic[c, j]
      if (!(tok in ok))
        fail("licence " tok " of " label " is not allowed.")
      else used[tok] = 1
    }
  }
  for (id in used) ids = ids " " id
  if (bad) exit 1
  print "SBOM: " n " components; licences:" ids "."
}'

install_go() {
  GOBIN="$BIN" go install "$1"
}

# no_hiders CFG checks that the pinned config CFG is in place, and
# fails when the tree holds a file named in HIDERS, case ignored
# (REQ-00-159).
no_hiders() {
  local cfg="$1" f b found=0
  if [ ! -f "$cfg" ]; then
    echo "HEAVY FAIL: the pinned config $cfg is missing." >&2
    exit 1
  fi
  # -z keeps Git from quoting an unusual path ("d\303\251/x"), so the
  # file name is compared as it is. A failed list fails closed.
  git ls-files -co -z > "$BIN/files.z" || {
    echo "HEAVY FAIL: Git could not list the files." >&2
    exit 1; }
  while IFS= read -r -d '' f; do
    b="${f##*/}"
    case " $HIDERS " in
      *" ${b,,} "*)
        echo "HEAVY FAIL: $f would hide scan findings; remove it." >&2
        found=1 ;;
    esac
  done < "$BIN/files.z"
  [ "$found" -eq 0 ] || exit 1
}

scan_secrets() {
  no_hiders "$HERE/scan-gitleaks.toml"
  install_go "$GITLEAKS"
  # --redact keeps any found secret out of the log. The ignore path is
  # a folder with no .gitleaksignore, and gitleaks allow comments are
  # not obeyed.
  "$BIN/gitleaks" git --redact --no-banner --exit-code 1 \
    --config "$HERE/scan-gitleaks.toml" --gitleaks-ignore-path "$BIN" \
    --ignore-gitleaks-allow \
    --report-format json --report-path .cache/gitleaks.json .
}

# lockfiles lists every tracked lockfile the scanner understands. The
# Lean proofs/lake-manifest.json is not one (osv-scanner cannot read
# it), so its pins are checked by the Lean hand-pin rule instead.
lockfiles() {
  git ls-files -- go.mod '**/go.mod' Cargo.lock '**/Cargo.lock' \
    pnpm-lock.yaml '**/pnpm-lock.yaml' composer.lock '**/composer.lock' |
    sort -u
}

scan_vulns() {
  no_hiders "$HERE/scan-osv.toml"
  install_go "$OSV"
  local args=() f
  lockfiles > "$BIN/lockfiles.txt" || {
    echo "HEAVY FAIL: Git could not list the lockfiles." >&2
    exit 1; }
  while IFS= read -r f; do
    if [ -n "$f" ]; then
      args+=(--lockfile "$f")
    fi
  done < "$BIN/lockfiles.txt"
  if [ "${#args[@]}" -eq 0 ]; then
    echo "HEAVY FAIL: no lockfile to scan; go.mod must exist." >&2
    exit 1
  fi
  # The table goes to the log and to .cache/osv.txt; a found
  # vulnerability exits non-zero (pipefail).
  "$BIN/osv-scanner" scan source --config "$HERE/scan-osv.toml" \
    "${args[@]}" | tee .cache/osv.txt
}

scan_sbom() {
  install_go "$SBOM"
  "$BIN/cyclonedx-gomod" mod -json -licenses \
    -output .cache/sbom.cdx.json .
  check_licences .cache/sbom.cdx.json
}

# check_licences FILE checks each component of a CycloneDX SBOM on its
# own (SBOM_CHECK), and fails on a missing SBOM or bad JSON.
check_licences() {
  local file="$1" leaves
  [ -s "$file" ] || { echo "HEAVY FAIL: the SBOM is missing." >&2
    exit 1; }
  leaves=$(LC_ALL=C awk "$SBOM_LEAVES" "$file") || {
    echo "HEAVY FAIL: the SBOM is not valid JSON." >&2
    exit 1; }
  printf '%s\n' "$leaves" | LC_ALL=C awk -v allowed="$ALLOWED" "$SBOM_CHECK"
}

scan_links() {
  no_hiders "$HERE/scan-lychee.toml"
  local tgz="$BIN/lychee.tar.gz"
  curl -fsSL --retry 3 --max-time 300 -o "$tgz" "$LYCHEE_URL"
  echo "$LYCHEE_SHA  $tgz" | sha256sum -c --quiet - || {
    echo "HEAVY FAIL: the lychee download does not match its pin." >&2
    exit 1; }
  tar -xzf "$tgz" -C "$BIN" lychee
  # Placeholders such as {SITE_DOMAIN} and example hosts are not links.
  git ls-files -z -- ':(icase)*.md' | xargs -0 "$BIN/lychee" --no-progress \
    --config "$HERE/scan-lychee.toml" \
    --max-retries 3 --exclude '\{[A-Z_]+\}' \
    --exclude '\.(example|invalid|test|localhost)(/|$)' \
    --exclude '^https?://(127\.0\.0\.1|localhost)' --
}

case "${1:-}" in
  secrets) scan_secrets ;;
  vulns) scan_vulns ;;
  sbom) scan_sbom ;;
  licences) check_licences "${2:-}" ;;
  links) scan_links ;;
  *)
    echo "usage: heavy-scan.sh secrets|vulns|sbom|links" >&2
    exit 64 ;;
esac
