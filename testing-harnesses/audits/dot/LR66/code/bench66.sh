#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 scratch-dir allowed-cpu proof|screen|confirm" >&2; exit 2; }
P=$1; CPU=$2; action=$3
export GOMAXPROCS=1 GOGC=100 GOMEMLIMIT=900MiB
export LR66_STORE="$P/store-v2"
mkdir -p "$P/$action"
run() {
 local group=$1 quota=$2 phase=$3 mode=$4 seq=$5 count=$6
 local proof=0 name=$mode
 [[ $action != proof ]] || proof=1
 [[ $mode != aa ]] || mode=stock
 LR66_GROUP="$group" ZEROS3_XD_PROG_CACHE_MIB="$quota" LR66_PHASE="$phase" LR66_POLICY="$mode" LR66_REQUESTS="$count" LR66_BASIS="$proof" taskset -c "$CPU" "$P/lr66-v2.test" -test.v -test.run '^TestLR66Serve$' > "$P/$action/$group-$quota-$phase-$name-$seq.log"
}
vs=(stock aa packed flat pressure)
case $action in
proof)
 for group in stock go-amd64 go-arm64 all; do
  for q in 4 16; do
   for m in stock packed flat pressure; do run "$group" "$q" steady "$m" 1 256; done
  done
 done
 ;;
screen|confirm)
 repeats=3
 count=960
 cases=(stock:1:steady stock:4:churn stock:16:steady go-amd64:4:steady go-arm64:4:steady all:4:steady all:16:steady all:16:churn all:16:cold)
 if [[ $action == confirm ]]; then
   repeats=5; count=2200
   cases=(stock:4:steady go-amd64:4:steady go-arm64:4:steady all:16:steady all:16:churn)
 fi
 for ((i=0;i<repeats;i++)); do
  for s in "${cases[@]}"; do
   IFS=: read -r g q phase <<<"$s"
   for ((j=0;j<${#vs[@]};j++)); do
    m=${vs[$(((i+j)%${#vs[@]}))]}
    run "$g" "$q" "$phase" "$m" "$((i+1))" "$count"
   done
  done
 done
 ;;
*) exit 2;;
esac
