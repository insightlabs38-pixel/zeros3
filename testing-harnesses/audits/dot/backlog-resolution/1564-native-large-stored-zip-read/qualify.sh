#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1564-study";D="$W/fixture-tmp-1564-final/src";B=/tmp/zs-runtime1564/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1564 TMPDIR=/tmp/zs-runtime1564
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZipStored1564$|^TestBacklogZipStoredDirect1564$' -test.v -test.timeout=15m > "$Q/normal.txt" 2>&1;r=$?;echo "$r" > "$Q/normal.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1564_RACE=1 GOGC=90 "$B" -test.run '^TestBacklogZipStored1564$|^TestBacklogZipStoredDirect1564$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
