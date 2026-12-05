#!/usr/bin/env bash
set -euo pipefail
d=${1:-}
from_text=${MA62_TEXT_ROOT:-}
from_group=${MA62_GROUP_ROOT:-}
if [[ -z "$from_text" && -n "$d" ]];then from_text="$d/lr37/tmp/native-fixtures";fi
if [[ -z "$from_group" && -n "$d" ]];then from_group=$(find "$d/lr34/tmp" -maxdepth 1 -type d -name 'wide.*' -print -quit);fi
test -d "$from_text/text-wide" && test -d "$from_group/group-true"
for i in 1 2 3;do
 if ((i%2));then order='stock selected report-features';c=${CPU_1:-2};else order='report-features selected stock';c=${CPU_2:-5};fi
 for fam in text-wide ladder-wide group-true;do
  from="$from_text";if [[ "$fam" = group-true ]];then from="$from_group";fi
  for m in $order;do
   MA62_FIXTURES="$from" MA62_FAMILY="$fam" GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.v -test.timeout 6m -test.run '^TestMA62NativeTiming$' >"raw/timing-$fam-$m-$i.txt"
  done
 done
done
