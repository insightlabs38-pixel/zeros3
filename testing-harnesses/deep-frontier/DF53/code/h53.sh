#!/bin/bash
# DF53 frozen holdout driver (FROZEN.md). usage: h53.sh OUT FAMROOT (FAMROOT/holdout/manifest.tsv from fetch53.py)
# FAMS (default: the h53 set) and SET (default holdout) select the families; h53b: SET=holdout2 FAMS="react-dom bootstrap axios rxjs markdown-it"
# needs $OUT/labbase.test $OUT/labcand.test (lab, tag df53lab) and $OUT/base.test $OUT/cand.test (plain test binaries)
set -u
out=$1; fam=$2; reps=3; C=$(dirname $(readlink -f $0)); R=$C/../../DF43/code/run1.py
FAMS=${FAMS:-three vue chart.js d3 handlebars}; SET=${SET:-holdout}
for p in $FAMS; do grep "^$p/" $fam/$SET/manifest.tsv > $out/m-$p.tsv; done
for r in $(seq $reps); do
  if [ $((r%2)) = 1 ]; then arms="base cand"; else arms="cand base"; fi
  for p in $FAMS; do for a in $arms; do
    DF53_WARM=1 DF53_MANIFEST=$out/m-$p.tsv python3 -I $C/ru.py $out/lab-$p-$a-r$r.log $out/lab$a.test -test.run '^TestDF53OptLab$' -test.count=1 -test.timeout 0 > $out/lab-$p-$a-r$r.ru
  done; done
  for spec in ${SPECS:-5301,1 5302,1 5303,2}; do for a in $arms; do python3 -I $R $out/syn-$spec-$a-r$r.json $out/$a.test $spec > /dev/null; done; done
  for a in $arms; do python3 -I $R $out/p1-${P1:-5304,1}-$a-r$r.json $out/$a.test ${P1:-5304,1} GOMAXPROCS=1 > /dev/null; done
  for a in $arms; do python3 -I $R $out/ml-${ML:-5305,1}-$a-r$r.json $out/$a.test ${ML:-5305,1} GOMEMLIMIT=400MiB > /dev/null; done
done
echo DONE > $out/DONE
