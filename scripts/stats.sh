#!/usr/bin/env bash
set -euo pipefail
journalctl --user --unit arc-core-demo --since "${1:-7 days ago}" -o cat --no-pager |
awk 'NF>=3 && $(NF-2)=="arc_event" {print $(NF-1),$NF}' | sort | uniq -c | sort -nr
