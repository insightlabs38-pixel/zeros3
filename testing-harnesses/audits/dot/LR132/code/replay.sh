#!/usr/bin/env bash
# In a disposable module with the MA198 source apply owner_lab.py; add the
# remote_policy_test.go.txt as *_test.go. Build lab.test and supply a native
# MA196 128x1024 fixture to enable the real-join and real-mixed cells.
set -euo pipefail
p=${1:?lab.test directory}; export LR132_PACK_ROOT=${2:?generated fixture}
export GOMAXPROCS=2 GOGC=73
for id in neighbors clustered sparse mostly-cached warm-first huge-first real-joins real-mixed;do
 for link in fast slow;do for slots in 1 4;do
  step=1; [ "$id" = huge-first ] && step=16
  f="$p/panel-$id-$link-$slots.log"; : > "$f"
  for order in '0 1 2 3 4 5 6' '6 5 4 3 2 1 0' '2 0 4 6 1 3 5'; do for v in $order;do
   LR132_CASE=$id LR132_MODE=$v LR132_LINK=$link LR132_DEMAND=$step LR132_SLOTS=$slots "$p/lab.test" -test.run '^TestLR132Native$' -test.v >>"$f" 2>&1
  done;done
 done;done
done
