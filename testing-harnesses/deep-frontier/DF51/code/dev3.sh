#!/bin/bash
# dev3.sh OUT EPOCHS REPS fam... : arms rotated per rep: inc, h3, h4 (shared arms: screen off)
S=$(dirname $(readlink -f $0)); out=$1; ep=$2; reps=$3; shift 3
arms=(inc h3 h4)
for r in $(seq $reps); do for fam in "$@"; do for j in 0 1 2; do arm=${arms[$(( (r+j)%3 ))]}; rm -rf $S/st-d3
  sh=; h=; ns=; case $arm in h*) sh=1; h=${arm#h}; ns=1;; esac
  F16_NOSCREEN=$ns F16_SHARED=$sh F16_HOLDERS=$h F16_ARM=$arm F16_COLD=1 F16_EPOCHS=$ep F16_SEED=$((50+r)) F16_CORPUS=$S/dev51 F16_FAMILY=$fam \
   F16_STORE=$S/st-d3 F16_OUT=$out.jsonl $S/life-dev3.test -test.run 'TestDF47Epochs$' -test.timeout 0 >>$out.log 2>&1 || echo "FAIL $arm $fam r$r" >>$out.log
done; done; done; rm -rf $S/st-d3; echo DONE >> $out.log
