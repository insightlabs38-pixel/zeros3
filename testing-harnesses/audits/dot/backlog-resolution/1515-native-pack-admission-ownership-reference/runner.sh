#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packheld1515-study";D="$W/fixture-tmp-1515/src"
export ZS1515_GOROOT="$(dirname "$G")" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=45 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1515 TMPDIR=/tmp/zs-runtime1515
cd "$D";set +e
go test -c -o /tmp/zs-runtime1515/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1515/panel -test.run '^TestBacklogPackHeldOwn1515$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1515/panel;exit "$r"
