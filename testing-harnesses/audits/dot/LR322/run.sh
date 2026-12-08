#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"
test -x lr321/lr321.test
for f in lr322/*/corp.tsv;do
 d="$(dirname "$f")"; n="$(basename "$d")"
 LR321_INPUT="$r/$d" GOMAXPROCS=1 lr321/lr321.test -test.v -test.run '^TestLR321BoundedNativeComponents$' -test.count=2 >"lr322/$n.log" 2>&1
done
