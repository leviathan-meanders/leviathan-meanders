#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Commit gate for Leviathan Meanders. Runs on Git Bash and Linux.
set -uo pipefail

ROOT="$(git rev-parse --show-toplevel 2>/dev/null)" || {
  echo "GATE FAIL: not inside a Git repository." >&2
  exit 1
}
cd "$ROOT" || exit 1

FAIL=0
STAGED="$(git diff --cached --name-only --diff-filter=ACMR)"
ADDED="$(git diff --cached --name-only --diff-filter=A)"

note() { printf '%s\n' "$*"; }
fail_item() { printf 'GATE FAIL: %s\n' "$*" >&2; FAIL=1; }

is_binary() {
  case "${1##*.}" in
    png|jpg|jpeg|gif|ico|woff2|onnx|gguf|dll|exe|zip|pdf|jar)
      return 0 ;;
    *) return 1 ;;
  esac
}

is_code() {
  case "${1##*.}" in
    go|cpp|h|hpp|cu|cuh|ts|html|scss|sh|sql|json|yml|yaml|toml)
      return 0 ;;
    *) return 1 ;;
  esac
}

check_names() {
  local f base
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    base="$(basename "$f")"
    case "$base" in
      *.ps1|*.psm1|*.psd1)
        fail_item "$f: PowerShell files are banned." ;;
      *.py)
        fail_item "$f: Python files are banned." ;;
      *.java|*.gradle|*.kts)
        fail_item "$f: Java and Gradle files are banned." ;;
      *.bat|*.cmd)
        fail_item "$f: Use Bash, not .bat or .cmd." ;;
      Dockerfile|Dockerfile.*|docker-compose.*|compose.yaml|compose.yml)
        fail_item "$f: container files are banned." ;;
    esac
  done <<< "$STAGED"
}

