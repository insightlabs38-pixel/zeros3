#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1567-study";D="$W/fixture-tmp-1567/src";B=/tmp/zs-runtime1567/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1567 TMPDIR=/tmp/zs-runtime1567
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
 ZEROS3_1567_FIXTURES="$W/zip1567-fixtures" GOGC=90 "$B" -test.run '^TestBacklogZip64Parser1567$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
