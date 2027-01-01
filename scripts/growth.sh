#!/usr/bin/env bash
# Run on the demo host. GitHub traffic requires repository push access.
set -euo pipefail
repo=repos/021flow/arcreactor-core
date -u
gh api "$repo" --jq '{stargazers_count,forks_count}'
echo "GitHub traffic (last 14 days)"
for metric in views clones; do
  printf '%s ' "$metric"
  gh api "$repo/traffic/$metric" --jq '{count,uniques}'
done
gh api "$repo/traffic/popular/referrers" --jq '.[] | [.referrer,.count,.uniques] | @tsv'
echo "Demo events by source (includes tests and repeats)"
journalctl --user -u arc-core-demo --since "${1:-14 days ago}" -o cat |
  awk '/ arc_event / {print $(NF-1),$NF}' | sort | uniq -c | sort -rn
