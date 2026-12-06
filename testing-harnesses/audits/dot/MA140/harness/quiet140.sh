#!/usr/bin/env bash
# Usage: quiet140.sh BIN_DIR SQLITE_SOURCE
set -euo pipefail
p=$1
export ZEROS3_DIRECT_PACK_MIB=0 ZEROS3_SMALL_OBJECT_STORAGE=off ZS_MA140_ASSET=$2 ZS_MA140_DUTY=0
for round in 1 2 3 4 5; do
 if ((round%2==0)); then modes='count base'; else modes='base count'; fi
 for conditions in 'none:steady:2' 'adaptive:steady:2' 'adaptive:mixed:1' 'adaptive:mixed:4'; do
  IFS=: read -r policy load procs <<< "$conditions"
  if [[ $procs == 4 ]]; then cpus=4,5,6,7; else cpus=4,5; fi
  for v in $modes; do
   echo "QUIET140 $round $v $conditions"
   GOMAXPROCS=$procs ZEROS3_MAINT_WORKERS=$procs ZS_MA140_VARIANT=$v ZS_MA140_POLICY=$policy ZS_MA140_LOAD=$load taskset -c "$cpus" "$p/$v-online.test" -test.run '^TestMA140Online$' -test.timeout=35s
  done
 done
done
