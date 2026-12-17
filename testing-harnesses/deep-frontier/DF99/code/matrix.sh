#!/usr/bin/env bash
# matrix.sh OUT: interleaved base/candidate authlane runs (2 reps, order alternating) over regimes and data sets.
# Needs BIN (zeros3.base, zeros3.cand), T (tools), CACHES (authprep.sh caches gdev, ghold, py), W0 (scratch).
set -u
OUT=$1; HERE=$(cd "$(dirname "$0")" && pwd)
for rep in 1 2; do
  for reg in "0 0" "20 1000" "50 100"; do set -- $reg; rtt=$1 mbit=$2
    for name in gdev ghold py; do
      order="base cand"; [ $rep = 2 ] && order="cand base"
      for b in $order; do
        ZB=$BIN/zeros3.$b W=$W0/w-$b bash "$HERE/authlane.sh" r$rep-$name-${rtt}ms-$b "$CACHES/$name" $rtt $mbit >>"$OUT" 2>&1
      done
    done
  done
done
echo MATRIX_DONE >>"$OUT"
