#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/table1602-study";D="$W/fixture-tmp-1602-final/src";B=/tmp/zs-runtime1602/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1602 TMPDIR=/tmp/zs-runtime1602 ZEROS3_1591_FIXTURES="$W/zip1591-fixtures" ZEROS3_1563_FIXTURES="$W/zip1563-fixtures" ZEROS3_1574_FIXTURES="$W/zip1574-fixtures"
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogOwnedTables1602$|^TestBacklogOwnedTableBounds1602$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
