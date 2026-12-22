#!/bin/bash
# dev comparison on the candidate binary: append vs ordinary arms
OUT=/home/user/f49raw/dev/costmap-cand.jsonl
B=/home/user/f49bin/zeros3-cand
R=/home/user/f49tools/drv/run_arm.py
S=/home/user/f49spec/dev-logs.json
for rep in 1 2; do
for batch in 1 16 256; do
  python3 -I $R --bin $B --spec $S --arm append --batch $batch --roll 8388608 --label c-append8m-$batch-r$rep --ranges 50 >> $OUT
  python3 -I $R --bin $B --spec $S --arm append --batch $batch --roll 1048576 --label c-append1m-$batch-r$rep --ranges 50 >> $OUT
  python3 -I $R --bin $B --spec $S --arm obj --batch $batch --label c-obj-$batch-r$rep --ranges 50 >> $OUT
  [ $batch -ge 16 ] && python3 -I $R --bin $B --spec $S --arm rewrite --batch $batch --roll 1048576 --keepver 0 --label c-rewrite1mk0-$batch-r$rep --ranges 50 >> $OUT
done
done
echo done
