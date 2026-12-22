#!/bin/bash
# dev, improved candidate (one fsync, cached manifest): append vs obj, plus binary-manifest variant
OUT=/home/user/f49raw/dev/costmap-cand2.jsonl
B=/home/user/f49bin/zeros3-cand
R=/home/user/f49tools/drv/run_arm.py
for S in /home/user/f49spec/dev-logs.json /home/user/f49spec/dev-tele.json; do
for rep in 1 2; do
for batch in 1 16; do
  python3 -I $R --bin $B --spec $S --arm append --batch $batch --roll 8388608 --label c2-append8m-$(basename $S .json)-$batch-r$rep --ranges 30 >> $OUT
  python3 -I $R --bin $B --spec $S --arm append --batch $batch --roll 8388608 --srvflags=-binary-manifests --label c2-append8m-bin-$(basename $S .json)-$batch-r$rep --ranges 30 >> $OUT
  python3 -I $R --bin $B --spec $S --arm obj --batch $batch --label c2-obj-$(basename $S .json)-$batch-r$rep --ranges 30 >> $OUT
  python3 -I $R --bin $B --spec $S --arm locallog --batch $batch --label c2-locallog-$(basename $S .json)-$batch-r$rep --ranges 30 >> $OUT
done
done
done
echo done
