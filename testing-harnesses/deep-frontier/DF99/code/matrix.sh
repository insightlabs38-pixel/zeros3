#!/usr/bin/env bash
# matrix.sh OUT: interleaved base/candidate authlane runs (2 reps, order alternating) over regimes and data sets.
# Needs BIN (dir with zeros3.base, zeros3.cand), T (tools), GEN (genversions output root), W0 (scratch root).
set -u
OUT=$1; HERE=$(cd "$(dirname "$0")" && pwd)
for rep in 1 2; do
  for reg in "0 0" "20 1000" "50 100"; do set -- $reg; rtt=$1 mbit=$2
    for data in gdev:$GEN/gen-dev/v0:$GEN/gen-dev/v1 ghold:$GEN/gen-hold/v0:$GEN/gen-hold/v1 py:/usr/lib/python3.12:/usr/lib/python3.13; do
      IFS=: read name v1 v2 <<<"$data"
      order="base cand"; [ $rep = 2 ] && order="cand base"
      for b in $order; do
        ZB=$BIN/zeros3.$b W=$W0/w-$b bash "$HERE/authlane.sh" r$rep-$name-${rtt}ms-$b "$v1" "$v2" $rtt $mbit >>"$OUT" 2>&1
      done
    done
  done
done
echo MATRIX_DONE >>"$OUT"
