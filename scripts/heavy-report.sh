#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Open or update one ci-failure issue per failed job (spec 00 §3.9.1,
# §3.9.3, REQ-00-158). KIND names the workflow: heavy (the default)
# or push (push-checks.yml, which runs ci.yml and security.yml), so a
# failed push check also opens an issue and freezes main. It runs
# only in a workflow's report job on GitHub, never on a developer PC.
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
kind="${KIND:-heavy}"
case "$kind" in
  heavy) kname=Heavy ;;
  push) kname=Push ;;
  *) echo "HEAVY FAIL: KIND must be heavy or push." >&2
    exit 2 ;;
esac
sha="$GITHUB_SHA"
run_url="$GITHUB_SERVER_URL/$repo/actions/runs/$GITHUB_RUN_ID"

# mutation_line sums up every mutation report the mutation shards
# uploaded. Each report is named after its shard and package folder.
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

# is_hex_sha returns 0 when $1 is a 40- or 64-char hex commit SHA.
is_hex_sha() {
  local s="${1:-}"
  case "$s" in
    "" | *[!0-9a-fA-F]*) return 1 ;;
  esac
  [ "${#s}" -eq 40 ] || [ "${#s}" -eq 64 ]
}

# ggit runs git with the commit graph and replace refs ignored, so
# neither can rewrite the history that the ancestry check reads.
ggit() {
  GIT_NO_REPLACE_OBJECTS=1 git -c core.commitGraph=false "$@"
}

# last_close_sha reads the close events of issue $1 and sets CLOSE_SHA
# to the commit of the last close ("" for none, or a hand close).
# Returns 1 when the events cannot be read or a line is malformed.
last_close_sha() {
  local jq_q out
  CLOSE_SHA=""
  # gh refuses --slurp with --jq, so each page prints one "c:<sha>"
  # line per close; the prefix keeps a commit-less close visible.
  jq_q='.[] | select(.event == "closed") | "c:" + (.commit_id // "")'
  out=$(gh api --paginate \
    "repos/$repo/issues/$1/events?per_page=100" --jq "$jq_q") ||
    return 1
  [ -n "$out" ] || return 0
  # grep reads all input (no -q), so pipefail sees no SIGPIPE.
  if printf '%s\n' "$out" | grep -v '^c:' >/dev/null; then return 1; fi
  CLOSE_SHA="${out##*$'\n'}"
  CLOSE_SHA="${CLOSE_SHA#c:}"
}

# full_history returns 1 unless this is a git repo with no shallow or
# grafted history.
full_history() {
  local git_dir
  git_dir=$(ggit rev-parse --git-dir 2>/dev/null) || return 1
  if [ -e "$git_dir/shallow" ] || [ -e "$git_dir/info/grafts" ]; then
    echo "HEAVY FAIL: shallow or grafted git history." >&2
    return 1
  fi
}

# have_commit makes commit $1 present: it fetches main, then the commit
# by name. Returns 1 when it is still missing.
have_commit() {
  ggit cat-file -e "$1^{commit}" 2>/dev/null && return 0
  ggit fetch -q --no-tags origin main 2>/dev/null || true
  ggit cat-file -e "$1^{commit}" 2>/dev/null && return 0
  if ggit fetch -q --no-tags origin "$1" 2>/dev/null &&
    ggit cat-file -e "$1^{commit}" 2>/dev/null; then
    return 0
  fi
  echo "HEAVY FAIL: closing commit $1 not found on origin." >&2
  return 1
}

# should_reopen checks whether the closing commit of $1 is an ancestor
# of the reported commit. Returns 0 to reopen, 10 for a stale run, 1 on error.
# No close event, or a close with no commit, reopens (E-33).
should_reopen() {
  local close_sha head_sha rc=0
  STALE_CLOSE=""
  last_close_sha "$1" || return 1
  [ -n "$CLOSE_SHA" ] || return 0
  is_hex_sha "$CLOSE_SHA" || return 1
  is_hex_sha "$sha" || return 1
  close_sha="${CLOSE_SHA,,}"
  head_sha="${sha,,}"
  full_history || return 1
  ggit cat-file -e "$head_sha^{commit}" 2>/dev/null || return 1
  have_commit "$close_sha" || return 1
  ggit merge-base --is-ancestor "$close_sha" "$head_sha" \
    2>/dev/null || rc=$?
  case "$rc" in
    0) return 0 ;;
    1) STALE_CLOSE="$close_sha"; return 10 ;;
  esac
  return 1
}

