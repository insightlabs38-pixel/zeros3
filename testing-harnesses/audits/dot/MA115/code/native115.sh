#!/usr/bin/env bash
set -euo pipefail
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
modes=(base aa selected)
for v in "${modes[@]}"; do mkdir -p "$P/bench-native/$v"; done
for ((i=0;i<5;i++)); do
 for ((j=0;j<${#modes[@]};j++)); do
  k=$(((i+j)%${#modes[@]}))
  if ((i%2==1)); then k=$(((i+${#modes[@]}-j)%${#modes[@]})); fi
  mode=${modes[k]}; x=$mode; [[ $x != aa ]] || x=base
  stem="$P/bench-native/$mode/$((i+1))"
  { TIMEFORMAT=$'%U\t%S\t%R'; time taskset -c "$CPU" "$P/native-$x.test" -test.run '^$' -test.bench '^BenchmarkMA100NativeManaged$' -test.benchtime=3x -test.benchmem > "$stem.log"; } 2> "$stem.cpu"
 done
done
