#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/codeframe1536-study";D="$W/fixture-tmp-1536/src"
export ZS1536_GOROOT="$(dirname "$G")" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1536 TMPDIR=/tmp/zs-runtime1536
cd "$D";set +e
go test -c -o /tmp/zs-runtime1536/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1536/panel -test.run '^TestBacklogCodeFrame1536$' -test.v -test.timeout=15m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1536/panel;exit "$r"
