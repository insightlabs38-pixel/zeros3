#!/bin/bash
# dev: directory-planned selective reads on settled stores (cold engine, then warm), append vs obj
OUT=/home/user/f49raw/dev/select-dev.jsonl
B=/home/user/f49bin/zeros3-cand
R=/home/user/f49tools/drv/run_arm.py
for rep in 1 2; do
for S in dev-logs dev-tele; do
  for arm in append obj; do
    python3 -I $R --bin $B --spec /home/user/f49spec/$S.json --arm $arm --batch 16 --roll 8388608 --queries /home/user/f49spec/q/$S-64k.json --label s-$arm-$S-16-r$rep --ranges 0 >> $OUT
  done
done
done
echo done
