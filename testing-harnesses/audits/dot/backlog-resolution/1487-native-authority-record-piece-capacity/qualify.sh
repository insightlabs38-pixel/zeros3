#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/authrecord1487-study";D="$W/fixture-tmp-1487/src";B=/tmp/zs-runtime1487/testbin
export ZEROS3_DF191_SOURCE=/tmp/zs-base191/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1487 TMPDIR=/tmp/zs-runtime1487
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/qual-build.txt" 2>&1;r=$?;echo "$r" > "$Q/qual-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogAuthRecordDelta1495$' -test.v -test.timeout=5m > "$Q/delta.txt" 2>&1;r=$?;echo "$r" > "$Q/delta.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt";rm -f "$B"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogAuthRecordNative1487$|^TestBacklogAuthRecordDelta1495$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
