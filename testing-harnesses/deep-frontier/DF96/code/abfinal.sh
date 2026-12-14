#!/bin/sh
# abfinal.sh OUT: interleaved base / final / A-A base, fresh process and fresh store copy per run
out=$1
for r in 1 2 3; do
 for cell in "holdout-p0 opt off DF96_RATE=0.5 DF96_WARM=0 DF96_DUR=0 DF96_POST=0" "holdout-p0 opt 384MiB DF96_RATE=0.5 DF96_WARM=0 DF96_DUR=0 DF96_POST=0" "holdout-p0 opt fg DF96_RATE=200 DF96_DUR=10" "dev-p0 opt off DF96_RATE=0.5 DF96_WARM=0 DF96_DUR=0 DF96_POST=0"; do
  set -- $cell; st=$1; bg=$2; tag=$3; shift 3
  lim=""; [ "$tag" = 384MiB ] && lim="GOMEMLIMIT=384MiB"
  for arm in base final aa; do b=$arm; [ $arm = aa ] && b=base
   l=$(./run1.sh bin/$b.test st/$st $bg "$@" DF96_SEED=$r $lim)
   printf '%s\t%s\t%s\t%s\t%s\n' "$st" "$tag" "$r" "$arm" "$l" >> $out
  done
 done
done
