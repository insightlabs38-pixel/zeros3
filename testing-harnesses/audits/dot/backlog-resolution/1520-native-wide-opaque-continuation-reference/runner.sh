#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/opaque1520-study";D="$W/fixture-tmp-1520/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1520 TMPDIR=/tmp/zs-runtime1520
cd "$D";set +e
go test -c -o /tmp/zs-runtime1520/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1520/panel -test.run '^TestBacklogOpaqueContinuation1520$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1520/panel;exit "$r"
