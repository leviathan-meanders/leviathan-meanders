#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Open or update one ci-failure issue per failed heavy job (spec 00
# §3.9.1, §3.9.3). It runs only in the heavy workflow's report job on
# GitHub, never on a developer PC.
set -euo pipefail

if [ "${GITHUB_ACTIONS:-}" != "true" ]; then
  echo "HEAVY FAIL: this script runs only on GitHub Actions." >&2
  exit 2
fi
for v in RESULTS GITHUB_SHA GITHUB_SERVER_URL GITHUB_REPOSITORY \
  GITHUB_RUN_ID; do
  if [ -z "${!v:-}" ]; then
    echo "HEAVY FAIL: $v is not set." >&2
    exit 2
  fi
done
repo="$GITHUB_REPOSITORY"
run_url="$GITHUB_SERVER_URL/$repo/actions/runs/$GITHUB_RUN_ID"

# mutation_line sums up every mutation report the heavy job uploaded.
# Each report is named after its package folder.
mutation_line() {
  local f eff cov out=""
  for f in reports/*.json; do
    [ -f "$f" ] || continue
    eff=$(grep -o '"test_efficacy":[[:space:]]*[0-9.]*' "$f" |
      head -1 | sed 's/.*:[[:space:]]*//') || eff=""
    cov=$(grep -o '"mutations_coverage":[[:space:]]*[0-9.]*' "$f" |
      head -1 | sed 's/.*:[[:space:]]*//') || cov=""
    out="$out $(basename "$f" .json): efficacy ${eff:-unknown}%,"
    out="$out mutant coverage ${cov:-unknown}%;"
  done
  printf '%s' "${out:- none}"
}

# report_job opens, reopens, or comments on the issue for one job. It
# is called from an || list, where Bash ignores set -e, so every gh
# call returns 1 on failure by hand.
report_job() {
  local job="$1" state="$2" title body nums num view st labels scope files
  title="[CI] Heavy job failed: $job"
  scope="${MODE:-unknown} (${REASON:-unknown})"
  files="${FILES:-none listed}"
  if [ -z "${MODE:-}" ]; then
    scope="unknown (the scope job failed; read its log)"
    files="not listed (the scope job failed; read its log)"
  fi
  body=$(printf '%s\n' \
    "The heavy job \`$job\` failed or was cancelled." "" \
    "- Commit: \`$GITHUB_SHA\`" "- Run: $run_url" \
    "- Scope: $scope" "- Changed files: $files" \
    "- Fix: push a fix to \`main\` with \`Fixes #N\` and a regression" \
    "  test (when it changes more than documentation); that commit" \
    "  closes this issue, and a later failing run reopens it. A" \
    "  cancelled job needs a re-run." \
    "- Mutation reports:$(mutation_line)")
  nums=$(gh issue list --repo "$repo" --state all --limit 1000 \
    --label ci-failure --json number,title \
    --jq ".[] | select(.title == \"$title\") | .number") || return 1
  if [ "$(printf '%s\n' "$nums" | grep -c .)" -gt 1 ]; then
    echo "More than one issue is titled $title." >&2
    return 1
  fi
  num="$nums"
  if [ -z "$num" ]; then
    gh issue create --repo "$repo" --title "$title" --body "$body" \
      --label ci-failure,heavy,severity:high || return 1
    return 0
  fi
  view=$(gh issue view "$num" --repo "$repo" --json state,labels \
    --jq '"\(.state) \([.labels[].name | ascii_downcase] | join(","))"') \
    || return 1
  st="${view%% *}"
  labels="${view#* }"
  if [ "$st" != "OPEN" ]; then
    gh issue reopen "$num" --repo "$repo" || return 1
  fi
  gh issue comment "$num" --repo "$repo" --body "$body" || return 1
  # A new failure means the issue is no longer held for the owner.
  # A cancel is never re-counted (E-97), so it keeps the label.
  if [ "$state" = "failure" ]; then
    case ",${labels,,}," in
      *,held-for-owner,*)
        gh issue edit "$num" --repo "$repo" \
          --remove-label held-for-owner >/dev/null || return 1 ;;
    esac
  fi
}

for label in ci-failure heavy severity:high held-for-owner; do
  gh label create "$label" --repo "$repo" --force >/dev/null 2>&1 ||
    true
done
# RESULTS holds "job=result" words, one per check job, set by the
# workflow from its own job names.
read -ra pairs <<< "$RESULTS"
status=0
for pair in "${pairs[@]}"; do
  case "$pair" in
    *=*) ;;
    *) echo "Odd result skipped." >&2; status=1; continue ;;
  esac
  job="${pair%%=*}"
  case "$job" in
    "" | *[!a-z0-9_-]*)
      echo "Odd job name skipped." >&2
      status=1
      continue ;;
  esac
  case "${pair#*=}" in
    failure | cancelled) report_job "$job" "${pair#*=}" || status=1 ;;
  esac
done
exit "$status"
