#!/bin/bash
W="$1";G="$2";P="$W/extentlifecycle985-study";D=/tmp/zs-extentlifecycle985-src;B=/tmp/zs-extentlifecycle985.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_985_ROOT="$W"
(cd "$D";go test -c -o "$B" extentlifecycle985_test.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-985" GOGC=90 "$B" -test.run '^TestExtentLifecycle985$' -test.v -test.timeout=10m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
