#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/codeframe1538-study";D="$W/fixture-tmp-1538/src"
export ZS1538_GOROOT="$(dirname "$G")" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1538 TMPDIR=/tmp/zs-runtime1538
cd "$D";set +e
go test -c -o /tmp/zs-runtime1538/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1538/panel -test.run '^TestBacklogCodeCarrier1538$' -test.v -test.timeout=15m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1538/panel;exit "$r"
