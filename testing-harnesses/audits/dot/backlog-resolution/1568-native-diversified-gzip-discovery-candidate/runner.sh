#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1568-study";D="$W/fixture-tmp-1568-final/src";B=/tmp/zs-runtime1568/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1568 TMPDIR=/tmp/zs-runtime1568
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=candidate ZEROS3_1560_ARM=diverse GOGC=90 "$B" -test.run '^TestBacklogCompiledDiversified1568$|^TestBacklogKinDensityGraph1565$|^TestBacklogCompiledHistory1560$|^TestBacklogNativeCompiled1555Graph$|^TestBacklogCompiledHint1555$|^TestBacklogCompiledHintCache1555$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
