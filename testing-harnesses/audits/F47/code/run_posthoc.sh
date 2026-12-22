#!/bin/bash
# after run_ho.sh: rerun ho-zlib with its lab remote served (all frozen arms), then POST-HOC arms on every
# held-out store (labelled post-hoc in README): 4 KiB slices (L8m1s4) and equal-budget-to-ZSPAR1 geometries (L2m1, L4m2)
B=/home/user/f47code/bench.py; R=/home/user/f47raw
until grep -q hodone $R/prep-ho.err 2>/dev/null; do sleep 20; done
S=/home/user/data/ho-zlib
mv $R/trials-ho-zlib.jsonl $R/trials-ho-zlib-noremote.jsonl
python3 $B prep $S zspar1 L8m1 L8m2 L8m1s16384 D3k2m1 D4k2m2 D6k4m2 >> $R/prep-ho.jsonl 2>>$R/prep-ho.err
/home/user/f47code/run_dev_trials.sh $S $R/trials-ho-zlib.jsonl 201,202,203,204,205
rm -rf $S/prep
for st in libuv zlib libuvdb pg syn; do
  S=/home/user/data/ho-$st
  python3 $B prep $S L8m1s4 L2m1 L4m2 >> $R/prep-posthoc.jsonl 2>>$R/prep-posthoc.err
  python3 $B trial $S L8m1s4,L2m1,L4m2 sec8,sec32,burst64,burst256,burst1024 201,202,203,204,205 >> $R/trials-posthoc-$st.jsonl 2>>$R/prep-posthoc.err
  rm -rf $S/prep
done
echo phdone >> $R/prep-posthoc.err
