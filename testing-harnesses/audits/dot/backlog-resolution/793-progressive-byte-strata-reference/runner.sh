#!/bin/bash
W="$1";G="$2";P="$W/rawvariance793-study";D=/tmp/zs-rawvariance793-src;B=/tmp/zs-rawvariance793.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_793_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_793_DEV=1 "$B" -test.run '^TestBacklogRawVariance793$' -test.v -test.timeout=20m)> "$P/dev-panel.txt" 2>&1;r=$?;echo "$r">"$P/dev-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogRawVariance793$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=793 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
