#!/bin/bash
# DF119 larger store (Go full src histories, dev family): base vs new, rotated.
out=$1; rounds=${2:-2}
arms=(base new)
for r in $(seq 0 $((rounds-1))); do
 for k in 0 1; do
  a=${arms[$(( (k+r) % 2 ))]}
  bin=/tmp/df119/lab-$a
  (cd /tmp/df119/basewt && DF119_SCALE=full DF119_FAMILY=go DF119_WORK=/tmp/df119/w $bin -test.run TestDF119LabLifecycle -test.count=1 -test.v -test.timeout 60m) | grep -E '^\{|FAIL|ok' | sed "s/^{/{\"scale\":\"full\",\"round\":$r,/" >> $out
 done
done
