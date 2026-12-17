#!/bin/bash
# arms.sh OUT CORPUS EPOCHS REPS fam...   arms rotated per rep: base (DF46 engine), nocarry, noguard, cand
# env S (scratch with base.test, cand.test); MODES (default "warm cold")
S=${S:?}; out=$1; corpus=$2; epochs=$3; reps=$4; shift 4
arms=(base nocarry noguard cand)
for r in $(seq 1 $reps); do for f in "$@"; do for m in ${MODES:-warm cold}; do
  c=; [ $m = cold ] && c=1
  for j in 0 1 2 3; do e=${arms[$(( (r+j) % 4 ))]}; rm -rf $S/st-arms
    bin=$S/cand.test; [ $e = base ] && bin=$S/base.test
    nc=; ng=; [ $e = nocarry ] && nc=1; [ $e = noguard ] && ng=1
    F16_NOCARRY=$nc F16_NOGUARD=$ng F16_ARM=$e F16_COLD=$c F16_EPOCHS=$epochs F16_SEED=$((46+r)) F16_CORPUS=$corpus F16_FAMILY=$f \
      F16_STORE=$S/st-arms F16_OUT=$out.jsonl $bin -test.run 'TestDF47Epochs$' -test.count=1 -test.timeout 0 >>$out.log 2>&1 || echo "FAIL $e $f $m r$r" | tee -a $out.log
  done; done; done; done
rm -rf $S/st-arms
