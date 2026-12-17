#!/usr/bin/env bash

# List the local packages affected by the changes between a base ref and HEAD.
#
# Usage: tools/ci-test-changed-only.sh [base-ref] >> "$GITHUB_ENV"

set -euo pipefail

changed_files() {
  if $CI; then
    gh pr view "$GH_PR_NUMBER" --json files --jq '.files.[].path'
  else
    git diff --name-only main HEAD --
  fi
}

changed_packages() {
  changed_files |
    grep '.go$' |
    while read -r file; do echo "./$(dirname "$file")/..."; done |
    sort |
    uniq |
    tr '\n' ' '
}

changed="$(changed_packages)"
if [[ -n "$changed" ]]; then
  # Always test the hcloud package.
  echo TEST_PATHS="./hcloud/... $changed"
fi
