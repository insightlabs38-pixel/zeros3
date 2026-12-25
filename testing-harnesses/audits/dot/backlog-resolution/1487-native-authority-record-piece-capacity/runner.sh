#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/authrecord1487-study";D="$W/fixture-tmp-1487/src";B=/tmp/zs-runtime1487/testbin
export ZEROS3_DF191_SOURCE=/tmp/zs-base191/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1487 TMPDIR=/tmp/zs-runtime1487
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogAuthRecordNative1487$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
