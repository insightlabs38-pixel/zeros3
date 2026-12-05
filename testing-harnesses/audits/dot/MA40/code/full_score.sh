#!/bin/bash
# Scratch: run after native/extension score and required race/signed qualification.
set -euo pipefail
mkdir -p full-score/full raw/full
cp qualify/zeros3.go variants/stock/{go.mod,lr28_parse_test.go} code/{ownership_test.go,range_test.go,tail_test.go} full-score/full
(cd full-score/full; go test -c -o full.test)
base="$PWD/range-qualification/stock/stock.test"
cand="$PWD/full-score/full/full.test"
for i in 1 2 3;do
 "$cand" -test.run '^TestMA40RawTailHeap$' -test.v >"raw/full/tail-$i.log"
done
for i in 1 2 3;do
 order=(stock full);if ((i%2==0)); then order=(full stock);fi
 for v in "${order[@]}"; do
  b="$base"; [[ "$v" != full ]] || b="$cand"
  LR28_FAMILY=nginx "$b" -test.run '^$' -test.bench '^(BenchmarkLR28Native|BenchmarkMA40Range|BenchmarkMA40Replay)$' -test.benchmem -test.benchtime=3x -test.count=1 -test.cpu=3 >"raw/full/$i.$v.log"
 done
done
