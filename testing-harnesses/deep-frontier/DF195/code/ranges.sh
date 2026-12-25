#!/bin/bash
# rdx.sh OUT "ARMOPT.." "FAM.." : TestDF195Ranges on kept stores st/FAM-k-ARM, read by one binary, 2 at a time
: ${S:?set S to a scratch directory}; cd $S
for m in $3; do for a in $2; do while [ $(jobs -rp | wc -l) -ge 2 ]; do wait -n; done
 LAB_STORE=$S/st/$m-k-$a LAB_ARM=$a LAB_MIX=$m timeout 200 bin/${RB:-rd-pin} -test.run DF195Ranges 2>&1 | grep READ >> $1 & done; done; wait
