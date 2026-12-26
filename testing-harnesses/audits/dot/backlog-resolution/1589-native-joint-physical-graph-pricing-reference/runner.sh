#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/physical1589-study";B=/tmp/zs-runtime1589/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1589 TMPDIR=/tmp/zs-runtime1589
set +e
for arm in stock gated;do
 D="$W/fixture-tmp-1589-$arm/src";cd "$D";go test -c -o "$B" *.go > "$Q/$arm-build.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm-build.exit";[ "$r" = 0 ]||exit "$r"
 ZEROS3_1555_ARM="$arm" GOGC=90 "$B" -test.run '^TestBacklogNativeMixed1579$|^TestBacklogNativeCompiled1555Graph$|^TestBacklogKinDensityGraph1565$' -test.v -test.timeout=15m > "$Q/$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
done
