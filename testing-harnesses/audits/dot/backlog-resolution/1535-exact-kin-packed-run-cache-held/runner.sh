#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1535-study";D="$W/fixture-tmp-1535/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1535 TMPDIR=/tmp/zs-runtime1535
cd "$D";set +e
go test -c -o /tmp/zs-runtime1535/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1535/panel -test.run '^TestBacklogKinPackedRunCache1535$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1535/panel;exit "$r"
