#!/bin/bash
# DF119 interleaved A/B: arms rotated per round; one run at a time.
out=$1; rounds=${2:-3}
arms=(base new newbase base)
for fam in go py; do
 for r in $(seq 0 $((rounds-1))); do
  for k in 0 1 2 3; do
   a=${arms[$(( (k+r) % 4 ))]}
   bin=/tmp/df119/lab-new; envb=""
   [ $a = base ] && bin=/tmp/df119/lab-base
   [ $a = newbase ] && envb=1
   (cd /tmp/df119/basewt && DF119_FAMILY=$fam DF119_BASE=$envb DF119_WORK=/tmp/df119/w $bin -test.run TestDF119LabLifecycle -test.count=1 -test.v -test.timeout 30m) | grep '^{' | sed "s/^{/{\"round\":$r,\"slot\":$k,/" >> $out
  done
 done
done
