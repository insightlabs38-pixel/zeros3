#!/usr/bin/env bash
# Directory prepared with lab-{base,1,8,32,direct} Go packages as described.
set -euo pipefail
p=$1; mask=$2
mkdir -p "$p/raw"
for a in base 1 8 32 direct; do
  (cd "$p/lab-$a"; taskset -c "$mask" go test -c -o "$p/lab$a.test" .)
  if [[ $a != direct ]]; then
    taskset -c "$mask" "$p/lab$a.test" -test.run '^TestLR90' -test.v >"$p/raw/parity-$a.log"
  fi
done
j=0
for order in 'base 1 8 32' '1 8 32 base' '8 32 base 1' '32 base 1 8'; do
  j=$((j+1))
  for a in $order; do
    taskset -c "$mask" "$p/lab$a.test" -test.run '^$' -test.bench '^BenchmarkLR90' -test.benchmem -test.benchtime 70ms >"$p/raw/bench-$a-$j.log"
  done
done
j=0
for order in 'base direct 8' 'direct 8 base' '8 base direct' 'base 8 direct'; do
  j=$((j+1))
  for a in $order; do
    taskset -c "$mask" "$p/lab$a.test" -test.run '^$' -test.bench '^BenchmarkLR90/(16|512|8192|65536)/mixed/(uniform|zipf|miss)$' -test.benchmem -test.benchtime 110ms >"$p/raw/ablation-$a-$j.log"
  done
done
