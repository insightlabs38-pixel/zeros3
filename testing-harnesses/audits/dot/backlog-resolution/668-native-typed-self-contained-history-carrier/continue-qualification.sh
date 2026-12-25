#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/history668v2-candidate";D=/tmp/zs-history668v2-native;B=/tmp/zs-history668v2.test
export ZEROS3_BACKLOG_668_ROOT="$W"
echo "unit=668v2 resumed after exact identity/replay dry receipt $(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogNativeHistoryCarrier668|BacklogHistoryCarrierCLI668|BacklogEmptyHistoryCarrier668|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o /tmp/zs-history668v2-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-history668v2-race.test -test.run '^Test(BacklogNativeHistoryCarrier668|BacklogHistoryCarrierCLI668|BacklogEmptyHistoryCarrier668)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=668v2 terminal=$(date -u +%FT%TZ) status=$r"
