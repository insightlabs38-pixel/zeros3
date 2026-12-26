#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1575-study";D="$W/fixture-tmp-1575/src";B=/tmp/zs-runtime1575/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1575 TMPDIR=/tmp/zs-runtime1575
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZipSingleton1570$' -test.v -test.timeout=15m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
