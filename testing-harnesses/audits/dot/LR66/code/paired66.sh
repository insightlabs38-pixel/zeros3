#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]] || { echo "usage: $0 scratch-dir allowed-cpu" >&2; exit 2; }
P=$1; CPU=$2
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB LR66_STORE="$P/store-v2" LR66_BASIS=0 LR66_REQUESTS=2600
modes=(stock aa packed flat direct-lite guard-direct)
cells=(all:16:pressure stock:4:pressure go-amd64:4:pressure all:16:steady)
mkdir -p "$P/paired"
for ((i=0;i<5;i++)); do
 for c in "${cells[@]}"; do
  IFS=: read -r g q ph <<<"$c"
  plan=""
  for ((j=0;j<${#modes[@]};j++)); do
   k=$(((i+j)%${#modes[@]}))
   if (( i%2==1 )); then k=$(((i+${#modes[@]}-j)%${#modes[@]})); fi
   [[ -z $plan ]] || plan+=,
   plan+=${modes[k]}
  done
  LR66_PAIRED="$plan" LR66_SEED="$((660042+i%2))" LR66_GROUP="$g" ZEROS3_XD_PROG_CACHE_MIB="$q" LR66_PHASE="$ph" \
    taskset -c "$CPU" "$P/lr66-v4.test" -test.v -test.run '^TestLR66Paired$' > "$P/paired/$g-$q-$ph-$((i+1)).log"
 done
done
