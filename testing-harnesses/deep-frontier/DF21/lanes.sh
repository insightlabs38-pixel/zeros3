#!/bin/sh
# usage: screen.sh CPUS LANE... ; LANE = policy/place
df=/home/user/zeros3/testing-harnesses/deep-frontier/DF21; w=/tmp/df21/life
cpus=$1; shift
cd /home/user/zeros3
for lane in "$@"; do
  p=${lane%/*}; pl=${lane#*/}
  ZEROS3_DF20_ROOT=/tmp/df21/corpus/df20 ZEROS3_DF20_SET=${SET:-dev} ZEROS3_DF20_POLICY=$p ZEROS3_DF20_PLACE=$pl \
  ZEROS3_DF21_TOPOLOGY=1 ZEROS3_DF21_TRACE_OUT=$w/r/${TAG:-screen}-trace.jsonl ZEROS3_DF20_OUT=$w/r/${TAG:-screen}.jsonl \
  GOMAXPROCS=2 taskset -c $cpus python3 $df/run.py $w/r/${TAG:-screen}.receipts.jsonl $w/r/${TAG:-screen}-$p-$pl.log -- \
    $w/cand.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 150m > /dev/null
  echo "$lane done $(date -u +%T)"
done
