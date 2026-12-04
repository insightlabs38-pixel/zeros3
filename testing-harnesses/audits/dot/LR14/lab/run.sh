#!/usr/bin/env bash
set -euo pipefail
go=$1
phase=$2
export GOMAXPROCS=4 GOGC=100 GOMEMLIMIT=off
mkdir -p raw
if [[ "$phase" == build ]];then
 cp base.go.txt zeros3.go
 python3 overlap.py
 "$(dirname "$go")/gofmt" -w lr14_overlap_generated_test.go
 sha256sum -c freeze.sha256
 "$go" test -c -o lr14.test zeros3.go lr14_*_test.go >raw/build.log 2>&1
elif [[ "$phase" == holdout || "$phase" == screen ]];then
 LR14_PHASE="$phase" ./lr14.test -test.run '^TestLR14Matrix$' -test.v -test.timeout=4m >"raw/$phase.matrix.log"
 LR14_PHASE="$phase" ./lr14.test -test.run '^TestLR14Signed$' -test.v -test.timeout=4m >"raw/$phase.signed.log"
 python3 summary.py "$phase" "raw/$phase.matrix.log" "raw/$phase.signed.log" >"$phase-summary.tsv"
elif [[ "$phase" == bench ]];then
 export GOMAXPROCS=2
 ./lr14.test -test.bench '^BenchmarkLR14Codec$' -test.run '^$' -test.benchmem -test.count=5 -test.benchtime=100ms -test.timeout=2m >raw/codec.bench
elif [[ "$phase" == race ]];then
 "$go" test -race -c -o lr14-race.test zeros3.go lr14_*_test.go >raw/race-build.log 2>&1
 LR14_PHASE=screen ./lr14-race.test -test.v -test.timeout=3m -test.run '^TestLR14(Matrix|Signed)$' >raw/race.log
else exit 2
fi
