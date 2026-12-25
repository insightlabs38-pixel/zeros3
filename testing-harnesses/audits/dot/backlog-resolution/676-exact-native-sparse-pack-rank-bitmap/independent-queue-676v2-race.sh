#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/packrank676v2-native";D=/tmp/zs-packrank676v2-native;R=/tmp/zs-packrank676v2-race.test
export ZEROS3_BACKLOG_676_SHARED=/tmp/zs-packrank676-shared ZEROS3_BACKLOG_676_MODE=analyze ZEROS3_BACKLOG_676_REPS=1 ZEROS3_BACKLOG_676_PLAN_OUT="$P/race-plan.json"
echo "unit=676v2 race start=$(date -u +%FT%TZ)"
(cd "$D";go test -race -c -o "$R" *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$R" -test.run '^Test(BacklogPackRankExact676|BacklogPackRankSameStore676)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
if [ "$r" = 0 ];then cmp "$P/stock-plan.json" "$P/race-plan.json">"$P/race-plan-cmp.txt" 2>&1;r=$?;echo "$r">"$P/race-plan-cmp.exit";fi
echo "unit=676v2 race terminal=$(date -u +%FT%TZ) r=$r";exit "$r"
