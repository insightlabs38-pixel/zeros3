#!/bin/sh
# F20 chain 3 (replaces chain2's tail so the holdout lanes run before the CPU-heavy retrospective builds):
# wait for batch C, verify it, run and verify the holdout lanes, then X1 retrospective and poison variants.
F=/home/user/f20; O=$F/raw/lanes; H=$F/raw/holdout
while pgrep -f 'code/batch_c.sh' > /dev/null; do sleep 10; done
sed -i 's#\$F/bin2/#$F/bin3/#g' $F/code/verify_lanes.sh
$F/code/verify_lanes.sh $O $F/corpus/trace-dev.tsv static3 sem3 sem3-ret sem3-m1 sem3-m1-ret cur-repro cur-repro-ret > $F/raw/verify_c.log 2>&1
echo verify_c done
$F/code/batch_h.sh $H > $F/raw/batch_h.log 2>&1 || echo batch_h failed
$F/code/verify_lanes.sh $H $F/corpus/trace-holdout.tsv off-cur static3 cur cur-ret sem3 sem3-ret sem3-m1 cur-repro > $F/raw/verify_h.log 2>&1
$F/code/verify_lanes.sh $H $F/corpus/trace-holdout-noprune.tsv static-noprune >> $F/raw/verify_h.log 2>&1
echo holdout done
$F/code/retro_build.sh > $F/raw/retro_build.log 2>&1 || { echo retro_build failed; exit 1; }
$F/code/retro_snapshot.sh > $F/raw/retro_snapshot.log 2>&1 || { echo retro_snapshot failed; exit 1; }
python3 -I $F/code/retro_run.py $F/run/retro-snap $F/raw/retro > $F/raw/retro_run.log 2>&1 || echo retro_run failed
echo retro done
python3 -I $F/code/poison.py $F/raw/poison > $F/raw/poison.log 2>&1 || echo poison failed
echo done
