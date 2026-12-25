#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/packcodec1543-study";D="$W/fixture-tmp-1543-final/src";B=/tmp/zs-runtime1543/finaltestbin
export ZEROS3_1543_GOROOT="$(dirname "$G")" PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1543 TMPDIR=/tmp/zs-runtime1543
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/qual-build.txt" 2>&1;r=$?;echo "$r" > "$Q/qual-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogPackCode1543Native$|^TestBacklogPackBlock1543$|^TestDF193Instructions$|^TestDF193Golden$|^TestDF193Columns$' -test.v -test.timeout=10m > "$Q/native.txt" 2>&1;r=$?;echo "$r" > "$Q/native.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 go test -run '^$' -fuzz '^FuzzBacklogPackBlock1543$' -fuzztime=45s -parallel=2 *.go > "$Q/fuzz.txt" 2>&1;r=$?;echo "$r" > "$Q/fuzz.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt";rm -f "$B"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogPackCode1543Native$|^TestBacklogPackBlock1543$|^TestDF193Instructions$|^TestDF193Golden$|^TestDF193Columns$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
