#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1587-study";D="$W/fixture-tmp-1587-final/src";B=/tmp/zs-runtime1587/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1587 TMPDIR=/tmp/zs-runtime1587
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=candidate ZEROS3_1560_ARM=class-budget GOGC=90 "$B" -test.run '^TestBacklogNativeMixed1579$|^TestBacklogNativeCompiled1555Graph$|^TestBacklogKinDensityGraph1565$|^TestBacklogCompiledHistory1560$|^TestBacklogCompiledHintCache1555$|^TestBacklogCompiledClass1587$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
