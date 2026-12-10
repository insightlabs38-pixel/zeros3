#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma935/run.exit ] && [ "$(cat ma935/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma935/run.exit.tmp;mv ma935/run.exit.tmp ma935/run.exit' EXIT
test "$(cat ma932/run.exit)" = 0
sha256sum ma932/{base,candidate}.test >ma935/raw/binaries.txt
export GOGC=72 GOMEMLIMIT=2400MiB
for p in 1 2 4;do
 for r in $(seq 0 6);do
  if (( (r+p)%2==0 ));then order=(base candidate);else order=(candidate base);fi
  for arm in "${order[@]}";do
   path="$PWD/ma935/raw/$p-$r-$arm.log"
   if [ ! -f "$path" ];then
    (cd ma932/"$arm";GOMAXPROCS="$p" "../$arm.test" -test.v -test.short -test.count=2 -test.run '^TestMA932Stack$/^(legacy|no-index)$' -test.timeout=90s)>"$path.pending" 2>&1
    mv "$path.pending" "$path"
   fi
  done
 done
done
