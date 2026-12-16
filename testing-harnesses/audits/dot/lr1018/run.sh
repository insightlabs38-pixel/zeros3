#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat lr1012/run.exit)" = 0
exec 9>native-stage-0329.lock; flock -w 7200 9
test ! -f lr1018/run.exit || exit 0
sha256sum -c lr1012/observations.sha256
python3 lr1012/trace.py lr1018/reader.json >lr1018/observations.jsonl.tmp
test "$(wc -l <lr1018/observations.jsonl.tmp)" = 36
mv lr1018/observations.jsonl.tmp lr1018/observations.jsonl
python3 lr1018/compare.py lr1012/observations.jsonl lr1018/observations.jsonl >lr1018/compared.jsonl.tmp
test "$(wc -l <lr1018/compared.jsonl.tmp)" = 36
mv lr1018/compared.jsonl.tmp lr1018/compared.jsonl
sha256sum lr1018/{observations,compared}.jsonl >lr1018/observations.sha256
printf '0\n' >lr1018/run.exit
