#!/bin/bash
# Resume only missing phases. The acquisition journal hashes every reused object.
set -euo pipefail
cd "$(dirname "$0")/.."
test ! -f ma3148/run.exit || { test "$(cat ma3148/run.exit)" = 0; exit; }
test "$(cat ma3123/run.exit)" = 0
expected=f116e8feb7e5f94ae39034b7d017d6f2b774aee7
test "$(git hash-object ma3121/upstream/zeros3.go)" = "$expected"
if [[ ! -s ma3148/raw/manifest.tsv ]]; then
 (
  flock -w 7200 9
  if [[ ! -s ma3148/raw/manifest.tsv ]]; then
   python3 ma3148/acquire.py
  fi
 ) 9>native-stage-0329.lock
fi
exec bash ma3148/run.sh
