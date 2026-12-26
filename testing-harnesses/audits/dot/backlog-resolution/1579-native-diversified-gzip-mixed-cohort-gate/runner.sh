#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1579-study";D="$W/fixture-tmp-1579-final/src";S="$W/fixture-tmp-1579-stock/src";B=/tmp/zs-runtime1579/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1579 TMPDIR=/tmp/zs-runtime1579
set +e
cd "$S";go test -c -o "$B" *.go > "$Q/stock-build.txt" 2>&1;r=$?;echo "$r" > "$Q/stock-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=stock GOGC=90 "$B" -test.run '^TestBacklogNativeMixed1579$' -test.v -test.timeout=15m > "$Q/stock.txt" 2>&1;r=$?;echo "$r" > "$Q/stock.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
cd "$D";go test -c -o "$B" *.go > "$Q/candidate-build.txt" 2>&1;r=$?;echo "$r" > "$Q/candidate-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=candidate ZEROS3_1560_ARM=gated GOGC=90 "$B" -test.run '^TestBacklogNativeMixed1579$|^TestBacklogNativeCompiled1555Graph$|^TestBacklogKinDensityGraph1565$|^TestBacklogCompiledHistory1560$|^TestBacklogCompiledHintCache1555$' -test.v -test.timeout=20m > "$Q/candidate.txt" 2>&1;r=$?;echo "$r" > "$Q/candidate.exit";rm -f "$B";exit "$r"
