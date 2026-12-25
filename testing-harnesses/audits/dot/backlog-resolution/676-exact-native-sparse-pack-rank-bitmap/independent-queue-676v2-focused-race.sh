#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/packrank676v2-native";D=/tmp/zs-packrank676v2-native;R=/tmp/zs-packrank676v2-focused-race.test
export ZEROS3_BACKLOG_676_SHARED=/tmp/zs-packrank676-shared
echo "unit=676v2 focused race after full native race resource exit start=$(date -u +%FT%TZ)"
(cd "$D";go test -race -c -o "$R" *.go)> "$P/focused-race-build.txt" 2>&1;r=$?;echo "$r">"$P/focused-race-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOMAXPROCS=1 GOGC=25 "$R" -test.run '^Test(BacklogPackRankExact676|BacklogPackRankScopedNativeRace676)$' -test.v -test.timeout=12m)> "$P/focused-race-panel.txt" 2>&1;r=$?;echo "$r">"$P/focused-race-panel.exit";fi
echo "unit=676v2 focused race terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
