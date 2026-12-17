#!/bin/bash
# Interleaved same-batch flake comparison, baseline vs candidate test binaries.
S=${S:?}; R=$(git rev-parse --show-toplevel); out=$S/raw/flake.tsv; : > $out
run(){ # test n env
 for i in $(seq 1 $2); do for arm in base cand; do
  d=$R; [ $arm = base ] && d=$S/basetree
  t0=$(date +%s.%N); (cd $d && env $3 $S/bin/$arm.test -test.run "^$1\$" -test.count=1 -test.timeout=600s > $S/work/fl.out 2>&1); rc=$?
  t1=$(date +%s.%N); echo -e "$1\t$3\t$arm\t$i\t$rc\t$(echo "$t1-$t0"|bc)" >> $out
  [ $rc != 0 ] && cp $S/work/fl.out $S/raw/flake-fail-$1-$arm-$i.txt
 done; done; }
run TestB4InFlightPutAcrossPass 40 X=1
run TestFB03_ConcurrentSinksLinearizable 40 X=1
run TestP3_RepackCrashPointsWithPipelinedStaging 6 GOGC=5
