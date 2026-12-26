#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1598-study";D="$W/fixture-tmp-1598-final/src";B=/tmp/zs-runtime1598/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1598 TMPDIR=/tmp/zs-runtime1598 ZEROS3_1574_FIXTURES="$W/zip1574-fixtures" ZEROS3_1567_FIXTURES="$W/zip1567-fixtures" ZEROS3_1591_FIXTURES="$W/zip1591-fixtures"
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZipCompact1598$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
