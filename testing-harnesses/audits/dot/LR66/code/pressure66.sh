#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 scratch-dir allowed-cpu primary|confirm" >&2; exit 2; }
P=$1; CPU=$2; round=$3
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB LR66_STORE="$P/store-v2" LR66_BASIS=0
modes=(stock aa packed flat pressure direct direct-lite guard-direct)
cells=(all:16:pressure all:4:pressure go-amd64:4:pressure go-arm64:4:pressure all:16:steady stock:16:cold)
count=2300; passes=3
if [[ $round == confirm ]]; then
  modes=(stock aa packed flat direct-lite guard-direct)
  cells=(all:16:pressure go-amd64:4:pressure go-arm64:4:pressure all:16:steady)
  count=3100; passes=5
fi
mkdir -p "$P/$round"
for ((i=0; i<passes; i++)); do
 for c in "${cells[@]}"; do
  IFS=: read -r g q phase <<<"$c"
  for ((j=0; j<${#modes[@]}; j++)); do
   k=$(((i+j)%${#modes[@]}))
   if (( i%2==1 )); then k=$(((i+${#modes[@]}-j)%${#modes[@]})); fi
   mode=${modes[$k]}; real=$mode; [[ $mode != aa ]] || real=stock
   stem="$P/$round/$g-$q-$phase-$mode-$((i+1))"
   { TIMEFORMAT=$'%U\t%S\t%R'; time LR66_SEED="$((660042+i%2))" LR66_GROUP="$g" ZEROS3_XD_PROG_CACHE_MIB="$q" LR66_PHASE="$phase" LR66_POLICY="$real" LR66_REQUESTS="$count" \
     taskset -c "$CPU" "${LR66_BENCH_BIN:-$P/lr66-v3.test}" -test.v -test.run '^TestLR66Serve$' > "$stem.log"; } 2> "$stem.cpu"
  done
 done
done
