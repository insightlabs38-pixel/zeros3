#!/bin/bash
# Interleaved same-host A/B: pin (P) vs candidate (C), order P C C P P C per family/policy.
source /home/user/f38/env.sh
out=/home/user/f38/runs/ab; mkdir -p $out; cd /home/user/f38/data
for fp in d-sst-lay:default d-pq-arrow:default d-pq-lay:default d-sst:strong d-pq-auth:default; do
  f=${fp%%:*}; pol=${fp##*:}; i=0
  for arm in P C C P P C; do i=$((i+1))
    bin=/home/user/f38/bin/f38lab.pin.test; [ $arm = C ] && bin=/home/user/f38/bin/f38lab.cand1.test
    F38_MANIFEST=/home/user/f38/data/$f.tsv F38_STAGES=sogsks F38_POLICY=$pol F38_CHECK=1 \
      $bin -test.run '^TestF38Lab$' -test.v -test.timeout 3h -test.count=1 > $out/$f.$pol.$i$arm.txt 2>&1
    echo "$f $pol $i$arm rc=$? $(date -u +%H:%M:%S)" >> $out/done.log
  done
done
