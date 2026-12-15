#!/bin/bash
# group.sh OUT: small-PUT group commit under open-loop arrivals (lab1), isolated/moderate/knee rates, real and modelled 2 ms flush.
S=${S:-/tmp/df105}  # scratch: lab builds (mklab.sh $S/labN) and fixtures; OUT=$1; : > $OUT
for rep in 1 2; do for f in 0 2000; do for rate in 200 600 1200 2400; do
  (cd $S/lab1 && DF105_FLUSH_US=$f DF105_RATE=$rate DF105_SECS=5 ./lab.test -test.run '^TestDF105LabGroup$' -test.count=1 -test.timeout 10m 2>&1 \
    | grep '^DF105GROUP' | sed "s/^DF105GROUP /{\"rep\":$rep,\"r\":/; s/\$/}/" >> $OUT)
done; done; done
