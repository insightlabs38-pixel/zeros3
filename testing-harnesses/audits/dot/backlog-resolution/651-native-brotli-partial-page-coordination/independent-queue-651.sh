#!/bin/bash
W="$1";export PATH="$2:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache
P="$W/pqflight651-candidate";D=/tmp/zs-pqflight651-native;B=/tmp/zs-pqflight651.test
export ZEROS3_BACKLOG_651_PQ="$W/pq103-acquisition/fixtures"
echo "unit=651 start=$(date -u +%FT%TZ)"
(cd "$D";go test -c -o "$B" *.go)> "$P/setup-build.txt" 2>&1;r=$?;echo "$r">"$P/setup-build.exit"
if [ "$r" = 0 ];then (cd "$D";GOGC=90 ZEROS3_PRODUCER_UPDATE=1 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m)> "$P/identity-update.txt" 2>&1;r=$?;echo "$r">"$P/identity-update.exit";fi
if [ "$r" = 0 ];then
 git hash-object "$D/zeros3.go" > "$P/engine-git.txt";sha256sum "$D/zeros3.go" > "$P/engine-sha256.txt"
 diff -u --label a/zeros3.go --label b/zeros3.go /tmp/zs-base159/zeros3.go "$D/zeros3.go" > "$P/native.patch";test "$?" -lt 2||exit 1
 (cd /tmp/zs-base159;patch --dry-run --fuzz=0 -p1 < "$P/native.patch")> "$P/dry-replay.txt" 2>&1;r=$?;echo "$r">"$P/dry-replay.exit"
fi
if [ "$r" = 0 ];then (cd "$D";go test -c -o "$B" *.go)> "$P/build.txt" 2>&1;r=$?;echo "$r">"$P/build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 "$B" -test.run '^Test(BacklogParquetSamePageFlight651|BacklogPQFlightLifecycle651|BacklogNativePQFlight651|DF45ProducerIdentity)$' -test.v -test.timeout=20m)> "$P/panel.txt" 2>&1;r=$?;echo "$r">"$P/panel.exit";fi
if [ "$r" = 0 ];then (cd "$D";go test -race -c -o /tmp/zs-pqflight651-race.test *.go)> "$P/race-build.txt" 2>&1;r=$?;echo "$r">"$P/race-build.exit";fi
if [ "$r" = 0 ];then (cd "$D";GOGC=90 /tmp/zs-pqflight651-race.test -test.run '^Test(BacklogParquetSamePageFlight651|BacklogPQFlightLifecycle651|BacklogNativePQFlight651)$' -test.v -test.timeout=25m)> "$P/race-panel.txt" 2>&1;r=$?;echo "$r">"$P/race-panel.exit";fi
echo "unit=651 terminal=$(date -u +%FT%TZ) status=$r"
