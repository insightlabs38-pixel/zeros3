#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock; flock -w 7200 9
test -f lr1012/run.exit && exit 0
python3 ma4204/make-fixtures.py >/dev/null
python3 lr1012/trace.py > lr1012/observations.jsonl.tmp
test "$(wc -l <lr1012/observations.jsonl.tmp)" = 12
mv lr1012/observations.jsonl.tmp lr1012/observations.jsonl
sha256sum lr1012/observations.jsonl > lr1012/observations.sha256
printf '0\n' >lr1012/run.exit
