#!/bin/bash
# dev cost map, ordinary arms only (pin binary)
OUT=/home/user/f49raw/dev/costmap-pin.jsonl
B=/home/user/f49bin/zeros3-pin
for rep in 1 2; do
for batch in 1 16 256; do
  for arm in obj locallog; do
    python3 -I /home/user/f49tools/drv/run_arm.py --bin $B --spec /home/user/f49spec/dev-logs.json --arm $arm --batch $batch --roll 8388608 --label d-$arm-$batch-r$rep --ranges 50 >> $OUT
  done
  [ $batch -ge 16 ] && python3 -I /home/user/f49tools/drv/run_arm.py --bin $B --spec /home/user/f49spec/dev-logs.json --arm rewrite --batch $batch --roll 1048576 --label d-rewrite1m-$batch-r$rep --ranges 50 >> $OUT
done
done
echo done
