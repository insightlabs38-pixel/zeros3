#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/oci1596-study";D="$W/fixture-tmp-1596-final/src";B=/tmp/zs-runtime1596/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1596 TMPDIR=/tmp/zs-runtime1596 ZEROS3_1596_FIXTURES="$W/oci1596-fixtures"
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogOCIZstd1596$|^TestBacklogOCIZstdBounds1596$' -test.v -test.timeout=15m > "$Q/normal.txt" 2>&1;r=$?;echo "$r" > "$Q/normal.exit";rm -f "$B";exit "$r"
