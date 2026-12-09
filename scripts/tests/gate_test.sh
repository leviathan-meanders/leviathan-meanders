#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Fixture tests for the commit gate. No network and no real data.
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
GATE="$(cd "$HERE/../.." && pwd)/scripts/gate.sh"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
PASS=0
FAILED=0

new_repo() {
  local name="$1"
  local d="$TMP/$name"
  rm -rf "$d"
  mkdir -p "$d/scripts" "$d/.cache"
  cp "$GATE" "$d/scripts/gate.sh"
  git -C "$d" init -q
  git -C "$d" config user.email test@example.com
  git -C "$d" config user.name test
  git -C "$d" config core.autocrlf false
  printf '%s\n' "$d"
}

write() {
  local d="$1" f="$2"
  mkdir -p "$(dirname "$d/$f")"
  cat > "$d/$f"
  git -C "$d" add "$f"
}

run_gate() {
  local d="$1"
  shift
  ( cd "$d" && env "$@" bash scripts/gate.sh >/dev/null 2>&1 )
}

expect() {
  local name="$1" want="$2" got="$3"
  if [ "$want" -eq "$got" ]; then
    PASS=$((PASS + 1))
    printf 'PASS %s\n' "$name"
  else
    FAILED=$((FAILED + 1))
    printf 'FAIL %s (wanted %s, got %s)\n' "$name" "$want" "$got"
  fi
}

go_file() {
  printf '// SPDX-License-Identifier: Apache-2.0\n'
  printf 'package main\n'
  printf 'func main() {}\n'
}

spec_file() {
  cat <<'EOF'
# Test spec

## 1. Context
x
## 2. Goals and non-goals
x
## 3. Design
x
## 4. Test cases
x
## 5. Edge cases
x
## 6. BDD scenarios
x
## 7. Clean-room implementation notes
x
## 8. Requirement trace
x
## 9. Open questions
None.
EOF
}

t_clean() {
  local d
  d="$(new_repo clean)"
  go_file | write "$d" main.go
  run_gate "$d"
  expect "clean go file" 0 $?
}

t_ps1() {
  local d
  d="$(new_repo ps1)"
  printf 'Write-Host hi\n' | write "$d" bad.ps1
  run_gate "$d"
  expect "powershell file" 1 $?
}

t_py() {
  local d
  d="$(new_repo py)"
  printf 'print(1)\n' | write "$d" bad.py
  run_gate "$d"
  expect "python file" 1 $?
}

t_java() {
  local d
  d="$(new_repo java)"
  printf 'class A {}\n' | write "$d" A.java
  run_gate "$d"
  expect "java file" 1 $?
}

t_php_out() {
  local d
  d="$(new_repo phpout)"
  printf '<?php\n' | write "$d" bad.php
  run_gate "$d"
  expect "php outside plugin" 1 $?
}

t_php_in() {
  local d
  d="$(new_repo phpin)"
  printf '<?php\n' | write "$d" wp-plugin/ok.php
  run_gate "$d"
  expect "php inside plugin" 0 $?
}

t_crlf() {
  local d
  d="$(new_repo crlf)"
  printf '// SPDX-License-Identifier: Apache-2.0\r\n' |
    write "$d" main.go
  run_gate "$d"
  expect "crlf line endings" 1 $?
}

t_bom() {
  local d
  d="$(new_repo bom)"
  printf '\xef\xbb\xbf// SPDX-License-Identifier: Apache-2.0\n' |
    write "$d" main.go
  run_gate "$d"
  expect "byte-order mark" 1 $?
}

t_long() {
  local d i
  d="$(new_repo long)"
  {
    printf '// SPDX-License-Identifier: Apache-2.0\n'
    for i in $(seq 1 401); do printf '// %s\n' "$i"; done
  } | write "$d" main.go
  run_gate "$d"
  expect "file over 400 lines" 1 $?
}

t_wide() {
  local d
  d="$(new_repo wide)"
  {
    printf '// SPDX-License-Identifier: Apache-2.0\n'
    printf 'package main\n'
    printf '// %s\n' "$(printf 'x%.0s' {1..81})"
  } | write "$d" main.go
  run_gate "$d"
  expect "line over 80 characters" 1 $?
}

t_doc() {
  local d i
  d="$(new_repo doc)"
  {
    for i in $(seq 1 500); do printf 'line %s\n' "$i"; done
  } | write "$d" docs/long.md
  run_gate "$d"
  expect "long markdown is allowed" 0 $?
}

t_secret() {
  local d
  d="$(new_repo secret)"
  {
    printf '// SPDX-License-Identifier: Apache-2.0\n'
    printf 'package main\n'
    printf 'const k = "AKIA1234567890ABCDEF"\n'
  } | write "$d" main.go
  run_gate "$d"
  expect "secret is blocked" 1 $?
}

t_no_header() {
  local d
  d="$(new_repo noheader)"
  printf 'package main\n' | write "$d" main.go
  run_gate "$d"
  expect "missing apache header" 1 $?
}

t_spec_ok() {
  local d
  d="$(new_repo specok)"
  spec_file | write "$d" specs/01-test.md
  run_gate "$d"
  expect "complete spec" 0 $?
}

t_spec_bad() {
  local d
  d="$(new_repo specbad)"
  spec_file | sed '/^## 6\. BDD scenarios$/d' |
    write "$d" specs/01-test.md
  run_gate "$d"
  expect "spec without bdd" 1 $?
}

t_cache() {
  local d
  d="$(new_repo cache)"
  go_file | write "$d" main.go
  head -c 8192 /dev/zero > "$d/.cache/big"
  run_gate "$d" LM_CACHE_LIMIT_KB=1
  expect "cache over limit" 1 $?
}

t_receipt() {
  local d
  d="$(new_repo receipt)"
  go_file | write "$d" main.go
  run_gate "$d" LM_REQUIRE_RECEIPT=1
  expect "missing review receipt" 1 $?
}

t_clean
t_ps1
t_py
t_java
t_php_out
t_php_in
t_crlf
t_bom
t_long
t_wide
t_doc
t_secret
t_no_header
t_spec_ok
t_spec_bad
t_cache
t_receipt

printf 'passed=%s failed=%s\n' "$PASS" "$FAILED"
[ "$FAILED" -eq 0 ]
