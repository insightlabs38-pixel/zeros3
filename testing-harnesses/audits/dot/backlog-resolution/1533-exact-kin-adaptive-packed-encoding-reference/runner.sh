#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1533-study";D="$W/fixture-tmp-1533/src"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=40 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1533 TMPDIR=/tmp/zs-runtime1533
cd "$D";set +e
go test -c -o /tmp/zs-runtime1533/panel *.go > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 /tmp/zs-runtime1533/panel -test.run '^TestBacklogKinAdaptivePosting1533$' -test.v -test.timeout=10m > "$Q/panel.txt" 2>&1; r=$?;echo "$r" > "$Q/panel.exit";rm -f /tmp/zs-runtime1533/panel;exit "$r"
