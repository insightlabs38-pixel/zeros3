#!/bin/bash
# scale.sh: generated sparse/dense stores at constant churn; base vs new placement, interleaved.
SP=${DF117_WORK:?set DF117_WORK: data/ (fetch40.py output), runs/, stores/, lab-*.test}
for spec in "200:50:20:30" "2000:5:20:30" "20000:1:20:30" "1000:50:20:30" "20000:5:20:30"; do
  for arm in base3 new3 new3 base3; do
    DF117_PLACE=1 DF117_SCALE=$spec $SP/lab-$arm.test -test.run '^TestDF117Scale$' -test.timeout 3h 2>&1 | grep -E 'DF117(SCALE|REOPEN)' | sed "s/^/$arm\t/" >> $SP/runs/scale.tsv
    echo "$(date -u +%H:%M:%S) $spec $arm"
  done
done
