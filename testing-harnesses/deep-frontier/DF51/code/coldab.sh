#!/bin/bash
# coldab.sh OUT REPS fam... : first cold pass (TestDF51ColdLab), arms base/cand alternating, order rotated per rep
S=$(dirname $(readlink -f $0)); out=$1; reps=$2; shift 2
for r in $(seq $reps); do for f in "$@"; do
  if [ $((r%2)) = 1 ]; then arms="base cand"; else arms="cand base"; fi
  for a in $arms; do
    DF51_COLD=${FAMDIR:-$S/fam}/$f $S/lab${a}.test -test.run 'TestDF51ColdLab$' -test.timeout 0 2>&1 | grep DF51COLD | cut -f1-8 | sed "s/^/$a\tr$r\t/" >> $out
  done; done; done
echo DONE >> $out
