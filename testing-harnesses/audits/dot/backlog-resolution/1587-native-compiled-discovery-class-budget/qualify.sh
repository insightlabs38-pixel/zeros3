#!/bin/bash
set -eu
W="$1";G="$2";Q="$W/kin1587-study";D="$W/fixture-tmp-1587-final/src";B=/tmp/zs-runtime1587/testbin
export PATH="$G:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs135-gocache GOTMPDIR=/tmp/zs-runtime1587 TMPDIR=/tmp/zs-runtime1587
cd "$D";set +e
go test -c -o "$B" *.go > "$Q/wide-build.txt" 2>&1;r=$?;echo "$r" > "$Q/wide-build.exit";[ "$r" = 0 ]||exit "$r"
GOGC=90 "$B" -test.run '^TestBacklogCompiledClass1587$' -test.v -test.timeout=10m > "$Q/wide.txt" 2>&1;r=$?;echo "$r" > "$Q/wide.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_PRODUCER_UPDATE=1 GOGC=90 "$B" -test.run '^TestDF45ProducerIdentity$' -test.v -test.timeout=10m > "$Q/producer-update.txt" 2>&1;r=$?;echo "$r" > "$Q/producer-update.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
git hash-object zeros3.go > "$Q/final-engine.txt"
go test -race -c -o "$B" *.go > "$Q/race-build.txt" 2>&1;r=$?;echo "$r" > "$Q/race-build.exit";[ "$r" = 0 ]||exit "$r"
ZEROS3_1555_ARM=candidate GOGC=90 "$B" -test.run '^TestBacklogCompiledClass1587$|^TestBacklogNativeMixed1579$|^TestBacklogKinDensityGraph1565$|^TestBacklogCompiledHintCache1555$|^TestDF45ProducerIdentity$' -test.v -test.timeout=15m > "$Q/race.txt" 2>&1;r=$?;echo "$r" > "$Q/race.exit";rm -f "$B";[ "$r" = 0 ]||exit "$r"
GOGC=90 go test -run '^$' -fuzz '^FuzzBacklogCompiledHint1555$' -fuzztime=30s -parallel=2 *.go > "$Q/fuzz.txt" 2>&1;r=$?;echo "$r" > "$Q/fuzz.exit";exit "$r"
