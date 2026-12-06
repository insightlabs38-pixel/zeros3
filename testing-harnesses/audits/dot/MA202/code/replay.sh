#!/usr/bin/env bash
# Build base-final.test from MA201, candidate-final.test from receipt-every-write,
# and sampled-final.test from selected.patch. Copy the associated native test file
# to *_test.go in all three isolated modules before building.
set -euo pipefail
p=${1:?binary directory}; export MA202_ROOT=${2:?ext4 fixture scratch directory}
export GOMAXPROCS=2 GOGC=73
for v in base candidate sampled;do
  for rep in 1 2 3;do
  MA202_VARIANT=$v taskset -c 0,1 "$p/$v-final.test" -test.run '^TestMA202(Budget|Concurrent)$' -test.v >"$p/$v-final-correct-$rep.log" 2>&1
  done
done
for stride in 1 32;do
 f="$p/final-write-$stride.log"; : > "$f"
 for order in 'base candidate sampled' 'sampled candidate base' 'candidate base sampled';do for v in $order;do
  MA202_VARIANT=$v MA202_STRIDE=$stride taskset -c 0,1 "$p/$v-final.test" -test.run '^TestMA202WritePhase$' -test.v >>"$f" 2>&1
 done;done
done
