#!/usr/bin/env bash
set -euo pipefail
native=$(realpath "$1")
while ! grep -Eq '[[:space:]]preorder[[:space:]](PASS|FAILED)' raw/screen-status.log; do sleep 4; done
for v in scratch scandirect; do
 printf '%s %s START\n' "$(date -u +%H:%M:%S)" "$v" | tee -a raw/screen-status.log
 if bash code/run.sh "$native" compile "$v" && bash code/run.sh "$native" exact "$v" && bash code/run.sh "$native" screen "$v"; then
  python3 code/summarize.py "$v" > "raw/metrics-$v.tsv"
  printf '%s %s PASS\n' "$(date -u +%H:%M:%S)" "$v" | tee -a raw/screen-status.log
 else
  printf '%s %s FAILED\n' "$(date -u +%H:%M:%S)" "$v" | tee -a raw/screen-status.log
 fi
done
