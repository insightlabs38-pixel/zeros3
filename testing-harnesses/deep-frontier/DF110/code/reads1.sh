#!/bin/bash
cd /home/user/df110/wt-a
r(){ fam=$1 st=$2 bin=$3; DF110_STORE=/home/user/df110/stores/$fam.$st DF110_MANIFEST=/home/user/df110data/$fam.tsv DF110_CLASSES=r4k,r64k,r1m,whole DF110_MAXOPS=32 timeout 1500 /home/user/df110/bin/$bin.test -test.run '^TestDF110Read$' -test.v 2>&1 | grep -E 'DF110READ|EXACT|FAIL|panic' | awk -v t="$fam store=$st bin=$bin" '{print t, $2, $3, $5, $6, $9, $10, $11}'; }
for rep in 1 2; do
 for fam in d-pythia d-gguf; do r $fam a b5; r $fam b5 b5; r $fam b5 a; done
done
echo READS1 DONE
