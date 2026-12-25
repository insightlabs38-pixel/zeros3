#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packcodec1541-study";D="$W/fixture-tmp-1541/src";B=/tmp/zs-runtime1541/testbin
export ZEROS3_1541_GOROOT="$(dirname "$G")" ZEROS3_1541_ARM64=/tmp/zs-runtime1511/arm64-local PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1541 TMPDIR=/tmp/zs-runtime1541
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogPackCodec1541$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
