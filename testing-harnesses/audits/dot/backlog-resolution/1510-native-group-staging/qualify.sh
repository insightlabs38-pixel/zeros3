#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/groupstage1510-study";D="$W/fixture-tmp-1510-final/src";B=/tmp/zs-runtime1510/finaltestbin
export ZEROS3_DF195_SOURCE=/tmp/zs-base195/zeros3.go PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1510 TMPDIR=/tmp/zs-runtime1510
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/qual-build.txt" 2>&1;r=$?;echo "$r" > "$Q/qual-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogGroupStage1510Final$' -test.v -test.timeout=10m > "$Q/native.txt" 2>&1;r=$?;echo "$r" > "$Q/native.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt";rm -f "$B"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogGroupStage1510Final$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
