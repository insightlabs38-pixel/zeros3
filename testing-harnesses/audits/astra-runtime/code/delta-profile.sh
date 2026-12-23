#!/bin/bash
# Profile actual reconstruction, then a normal mixed admission workload.
set -euo pipefail
p=$(mktemp -d "${TMPDIR:?}/delta.XXXXXX")
export AUTH=1 CASES='hist4/0/1/96 hist3/0/3/144'
bin=$1
for phase in reconstruct default; do
 if [[ $phase == reconstruct ]]; then
   export ZEROS3_WINDOW_CACHE_MIB=0
 else
   unset ZEROS3_WINDOW_CACHE_MIB
   export OBSERVE_LONG=1
 fi
 echo "phase=$phase binary=$bin"
 PROFILE=$p/cpu "$bin" -test.run '^TestAstraLab$' -test.memprofile "$p/heap" -test.memprofilerate 65536
 go tool pprof -top -nodecount=12 "$bin" "$p/cpu"
 go tool pprof -top -alloc_space -nodecount=16 -nodefraction=0 -focus 'longReader|authObjReader|authLong.*fill|openLong' "$bin" "$p/heap"
done
