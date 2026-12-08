#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD"; test "$(cat lr325/run.exit)" = 0
for name in curl-changed curl-broad nginx-broad;do
 d="$name-deep"
 python3 lr326/build.py "lr325/$d" "lr326/$d"
 LR321_INPUT="$r/lr326/$d" GOMAXPROCS=1 lr321/lr321.test -test.v -test.run '^TestLR321BoundedNativeComponents$' -test.count=2 >"lr326/$d.log" 2>&1
done
