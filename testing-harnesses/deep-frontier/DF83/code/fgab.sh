#!/bin/bash
# usage: fgab.sh wl reps  -> interleaved base/cand default + idle + cand w1
wl=$1; reps=$2
run(){ ZEROS3_DF83_DIR=${DIR:-/tmp/df83} ZEROS3_DF83_FG=$wl ZEROS3_DF83_ARM=$2 $1 -test.v -test.count=1 -test.run 'TestDF83Foreground$' -test.timeout 10m 2>&1 | grep '"arm"' | sed "s/.*bench_test.go:[0-9]*: {/{\"bin\":\"$(basename $1 .test)\",/"; }
for r in $(seq $reps); do
 run ${BASE:-/tmp/df83/base.test} idle; run ${BASE:-/tmp/df83/base.test} default; run ${CAND:-/tmp/df83/cand.test} default; run ${BASE:-/tmp/df83/base.test} w1; run ${CAND:-/tmp/df83/cand.test} idle
done
