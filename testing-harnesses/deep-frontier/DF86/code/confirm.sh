#!/bin/bash
# Holdout confirmation, interleaved A/B with A/A (two cand runs per regime).
export W=/tmp/df86/w T=/tmp/df86/bin D=/home/user/zeros3/testing-harnesses/deep-frontier/DF86/code
B=/tmp/df86/bin
sync_rt() { ZB=$B/zeros3-$1 $D/synclane.sh $1-rt-$2-$4 /tmp/df86/trees/runtime $2 $3; }
hist()    { ZB=$B/zeros3-$1 $D/histlane.sh $1-py-$2-$4 $2 $3 /usr/lib/python3.12 /usr/lib/python3.13; }
repl()    { ZB=$B/zeros3-$1 $D/repl.sh $1-share-$2-$4 /tmp/df86/trees/share $2 $3; }
for rep in 1 2; do  # unshaped and 20 ms: base, cand, cand2(A/A copy of cand)
  for f in sync_rt hist repl; do
    $f base 0 0 $rep; $f final 0 0 $rep; $f finalaa 0 0 $rep
  done
  for f in sync_rt hist repl; do
    [ $rep = 1 ] || [ $f = repl ] && $f base 20 1000 $rep
    $f final 20 1000 $rep; $f finalaa 20 1000 $rep
  done
done
for f in sync_rt hist repl; do $f final 50 100 1; $f finalaa 50 100 1; done
repl base 50 100 1
