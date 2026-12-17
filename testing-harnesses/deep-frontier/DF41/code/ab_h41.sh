#!/bin/bash
# DF41 frozen A/B (FROZEN.md). Env: S (scratch), BIN (dir with df41-base.test, df41-cand.test, z3, f19.test), C (code dir),
# CORPUS (fetched corpus root), SPLIT, OUT (raw dir), REPS (default 2), FAMS (per-family lane families).
set -u
R=$S/run/h41; mkdir -p $R $OUT; cd $R
TRACE=$CORPUS/trace-$SPLIT.tsv
one() { # lane-label trace prune arm
  local L=$1 T=$2 P=$3 B=$4 st=$R/st
  rm -rf $st
  python3 -I $C/runr.py $OUT/rusage.jsonl "$L:$B" -- env DF41_STORE=$st DF41_TRACE=$T DF41_CORPUS=$CORPUS/$SPLIT DF41_PRUNE=$P \
    DF41_LANE="$L:$B" DF41_OUT=$OUT/lanes.jsonl $BIN/df41-$B.test -test.run '^TestDF41Lane$' -test.count=1 -test.timeout 0 > $R/log 2>&1 || echo "lane $L $B FAILED"
  grep -o 'optimize slice: .*' $R/log | sed "s|^|$L:$B |" >> $OUT/slices.log
  du -sb $st/plan-cache 2>/dev/null | awk -v l="$L:$B" '{print l"\t"$1}' >> $OUT/plancache.tsv
  DF41_STORE=$st $BIN/df41-cand.test -test.run '^TestDF41Diag$' -test.v 2>&1 | grep -E '^(current|planned|fromCDC):' | sed 's/ sel=.*//' | sed "s|^|$L:$B incumbent |" >> $OUT/diag.txt
  rm -rf $R/g; cp -a $st $R/g; $BIN/z3 gc -store $R/g -apply > /dev/null 2>&1
  DF41_STORE=$R/g $BIN/df41-cand.test -test.run '^TestDF41Diag$' -test.v 2>&1 | grep -E '^(current|planned):' | sed 's/ sel=.*//' | sed "s|^|$L:$B collected |" >> $OUT/diag.txt
  rm -rf $R/g
  F19_TRACE=$T F19_READ_STORE=$st F19_OUT=$OUT/read.jsonl F19_LABEL="$L:$B" F19_CORPUS=$CORPUS F19_SPLIT=$SPLIT $BIN/f19.test -test.run '^TestF19Read$' -test.count=1 > /dev/null 2>&1 || echo "read $L $B FAILED"
  python3 -I $C/cold.py $BIN/z3 $st $R/w $OUT/drain.jsonl "$L:$B" noopt || echo "drain $L $B FAILED"
  rm -rf $R/w $R/w.hot
}
for rep in $(seq 1 ${REPS:-2}); do
  for f in $FAMS; do
    awk -F'\t' -v p="^$f\$" 'NR==1 || $5 ~ p' $TRACE > $R/trace-$f.tsv
    if [ $((rep % 2)) = 1 ]; then A="base cand"; else A="cand base"; fi
    for B in $A; do one "fam-$f:trace:r$rep" $R/trace-$f.tsv trace $B; done
  done
  [ "${WHOLE:-1}" = 1 ] && for P in trace native; do
    if [ $((rep % 2)) = 1 ]; then A="base cand"; else A="cand base"; fi
    for B in $A; do one "whole:$P:r$rep" $TRACE $P $B; done
  done
done
rm -rf $R/st
echo done
