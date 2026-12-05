#!/bin/bash
set -euo pipefail
test -s raw/freeze.sha256
sha256sum -c raw/freeze.sha256
export LR37_CAPTURE="$PWD/captures"
split=${1:?train|holdout|controls}
LR37_SPLIT="$split" tmp/codec.test -test.v -test.run '^(TestLR37Screen|TestLR37ShortControls)$' >"raw/$split-final-screen.txt"
for i in {1..5};do
 if ((i%2==0));then c=5;order=scale-gate,scale,stock6,stock;else c=2;order=stock,stock6,scale,scale-gate;fi
 LR37_SPLIT="$split" LR37_MODES="$order" GOMAXPROCS=1 taskset -c "$c" tmp/codec.test -test.run '^$' -test.bench '^BenchmarkLR37File$' -test.benchtime 90ms -test.benchmem >"raw/$split-timing-$i.txt"
done
python3 code/measure.py "$split" >"raw/$split-summary.tsv"
