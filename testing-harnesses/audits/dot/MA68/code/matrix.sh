#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export GOMAXPROCS=${GOMAXPROCS:-2}
cpu=()
if [[ -n "${MA68_CPUS:-}" ]]; then cpu=(taskset -c "$MA68_CPUS"); fi
run(){ "${cpu[@]}" "tmp/$1/engine.test" "${@:2}"; }
for i in 1 2 3 4 5; do
  a=(stock combined); [[ $((i%2)) == 1 ]] || a=(combined stock)
  for k in "${a[@]}"; do
   opts=(); [[ "$k" != combined ]] || opts=(MA68_EXPECT_TAIL=1 MA68_EXPECT_HISTORY=1)
   env "${opts[@]}" "${cpu[@]}" "tmp/$k/engine.test" -test.v -test.run '^TestMA68(ExternalTail|CompactionRetention|HotHistory)$' >"raw/pair-$i-$k.txt"
  done
  a=(stock append); [[ $((i%2)) == 1 ]] || a=(append stock)
  for k in "${a[@]}"; do run "$k" -test.run '^$' -test.bench '^BenchmarkMA68Append$' -test.benchtime=30x >"raw/append-$i-$k.txt"; done
  a=(stock seal); [[ $((i%2)) == 1 ]] || a=(seal stock)
  for k in "${a[@]}"; do run "$k" -test.run '^$' -test.bench '^BenchmarkMA68SealRead$' -test.benchtime=100ms >"raw/seal-$i-$k.txt"; done
done
