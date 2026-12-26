#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1562-study";B=/tmp/zs-runtime1562/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1562 TMPDIR=/tmp/zs-runtime1562
set +e
for arm in stock candidate;do cd "$W/fixture-tmp-1562-$arm/src";go test -c -o "$B" *.go > "$Q/$arm-build.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm-build.exit";[ "$r" = 0 ]||exit "$r"
 ZEROS3_1562_ARM="$arm" GOGC=90 "$B" -test.run '^TestBacklogZipStoredBuild1562$' -test.v -test.timeout=15m > "$Q/$arm.txt" 2>&1;r=$?;echo "$r" > "$Q/$arm.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
done
