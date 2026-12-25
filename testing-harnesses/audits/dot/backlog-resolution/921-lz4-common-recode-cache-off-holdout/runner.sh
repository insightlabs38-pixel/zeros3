#!/bin/bash
W="$1";G="$2";P="$W/lz4authority921-study";D=/tmp/zs-lz4authority921-src;B=/tmp/zs-lz4authority921.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_921_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go) >"$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-921" GOGC=90 "$B" -test.run '^TestBacklogLZ4Authority921$' -test.v -test.timeout=15m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
rm -f "$B";exit "$r"
