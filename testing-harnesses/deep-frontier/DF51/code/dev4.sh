#!/bin/bash
# dev4.sh OUT EPOCHS REPS fam... : arms rotated per rep: inc (holders 0), e3, e4 (slack 100), e4s50 (slack 50)
S=$(dirname $(readlink -f $0)); out=$1; ep=$2; reps=$3; shift 3
arms=(${ARMS:-inc e3 e4 e4s50}); n=${#arms[@]}
for r in $(seq $reps); do for fam in "$@"; do for j in $(seq 0 $((n-1))); do arm=${arms[$(( (r+j)%n ))]}; rm -rf $S/st-d4
  h=0; sl=; case $arm in e3) h=3;; e4) h=4;; e4s50) h=4; sl=50;; esac
  F16_HOLDERS=$h F16_SLACK=$sl F16_ARM=$arm F16_COLD=1 F16_EPOCHS=$ep F16_SEED=$((50+r)) F16_CORPUS=$S/dev51 F16_FAMILY=$fam \
   F16_STORE=$S/st-d4 F16_OUT=$out.jsonl ${BIN:-$S/life-dev4.test} -test.run 'TestDF47Epochs$' -test.timeout 0 >>$out.log 2>&1 || echo "FAIL $arm $fam r$r" >>$out.log
done; done; done; rm -rf $S/st-d4; echo DONE >> $out.log
