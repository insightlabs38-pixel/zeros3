#!/usr/bin/env bash
set -euo pipefail
mkdir -p raw ext4
export GOMAXPROCS=2 GOGC=73
for typ in j1 j2; do
 base="$PWD/ext4/base-$typ"
 if test ! -e "$base/FORMAT.json"; then
  LR136_FORMAT=$typ LR136_STORE="$base" LR136_BUILD=1 taskset -c 2,3 ./lr136.test -test.run '^TestLR136Budget$' -test.v > "raw/build-$typ.log"
 fi
done
for seed in 7 19; do
 for typ in j1 j2; do
  base="$PWD/ext4/base-$typ"
  for work in hot mixed distinct; do
   modes=(stock 64k 256k recovery-budget)
   for i in 0 1 2 3; do
    j=$(((i+seed)%4)); mode=${modes[$j]}
    dest="raw/run-$typ-$work-$mode-$seed.log"
    if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
    clone=$(mktemp -d "$PWD/ext4/clone.XXXXXX")
    cp -a --reflink=auto "$base/." "$clone/"
    if LR136_FORMAT=$typ LR136_SEED=$seed LR136_STORE="$clone" LR136_WORKLOAD=$work LR136_POLICY=$mode LR136_N=2048 taskset -c 2,3 ./lr136.test -test.run '^TestLR136Budget$' -test.v > "$dest"; then
     rm -r "$clone"
    else
     printf 'pilot failure path: %s\n' "$clone"
     exit 1
    fi
   done
  done
 done
done
