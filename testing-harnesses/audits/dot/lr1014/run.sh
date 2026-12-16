#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr1014/run.exit || exit 0
python3 ma4196/acquire.py >/dev/null
python3 ma4204/make-fixtures.py >/dev/null
python3 lr1014/screen.py >lr1014/model.jsonl.tmp
test "$(wc -l <lr1014/model.jsonl.tmp)" = 229
mv lr1014/model.jsonl.tmp lr1014/model.jsonl
sha256sum lr1014/model.jsonl >lr1014/model.sha256
printf '0\n' >lr1014/run.exit
