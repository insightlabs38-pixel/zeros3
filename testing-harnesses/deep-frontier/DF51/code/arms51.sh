#!/bin/bash
# arms51.sh OUT CORPUS EPOCHS REPS fam...  arms rotated per rep: inc (knob off), shared (F16_SHARED=1), nocarry; cold only
S=${S:?}; out=$1; corpus=$2; epochs=$3; reps=$4; shift 4
arms=(${ARMS:-inc shared nocarry})
n=${#arms[@]}
for r in $(seq 1 $reps); do for f in "$@"; do
  for j in $(seq 0 $((n-1))); do e=${arms[$(( (r+j) % n ))]}; rm -rf $S/st-arms-$f
    sh=; nc=; [ $e = shared ] && sh=1; [ $e = nocarry ] && nc=1; [ $e = sharedns ] && sh=1; ns=; [ $e = sharedns ] && ns=1
    F16_NOSCREEN=$ns F16_SHARED=$sh F16_NOCARRY=$nc F16_ARM=$e F16_COLD=1 F16_EPOCHS=$epochs F16_SEED=$((50+r)) F16_CORPUS=$corpus F16_FAMILY=$f \
      F16_STORE=$S/st-arms-$f F16_OUT=$out.jsonl ${BIN:-$S/life.test} -test.run 'TestDF47Epochs$' -test.count=1 -test.timeout 0 >>$out.log 2>&1 || echo "FAIL $e $f r$r" | tee -a $out.log
  done; done; done
rm -rf $S/st-arms-*
