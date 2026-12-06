#!/usr/bin/env bash
set -euo pipefail
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
modes=(base aa prefix strpart keypart)
for mode in "${modes[@]}"; do mkdir -p "$P/bench-keys/$mode"; done
for ((i=0;i<5;i++)); do
 for ((j=0;j<${#modes[@]};j++)); do
  k=$(((i+j)%${#modes[@]}))
  if (( i%2==1 )); then k=$(((i+${#modes[@]}-j)%${#modes[@]})); fi
  mode=${modes[k]}; v=$mode; [[ $v != aa ]] || v=base
  taskset -c "$CPU" "$P/$v.test" -test.run '^$' -test.bench '^BenchmarkMA115Context$' -test.benchtime=10x -test.benchmem > "$P/bench-keys/$mode/$((i+1)).log"
 done
done
