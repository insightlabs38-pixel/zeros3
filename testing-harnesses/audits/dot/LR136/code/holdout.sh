#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=2 GOGC=73
for work in mixed hot; do
 for mode in recovery-budget stock 256k; do
  dest="raw/run-j2-$work-$mode-63.log"
  if test -f "$dest" && tail -1 "$dest" | grep -qx PASS; then continue; fi
  clone=$(mktemp -d "$PWD/ext4/clone.XXXXXX")
  cp -a --reflink=auto "$PWD/ext4/base-j2/." "$clone/"
  if LR136_FORMAT=j2 LR136_SEED=63 LR136_STORE="$clone" LR136_WORKLOAD=$work LR136_POLICY=$mode LR136_N=8192 taskset -c 6,7 ./lr136.test -test.run '^TestLR136Budget$' -test.v > "$dest"; then
   rm -r "$clone"
  else
   echo "$clone"; exit 1
  fi
 done
done
