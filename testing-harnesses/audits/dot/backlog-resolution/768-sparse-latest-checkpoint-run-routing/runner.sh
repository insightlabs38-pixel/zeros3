#!/bin/bash
W="$1";G="$2";P="$W/checkpointroute768-study";D=/tmp/zs-checkpointroute768-src;B=/tmp/zs-checkpointroute768.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_768_ROOT="$W"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^TestBacklogCheckpointRoute768$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
echo "unit=768 terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
