#!/bin/bash
# ab.sh ROUNDS: interleaved same-host A/B on h-requests, ABBA order per round (A = arrival, B = native-b6g1024),
# so A/A (the two A runs of a round) measures run-to-run noise. Output runs/ab-*.txt; summary via score40.py.
B6=24,168,720,4320,17520
for r in $(seq 1 ${1:-3}); do
  i=0
  for arm in arrival native native arrival; do
    i=$((i+1)); extra=(); [ $arm = native ] && extra=(F40_BUCKETS=$B6 F40_GUARD_KIB=1024)
    LAB=/home/user/f40/lab/native.test /home/user/f40/code/run1.sh h-requests $arm ab-r$r-$i-$arm "${extra[@]}" >> /home/user/f40/runs/ab.log 2>&1
  done
done
echo done >> /home/user/f40/runs/ab.log
