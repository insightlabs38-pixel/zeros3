#!/usr/bin/env bash
set -euo pipefail
p=${1:?compiled binaries directory}; export LR132_PACK_ROOT=${2:?fixture pack root}
export GOMAXPROCS=2 GOGC=73
ln -f "$p/base.test" "$p/control.test"
for lane in 0 1; do (
 case $lane in
 0) core=4; profiles='warm-first huge-first mostly-cached';;
 1) core=5; profiles='neighbors sparse real-mixed';;
 esac
 for id in $profiles;do for link in fast slow;do
  step=1;[ "$id" = huge-first ] && step=16
  f="$p/raw/exact-$id-$link.log"; : > "$f"
  for order in 'base candidate control' 'candidate control base' 'control base candidate' 'base control candidate' 'control candidate base' 'candidate base control';do for v in $order;do
   MA200_VARIANT=$v LR132_CASE=$id LR132_LINK=$link LR132_DEMAND=$step LR132_SLOTS=4 taskset -c "$core" "$p/$v.test" -test.run '^TestLR132Native$' -test.v >>"$f" 2>&1
  done;done
 done;done
) & done
wait
