#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"
test "$(cat lr324/run.exit)" = 0
for corpus in curl-changed curl-broad nginx-broad;do
 # Deep is frozen for this new denominator comparison. Report strong in LR324.
 d="$corpus-deep"
 python3 lr325/from_native.py "lr324/$d" "lr325/$d"
 LR321_INPUT="$r/lr325/$d" GOMAXPROCS=1 lr321/lr321.test -test.v -test.run '^TestLR321BoundedNativeComponents$' -test.count=2 >"lr325/$d.log" 2>&1
done
