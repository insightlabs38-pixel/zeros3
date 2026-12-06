#!/usr/bin/env bash
# Build base.test, borrow.test, and scratch.test in independent modules with
# the exact harness saved beside this script. MA197 and LR131 show fixture generation.
set -euo pipefail
p=${1:?binary directory}; root1=${2:?shared ready 1M fixture}
root4=${3:?shared ready 4M fixture}; export MA199_SCRATCH=${4:?private ext4 output}
export GOMAXPROCS=2 GOGC=73
for cfg in '1m 0 0' '1m 1 0' '1m 0 1' '4m 0 0'; do
 set -- $cfg
 export MA199_RETIRE=$2 MA199_DROP=$3
 if [ "$1" = 4m ]; then export MA199_ROOT=$root4;else export MA199_ROOT=$root1;fi
 f="$p/exact-$1-$2-$3.log"; : > "$f"
 for order in 'base scratch borrow' 'borrow scratch base';do for v in $order;do
   MA199_VARIANT=$v taskset -c 0,1 "$p/$v.test" -test.run '^TestMA199Exact$' -test.v >> "$f" 2>&1
 done;done
done
