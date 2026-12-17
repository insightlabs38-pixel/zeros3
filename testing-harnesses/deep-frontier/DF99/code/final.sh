#!/usr/bin/env bash
# final.sh OUT: final interleaved A/B (base, cand) with an A/A copy of cand (aa) at 0 and 20 ms.
set -u
OUT=$1; HERE=$(cd "$(dirname "$0")" && pwd)
for rep in 1 2; do
  for reg in "0 0" "20 1000" "50 100"; do set -- $reg; rtt=$1 mbit=$2
    for name in gdev ghold py; do
      bins="base cand"; [ $rtt != 50 ] && bins="base cand aa"
      [ $rep = 2 ] && bins=$(echo $bins | tr ' ' '\n' | tac | tr '\n' ' ')
      for b in $bins; do
        ZB=$BIN/zeros3.$b W=$W0/w-$b bash "$HERE/authlane.sh" r$rep-$name-${rtt}ms-$b "$CACHES/$name" $rtt $mbit >>"$OUT" 2>&1
      done
    done
  done
done
echo FINAL_DONE >>"$OUT"