# report_body builds the markdown body for one heavy-job issue.
report_body() {
  local job="$1" scope="$2" files="$3"
  printf '%s\n' \
    "The $kind job \`$job\` failed or was cancelled." "" \
    "- Commit: \`$sha\`" "- Run: $run_url" \
    "- Scope: $scope" "- Changed files: $files" \
    "- Fix: push a fix to \`main\` with \`Fixes #N\` and a regression" \
    "  test (when it changes more than documentation); that commit" \
    "  closes this issue, and a later failing run reopens it. A" \
    "  cancelled job needs a re-run." \
    "- Mutation reports:$(mutation_line)"
}

# create_issue_dedup creates one issue and resolves a concurrent
# create race by keeping the lowest issue number. When this run lost
# the race, it closes its duplicate, removes ci-failure so later runs
# see one issue, and sets DEDUP_NUM to the winner.
create_issue_dedup() {
  local title="$1" body="$2" url created after n lowest=""
  DEDUP_NUM=""
  url=$(gh issue create --repo "$repo" --title "$title" --body "$body" \
    --label "ci-failure,$kind,severity:high") || return 1
  url="${url//$'\r'/}"
  url=$(printf '%s\n' "$url" |
    awk 'NF { last = $0 } END { print last }') || return 1
  url="${url%/}"
  created="${url##*/}"
  case "$created" in
    "" | *[!0-9]*) return 0 ;;
  esac
  after=$(gh issue list --repo "$repo" --state all --limit 1000 \
    --label ci-failure --json number,title \
    --jq ".[] | select(.title == \"$title\") | .number") || return 1
  while IFS= read -r n; do
    n="${n%$'\r'}"
    case "$n" in
      "" | *[!0-9]*) continue ;;
    esac
    if [ -z "$lowest" ] || [ "$n" -lt "$lowest" ]; then
      lowest="$n"
    fi
  done <<< "$after"
  if [ -n "$lowest" ] && [ "$lowest" -lt "$created" ]; then
    gh issue close "$created" --repo "$repo" \
      --comment "Duplicate of #$lowest (created concurrently)." ||
      return 1
    gh issue edit "$created" --repo "$repo" \
      --remove-label ci-failure >/dev/null || return 1
    DEDUP_NUM="$lowest"
  fi
}

# report_job opens, reopens, or comments on the issue for one job. It
# is called from an || list, where Bash ignores set -e, so every gh
# call returns 1 on failure by hand.
report_job() {
  local job="$1" state="$2" title body nums num view st labels
  local scope files stale=0 reopen_rc=0
  title="[CI] $kname job failed: $job"
  scope="${MODE:-unknown} (${REASON:-unknown})"
  files="${FILES:-none listed}"
  # Push checks have no scope job: they test the pushed commit.
  if [ "$kind" = "push" ]; then
    scope="push to main"
    files="see the run"
  elif [ -z "${MODE:-}" ]; then
    scope="unknown (the scope job failed; read its log)"
    files="not listed (the scope job failed; read its log)"
  fi
  body=$(report_body "$job" "$scope" "$files") || return 1
  nums=$(gh issue list --repo "$repo" --state all --limit 1000 \
    --label ci-failure --json number,title \
    --jq ".[] | select(.title == \"$title\") | .number") || return 1
  if [ "$(printf '%s\n' "$nums" | grep -c .)" -gt 1 ]; then
    echo "More than one issue is titled $title." >&2; return 1
  fi
  num="$nums"
  if [ -z "$num" ]; then
    create_issue_dedup "$title" "$body" || return 1
    [ -n "$DEDUP_NUM" ] || return 0
    num="$DEDUP_NUM"
  fi
  view=$(gh issue view "$num" --repo "$repo" --json state,labels \
    --jq '"\(.state) \([.labels[].name | ascii_downcase] | join(","))"') \
    || return 1
  st="${view%% *}"; labels="${view#* }"
  if [ "$st" != "OPEN" ]; then
    should_reopen "$num" || reopen_rc=$?
    case "$reopen_rc" in
      0) gh issue reopen "$num" --repo "$repo" || return 1 ;;
      10) stale=1
        body="$body"$'\n'"- Note (E-88): issue stays closed"
        body="$body because \`$sha\` does not contain"
        body="$body closing commit \`$STALE_CLOSE\`." ;;
      *) return 1 ;;
    esac
  fi
  gh issue comment "$num" --repo "$repo" --body "$body" || return 1
  # Cancel (E-97) and stale runs (E-88) keep held-for-owner.
  if [ "$state" = "failure" ] && [ "$stale" -eq 0 ]; then
    case ",${labels,,}," in
      *,held-for-owner,*) gh issue edit "$num" --repo "$repo" \
        --remove-label held-for-owner >/dev/null || return 1 ;;
    esac
  fi
}

for label in ci-failure "$kind" severity:high held-for-owner; do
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
