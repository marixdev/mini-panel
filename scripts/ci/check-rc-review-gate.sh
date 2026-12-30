#!/usr/bin/env bash
# Read-only gate for the isolated Alpine review host, NOT authorization to publish stable.
set -euo pipefail
test "${GITHUB_REF:?}" = refs/heads/test/alpine-compatibility
[[ "${GITHUB_SHA:?}" =~ ^[a-f0-9]{40}$ ]]
test "${GITHUB_REPOSITORY:?}" = marixdev/mini-panel
attempts="${1:-1}"
if ! [[ "$attempts" =~ ^[1-9][0-9]?$ ]] || ((attempts > 80)); then exit 2; fi
required=(
  'Release candidate packaging (no publication)'
  'Action protection security tests'
  'Upgrade v1.4.x and backup restore compatibility'
  'Booted low-memory VPS-equivalent VM tests'
  'SQLite managed recovery platform matrix'
  'Alpine panel OpenRC (experimental)'
  'Alpine compatibility (experimental)'
  'Alpine off-site backup and authenticated retention'
  'Fresh Alpine preview installation'
  'Nginx candidate package and module install'
  'Booted nginx package upgrade and rollback'
)
for ((i=1; i<=attempts; i++)); do
  runs="$(gh api -X GET "repos/$GITHUB_REPOSITORY/actions/runs" \
    -f head_sha="$GITHUB_SHA" -f branch=test/alpine-compatibility -F per_page=100)"
  missing=0
  failed=0
  package_run_id=
  for name in "${required[@]}"; do
    # A skipped/cancelled or stale run is not a passing gate. Prefer the
    # newest run for this commit; a newer rerun must also pass.
    run="$(jq -c --arg name "$name" --arg sha "$GITHUB_SHA" '
      [.workflow_runs[] | select(.name == $name and .head_sha == $sha and
        .head_branch == "test/alpine-compatibility" and
        (.event == "push" or .event == "workflow_dispatch"))]
      | sort_by(.id) | last // empty' <<<"$runs")"
    if [[ -z "$run" ]]; then
      echo "WAIT: $name (no exact-commit run)"
      missing=1
      continue
    fi
    id="$(jq -er '.id' <<<"$run")"
    status="$(jq -er '.status' <<<"$run")"
    conclusion="$(jq -r '.conclusion // ""' <<<"$run")"
    if [[ "$status" != completed ]]; then
      echo "WAIT: $name ($id: $status)"
      missing=1
    elif [[ "$conclusion" != success ]]; then
      echo "FAIL: $name ($id: $conclusion)" >&2
      failed=1
    else
      echo "PASS: $name ($id)"
      if [[ "$name" == "${required[0]}" ]]; then package_run_id="$id"; fi
    fi
  done
  if ((failed)); then exit 1; fi
  if ((!missing)); then
    [[ "$package_run_id" =~ ^[0-9]+$ ]]
    printf 'package_run_id=%s\n' "$package_run_id" >> "${GITHUB_OUTPUT:?}"
    echo "ALPINE_REVIEW_GATE_PASS $GITHUB_SHA"
    exit 0
  fi
  if ((i < attempts)); then sleep 60; fi
done
echo "Required review checks have not all passed on $GITHUB_SHA" >&2
exit 1
