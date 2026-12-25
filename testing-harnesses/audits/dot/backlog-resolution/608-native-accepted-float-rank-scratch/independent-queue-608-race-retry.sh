#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/zn7sample608-candidate";D=/tmp/zs-zn7sample608-native
echo "unit=608 race_retry_start=$(date -u +%FT%TZ)"
(cd "$D";go test -race -c -o /tmp/zs-zn7sample608-race.test *.go)> "$P/race-build-retry.txt" 2>&1;r=$?;echo "$r">"$P/race-build-retry.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-zn7sample608-race.test -test.run '^TestBacklogZN7(Rank|Fallback)608$' -test.v -test.timeout=20m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=608 race_retry_terminal=$(date -u +%FT%TZ) status=$r"
