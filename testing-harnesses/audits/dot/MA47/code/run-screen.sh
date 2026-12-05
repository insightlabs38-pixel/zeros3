#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go variants
for m in stock fit single contiguous units sketch; do
 cp base/go.mod code/sketch_piece_test.go "variants/$m/"
 gofmt -w "variants/$m/"*.go
 (cd "variants/$m" && GOMAXPROCS=3 go test -c -o "../../$m.test")
 "./$m.test" -test.run '^TestMA47' -test.v >"raw/$m-exact.log"
 if [ "$m" != stock ]; then
  diff <(grep -o 'MA47\(SKETCH\|PIECES\) .*' raw/stock-exact.log) <(grep -o 'MA47\(SKETCH\|PIECES\) .*' "raw/$m-exact.log")
 fi
done
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock fit single contiguous units sketch'; else order='sketch units contiguous single fit stock'; fi
 for m in $order; do
  pat='^BenchmarkMA47(Sketch|PieceEnds)$'
  if [[ "$m" = units ]]; then pat='^BenchmarkMA47PieceEnds$'; elif [[ "$m" != stock ]]; then pat='^BenchmarkMA47Sketch$'; fi
  mkdir -p "raw/screen/$m"
  GOMAXPROCS=1 taskset -c 0 "./$m.test" -test.run '^$' -test.bench "$pat" -test.benchtime=65ms -test.benchmem >"raw/screen/$m/$i.log"
 done
done
