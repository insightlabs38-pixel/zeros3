#!/bin/bash
B=/home/user/zeros3/testing-harnesses/deep-frontier/DF116/code/build.sh
export DF116_MAINT_LATER_H=2
for x in "d-pythia default" "h-p31x default" "h-p70x default" "c-mix default" "h-p31 default" "d-pythia hot"; do
  set -- $x; echo "== $1 $2 cand8"; $B $1 $2 og cand8 | grep -E 'optimize|BYTES.g|CHECK|FAIL|panic'
done
