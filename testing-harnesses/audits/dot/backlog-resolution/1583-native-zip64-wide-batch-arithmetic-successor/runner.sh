#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/zip1583-study";D="$W/fixture-tmp-1583-final/src";B=/tmp/zs-runtime1583/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1583 TMPDIR=/tmp/zs-runtime1583 ZEROS3_1567_FIXTURES="$W/zip1567-fixtures" ZEROS3_1573_FIXTURES="$W/zip1573-fixtures"
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/build.txt" 2>&1;r=$?;echo "$r" > "$Q/build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZip64Batch1583$|^TestBacklogNativeZIP641569$|^TestBacklogZip64Forced1573$|^TestBacklogZip64Parser1567$|^FuzzBacklogZip64Valid1569$' -test.v -test.timeout=15m > "$Q/panel.txt" 2>&1;r=$?;echo "$r" > "$Q/panel.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogZip64Batch1583$|^TestBacklogZip64Parser1567$|^TestBacklogZip64Forced1573$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
GOGC=90 go test -run '^$' -fuzz '^FuzzBacklogZip64Valid1569$' -fuzztime=30s -parallel=2 *.go > "$Q/fuzz.txt" 2>&1;r=$?;echo "$r" > "$Q/fuzz.exit";exit "$r"
