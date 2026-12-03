#!/bin/sh
# DF27 lanes, one at a time on an idle host. usage: lanes.sh TESTBIN CORPUS OUTDIR [lifecycle|foreground]
set -eu
bin=$1 root=$2 out=$3 what=${4:-lifecycle}
mkdir -p "$out"
if [ "$what" = lifecycle ]; then
  for set in dev holdout; do
    for pol in none eager quiet bounded deferred; do
      ZEROS3_DF27_ROOT=$root ZEROS3_DF27_SET=$set ZEROS3_DF27_POLICY=$pol ZEROS3_DF20_OUT=$out/lifecycle.jsonl \
        "$bin" -test.run '^TestDF27Lifecycle$' -test.v -test.timeout 3h > "$out/lifecycle-$set-$pol.log" 2>&1
      grep '^DF27_LIFECYCLE' "$out/lifecycle-$set-$pol.log" | cut -c1-200
    done
  done
else
  run() { lane=$1; shift; env ZEROS3_DF27_ROOT=$root ZEROS3_DF27_LANE=$lane ZEROS3_DF20_OUT=$out/foreground.jsonl "$@" \
    "$bin" -test.run '^TestDF27Foreground$' -test.v -test.timeout 30m > "$out/foreground-$lane-$#.log" 2>&1; }
  run idle
  run sched
  run sched ZEROS3_DF27_YIELD=adaptive
  run sched ZEROS3_DF27_YIELD=adaptive ZEROS3_DF27_WORK_MIB=32 ZEROS3_DF27_DUTY=50
fi
