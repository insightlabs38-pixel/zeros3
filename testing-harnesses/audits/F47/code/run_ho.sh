#!/bin/bash
# held-out: prep every arm, then trials (FROZEN.md), store by store, sequential
B=/home/user/f47code/bench.py; R=/home/user/f47raw
for st in libuv zlib libuvdb pg syn; do
  S=/home/user/data/ho-$st
  python3 $B prep $S zspar1 L8m1 L8m2 L8m1s16384 D3k2m1 D4k2m2 D6k4m2 >> $R/prep-ho.jsonl 2>>$R/prep-ho.err
  /home/user/f47code/run_dev_trials.sh $S $R/trials-ho-$st.jsonl 201,202,203,204,205
  rm -rf $S/prep
done
echo hodone >> $R/prep-ho.err