check_php() {
  local f
  while IFS= read -r f; do
    case "$f" in
      *.php)
        case "$f" in
          wp-plugin/*|xenforo-addon/*) ;;
          *) fail_item "$f: PHP is only allowed in the two plugins." ;;
        esac ;;
    esac
  done <<< "$STAGED"
}

check_shell_content() {
  local f
  while IFS= read -r f; do
    case "$f" in
      *.sh) ;;
      *) continue ;;
    esac
    case "$f" in
      scripts/gate.sh|scripts/tests/*) continue ;;
    esac
    if grep -nEI 'pwsh|powershell|\.ps1' "$f" >/dev/null 2>&1; then
      fail_item "$f: PowerShell references are banned in Bash."
    fi
  done <<< "$STAGED"
}

check_encoding() {
  local f
  while IFS= read -r f; do
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    if head -c 3 "$f" | od -An -tx1 | grep -q 'ef bb bf'; then
      fail_item "$f: UTF-8 byte-order mark is banned."
    fi
    if LC_ALL=C grep -qU $'\r' "$f" 2>/dev/null; then
      fail_item "$f: CRLF line endings are banned."
    fi
  done <<< "$STAGED"
}

check_geometry() {
  local f lines at
  while IFS= read -r f; do
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    case "$f" in *.md) continue ;; esac
    is_code "$f" || continue
    lines="$(wc -l < "$f" | tr -d ' ')"
    if [ "$lines" -gt 400 ]; then
      fail_item "$f: $lines lines; limit is 400."
    fi
    at="$(awk 'length > 80 { print FNR; exit }' "$f")"
    if [ -n "$at" ]; then
      fail_item "$f:$at: line is longer than 80 characters."
    fi
  done <<< "$STAGED"
}

check_shell_functions() {
  local f out close start
  while IFS= read -r f; do
    case "$f" in *.sh) ;; *) continue ;; esac
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    out="$(awk '
      /^[A-Za-z_][A-Za-z0-9_]*\(\)[[:space:]]*\{/ { start=NR; next }
      start && /^\}/ { if (NR-start+1 > 60) print FNR ":" start; start=0 }
    ' "$f")"
    while IFS=: read -r close start; do
      [ -n "$close" ] || continue
      fail_item "$f:$start: function is longer than 60 lines."
    done <<< "$out"
  done <<< "$STAGED"
}

check_go_functions() {
  local f out close start
  while IFS= read -r f; do
    case "$f" in *.go) ;; *) continue ;; esac
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    out="$(awk '
      /^func[[:space:]]/ { start=NR; next }
      start && /^\}/ { if (NR-start+1 > 60) print FNR ":" start; start=0 }
    ' "$f")"
    while IFS=: read -r close start; do
      [ -n "$close" ] || continue
      fail_item "$f:$start: function is longer than 60 lines."
    done <<< "$out"
  done <<< "$STAGED"
}

check_cache() {
  local cache="$ROOT/.cache" kb limit
  if [ ! -d "$cache" ]; then
    note "No .cache folder; skipping the cache check."
    return
  fi
  find "$cache" -type f -mtime +7 -delete 2>/dev/null || true
  kb="$(du -sk "$cache" | awk '{print $1}')"
  limit="${LM_CACHE_LIMIT_KB:-2097152}"
  if [ "$kb" -gt "$limit" ]; then
    fail_item ".cache is ${kb} KB; limit is ${limit} KB."
  fi
}

check_secrets() {
  local f hit pattern
  pattern='BEGIN [A-Z ]*PRIVATE KEY|AKIA[0-9A-Z]{16}'
  pattern="${pattern}|ghp_[A-Za-z0-9]{36}|xox[baprs]-|sk-[A-Za-z0-9]{20,}"
  while IFS= read -r f; do
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    case "$f" in scripts/gate.sh|scripts/tests/*) continue ;; esac
    hit="$(grep -nEI "$pattern" "$f" 2>/dev/null |
      cut -d: -f1 | sed -n '1p')"
    if [ -n "$hit" ]; then
      fail_item "$f:$hit: possible secret."
    fi
    hit="$(grep -nIF -- 'C:\Users\' "$f" 2>/dev/null |
      cut -d: -f1 | sed -n '1p')"
    if [ -n "$hit" ]; then
      fail_item "$f:$hit: machine user path."
    fi
  done <<< "$STAGED"
}

check_denylist() {
  local deny="${LM_DENYLIST:-../leviathan-meanders-vault/policy/denylist.txt}"
  if [ ! -f "$deny" ]; then
    note "No private deny-list; skipping the domain check."
    return
  fi
  local needle f
  while IFS= read -r needle; do
    [ -n "$needle" ] || continue
    while IFS= read -r f; do
      is_binary "$f" && continue
      [ -f "$f" ] || continue
      if grep -qIF -- "$needle" "$f" 2>/dev/null; then
        fail_item "$f: private deny-list match."
      fi
    done <<< "$STAGED"
  done < "$deny"
}

check_license() {
  local f
  while IFS= read -r f; do
    case "$f" in
      *.go|*.cpp|*.h|*.hpp|*.cu|*.cuh|*.ts|*.sh) ;;
      *) continue ;;
    esac
    is_binary "$f" && continue
    [ -f "$f" ] || continue
    if ! head -5 "$f" | grep -q 'SPDX-License-Identifier: Apache-2.0'; then
      fail_item "$f: missing Apache-2.0 SPDX header."
    fi
  done <<< "$ADDED"
}

check_specs() {
  local f n
  while IFS= read -r f; do
    case "$f" in specs/*.md) ;; *) continue ;; esac
    [ -f "$f" ] || continue
    for n in 1 2 3 4 5 6 7 8 9; do
      if ! grep -qE "^## ${n}\." "$f"; then
        fail_item "$f: missing section ${n}."
      fi
    done
    grep -qi '^## 4\. Test cases' "$f" ||
      fail_item "$f: missing test cases."
    grep -qi '^## 5\. Edge cases' "$f" ||
      fail_item "$f: missing edge cases."
    grep -qi '^## 6\. BDD' "$f" ||
      fail_item "$f: missing BDD scenarios."
    grep -qi '^## 7\. Clean-room' "$f" ||
      fail_item "$f: missing clean-room notes."
    if ! awk '/^## 9\. Open questions/{flag=1;next} flag' "$f" |
      grep -q 'None\.'; then
      fail_item "$f: open questions must say None."
    fi
  done <<< "$STAGED"
}

check_receipt() {
  if [ "${LM_REQUIRE_RECEIPT:-0}" != "1" ]; then
    note "Review receipt check is off until the receipt helper lands."
    return
  fi
  local base="../leviathan-meanders-vault/policy/receipts"
  local receipt="${LM_RECEIPT_FILE:-$base/current.receipt}"
  if [ ! -f "$receipt" ]; then
    fail_item "Review receipt is missing."
    return
  fi
  local tree skill
  tree="$(git write-tree)"
  if ! grep -q "^tree_sha256=${tree}$" "$receipt"; then
    fail_item "Review receipt is stale."
  fi
  for skill in google-standards strict-language-rules \
    strict-modular-monolith misra-safety-rules google-benchmark \
    ultra-low-latency code-review architecture-review performance-review \
    security-review maintainability-review clean-room-ip-review \
    spec-compliance-review adversarial-review resilience-fault-review \
    defect-hunting-review race-conditions-review regression-review; do
    if ! grep -q "^skill=${skill}|.*|PASS|" "$receipt"; then
      fail_item "Review receipt is missing PASS for ${skill}."
    fi
  done
  local key="${LM_GATE_KEY:-../leviathan-meanders-vault/policy/gate.key}"
  if [ ! -f "$key" ]; then
    fail_item "Gate key is missing."
    return
  fi
  local sig expected body
  sig="$(grep '^hmac=' "$receipt" | cut -d= -f2- | sed -n '1p')"
  body="$(grep -v '^hmac=' "$receipt")"
  expected="$(printf '%s' "$body" |
    openssl dgst -sha256 -hmac "$(cat "$key")" -hex 2>/dev/null |
    sed 's/^.* //')"
  if [ -z "$sig" ] || [ "$sig" != "$expected" ]; then
    fail_item "Review receipt signature is invalid."
  fi
}

main() {
  note "Leviathan Meanders commit gate"
  check_names
  check_php
  check_shell_content
  check_encoding
  check_geometry
  check_shell_functions
  check_go_functions
  check_cache
  check_secrets
  check_denylist
  check_license
  check_specs
  check_receipt
  if [ "$FAIL" -eq 1 ]; then
    note "Gate failed. Fix the items above."
    exit 1
  fi
  note "Gate passed."
}

main "$@"
