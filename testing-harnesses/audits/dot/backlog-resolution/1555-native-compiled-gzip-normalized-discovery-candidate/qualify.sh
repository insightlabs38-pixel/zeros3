#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1555-study";D="$W/fixture-tmp-1555-final/src";S="$W/fixture-tmp-1555-stock/src";B=/tmp/zs-runtime1555/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1555 TMPDIR=/tmp/zs-runtime1555
set +e
cd "$S";go test -c -o "$B" *.go > "$Q/stock-build.txt" 2>&1;r=$?;echo "$r" > "$Q/stock-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=stock GOGC=90 "$B" -test.run '^TestBacklogNativeCompiled1555Graph$' -test.v -test.timeout=15m > "$Q/stock.txt" 2>&1;r=$?;echo "$r" > "$Q/stock.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
cd "$D";go test -c -o "$B" *.go > "$Q/candidate-build.txt" 2>&1;r=$?;echo "$r" > "$Q/candidate-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=candidate GOGC=90 "$B" -test.run '^TestBacklogNativeCompiled1555Graph$|^TestBacklogCompiledHint1555$|^TestBacklogCompiledHintCache1555$' -test.v -test.timeout=15m > "$Q/candidate.txt" 2>&1;r=$?;echo "$r" > "$Q/candidate.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogCompiledHint1555$|^TestBacklogCompiledHintCache1555$|^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";exit "$r"
