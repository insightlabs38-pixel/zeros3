#!/bin/bash
W="$1";G="$2";P="$W/protqueue767-study";D=/tmp/zs-protqueue767-src;B=/tmp/zs-protqueue767-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_767_ROOT="$W"
(cd "$D";go test -race -c -o "$B" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=55 ZEROS3_767_RACE_SMALL=1 "$B" -test.run '^TestBacklogProtQueue767$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
exit "$r"
