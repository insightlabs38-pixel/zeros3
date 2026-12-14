#!/bin/sh
out=$1; shift
for r in 1 2 3; do for st in holdout-p0 dev-p0; do for arm in base cand; do
  l=$(./run1.sh bin/$arm.test st/$st opt DF96_RATE=200 DF96_DUR=10 DF96_SEED=$r)
  printf '%s\t%s\t%s\t%s\n' "$st" "$r" "$arm" "$l" >> $out
done; done; done
