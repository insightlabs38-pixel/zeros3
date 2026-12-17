#!/bin/bash
# churnab.sh OUT EPOCHS REPS fam... : DF47 lifecycle (cold), arms base/cand, order rotated per rep; seeds SEED0+r
S=$(dirname $(readlink -f $0)); out=$1; ep=$2; reps=$3; shift 3
for r in $(seq $reps); do for f in "$@"; do
  if [ $((r%2)) = 1 ]; then arms="base cand"; else arms="cand base"; fi
  for a in $arms; do rm -rf $S/st-ch
    F16_ARM=$a F16_COLD=1 F16_EPOCHS=$ep F16_SEED=$((${SEED0:-50}+r)) F16_CORPUS=${CORPUS:-$S/dev51} F16_FAMILY=$f \
      F16_STORE=$S/st-ch F16_OUT=$out.jsonl $S/life$a.test -test.run 'TestDF47Epochs$' -test.timeout 0 >>$out.log 2>&1 || echo "FAIL $a $f r$r" >>$out.log
  done; done; done; rm -rf $S/st-ch; echo DONE >> $out.log
