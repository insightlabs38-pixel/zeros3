#!/bin/bash
if [ -e "$1/PAUSED_BY_USER" ]; then echo "Paused by user before native start"; exit 0; fi
set -eu
W="$1";G="$2";Q="$W/zeroextract1503-study";D="$W/fixture-tmp-1503/src";B=/tmp/zs-runtime1503/testbin
export ZEROS3_1503_GOROOT="$(dirname "$G")" ZEROS3_DF191_SOURCE=/tmp/zs-base191/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1503 TMPDIR=/tmp/zs-runtime1503
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZeroExtract1503$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
