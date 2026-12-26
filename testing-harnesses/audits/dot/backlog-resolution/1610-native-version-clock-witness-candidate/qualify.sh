#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/version1610-study";D="$W/fixture-tmp-1610-final/src";B=/tmp/zs-runtime1610/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1610 TMPDIR=/tmp/zs-runtime1610 ZEROS3_1596_FIXTURES="$W/oci1596-fixtures" ZEROS3_1591_FIXTURES="$W/zip1591-fixtures" ZEROS3_1563_FIXTURES="$W/zip1563-fixtures" ZEROS3_1574_FIXTURES="$W/zip1574-fixtures"
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/producer-build.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-build.exit";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/pre-producer-engine.txt"
GOGC=90 "$B" -test.run '^TestBacklogVersionClock1610$|^TestBacklogVersionClockWitness1610$' -test.v -test.timeout=20m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogVersionClock1610$|^TestBacklogVersionClockWitness1610$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
