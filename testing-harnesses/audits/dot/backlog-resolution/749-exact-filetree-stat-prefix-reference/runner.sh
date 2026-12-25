#!/bin/bash
W="$1";G="$2";P="$W/treestat749-study";D=/tmp/zs-treestat749-src;B=/tmp/zs-treestat749.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_749_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogTreeStat749$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=749 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
