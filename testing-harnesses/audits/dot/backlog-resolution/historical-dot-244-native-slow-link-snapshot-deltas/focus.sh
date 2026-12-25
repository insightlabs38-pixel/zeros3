#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/smallfiledelta1255-study";D="$W/fixture-tmp-1255/src";B=/tmp/zs-runtime1255/testbin
export ZS_GO_SMALL_PAIRS=/tmp/zs-go-small-mixed ZEROS3_DF183_SOURCE=/tmp/zs-base183/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1255 TMPDIR=/tmp/zs-runtime1255
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/owner-build.txt" 2>&1;r=$?;echo "$r" > "$Q/owner-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestDF(181SnapshotTransfer|182Transfer)$' -test.v -test.timeout=15m > "$Q/owner-focus.txt" 2>&1;r=$?;echo "$r" > "$Q/owner-focus.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";[ "$r" = 0 ]||exit "$r"
rm -f "$B";git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogSmallFileWire1255$/^(0-0|10-0|10-1)$' -test.v -test.timeout=15m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/producer-final.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-final.exit";rm -f "$B";exit "$r"
