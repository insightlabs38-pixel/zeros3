#!/bin/bash
set -euo pipefail
: "${LR28_FIXTURES:?verified fixture directory}"
ql="$PWD/range-qualification"
mkdir -p "$ql/replay-scratch" raw/replay-scratch
cp variants/replay-scratch/zeros3.go variants/stock/{go.mod,lr28_parse_test.go} code/{ownership_test.go,range_test.go} "$ql/replay-scratch"
(cd "$ql/replay-scratch"; go test -c -o replay-scratch.test)
b="$ql/replay-scratch/replay-scratch.test"
"$b" -test.run '^(TestMA40AnchoredReplay|TestLR28ExactZstd)$' -test.v >raw/replay-scratch/exact.log
for i in 1 2 3 4 5;do
 order=(stock replay-scratch);if ((i%2==0)); then order=(replay-scratch stock);fi
 for v in "${order[@]}"; do
  "$ql/$v/$v.test" -test.run '^$' -test.bench '^(BenchmarkMA40Replay|BenchmarkMA40Range)$' -test.benchtime=2x -test.benchmem -test.cpu=3 >"raw/replay-scratch/$i.$v.log"
 done
done
