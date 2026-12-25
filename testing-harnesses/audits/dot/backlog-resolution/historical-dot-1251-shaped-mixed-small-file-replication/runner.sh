#!/bin/bash
set -e
export ZS_GO_SMALL_PAIRS=/tmp/zs-go-small-mixed
export ZEROS3_DF183_SOURCE=/tmp/zs-base183/zeros3.go
W="$1";G="$2";Q="$W/smallfilewireshaped1251-study";D="$W/fixture-tmp-1251/src";B="/tmp/zs-runtime1251/testbin"
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1251 TMPDIR=/tmp/zs-runtime1251
git hash-object "$D/zeros3.go" > "$Q/engine.txt"
set +e
(cd "$D";go test -c -o "$B" *.go) > "$Q/build.txt" 2>&1; r=$?;echo "$r" > "$Q/build.exit"; [ "$r" = 0 ] || exit "$r"
(cd "$D";GOGC=90 "$B" -test.run '^TestBacklogSmallFileWire1251$' -test.v -test.timeout=15m) > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";rm -f "$B";exit "$r"
