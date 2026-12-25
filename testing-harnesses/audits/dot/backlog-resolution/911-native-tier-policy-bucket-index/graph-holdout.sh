#!/bin/bash
W="$1";G="$2";P="$W/tierpolicy911-native";D=/tmp/zs-tierpolicy911-native;B=/tmp/zs-tiergraph911.test;R=/tmp/zs-tiergraph911-race.test
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache ZEROS3_BACKLOG_911_ROOT="$W"
find /tmp/zs135-gocache -type f -size +20M -name '*-d' -mmin +5 -delete
(cd "$D";go test -c -o "$B" *.go)> "$P/graph-build.txt" 2>&1;r=$?;echo "$r">"$P/graph-build.exit"
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-911" GOGC=90 "$B" -test.run '^TestBacklogTierGraph911$' -test.v -test.timeout=10m)> "$P/graph-panel.txt" 2>&1;r=$?;echo "$r">"$P/graph-panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o "$R" *.go)> "$P/graph-race-build.txt" 2>&1;r=$?;echo "$r">"$P/graph-race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";TMPDIR="$W/fixture-tmp-911" GOGC=55 "$R" -test.run '^TestBacklogTierGraph911$' -test.v -test.timeout=10m)> "$P/graph-race-panel.txt" 2>&1;r=$?;echo "$r">"$P/graph-race-panel.exit";fi
rm -f "$B" "$R";exit "$r"
